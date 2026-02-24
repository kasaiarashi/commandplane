package docker

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Orchestrator struct {
	client *Client
}

func NewOrchestrator(client *Client) *Orchestrator {
	return &Orchestrator{client: client}
}

type DeployConfig struct {
	ProjectSlug string
	EnvSlug     string
	ServiceSlug string
	Image       string
	Port        int
	EnvVars     map[string]string
	ExposeType  string
	ExposedPort *int
	DomainName  *string
	HealthPath  string
	IsBlueGreen bool
	ActiveSlot  string
	Replicas    int
}

type DeployResult struct {
	ContainerID string
	Slot        string
	NetworkName string
}

func (o *Orchestrator) EnsureNetwork(ctx context.Context, projectSlug, envSlug string) (string, error) {
	networkName := fmt.Sprintf("cp-%s-%s", projectSlug, envSlug)
	_, err := o.client.CreateNetwork(ctx, networkName)
	if err != nil {
		return "", fmt.Errorf("failed to create network: %w", err)
	}
	return networkName, nil
}

func (o *Orchestrator) Deploy(ctx context.Context, cfg DeployConfig) (*DeployResult, error) {
	networkName, err := o.EnsureNetwork(ctx, cfg.ProjectSlug, cfg.EnvSlug)
	if err != nil {
		return nil, err
	}

	slot := "blue"
	if cfg.IsBlueGreen {
		// New slot is the opposite of active
		if cfg.ActiveSlot == "blue" {
			slot = "green"
		} else {
			slot = "blue"
		}
	}

	containerName := fmt.Sprintf("cp-%s-%s-%s-%s", cfg.ProjectSlug, cfg.EnvSlug, cfg.ServiceSlug, slot)

	// Remove existing container with same name if exists
	existingID, _, _ := o.client.FindContainerByName(ctx, containerName)
	if existingID != "" {
		o.client.StopContainer(ctx, existingID)
		o.client.RemoveContainer(ctx, existingID)
	}

	portBindings := map[string]string{}
	if cfg.ExposeType == "port" && cfg.ExposedPort != nil {
		portBindings[fmt.Sprintf("%d/tcp", cfg.Port)] = fmt.Sprintf("%d", *cfg.ExposedPort)
	}

	labels := map[string]string{
		"commandplane.project": cfg.ProjectSlug,
		"commandplane.env":     cfg.EnvSlug,
		"commandplane.service": cfg.ServiceSlug,
		"commandplane.slot":    slot,
	}

	if cfg.DomainName != nil && *cfg.DomainName != "" {
		labels["commandplane.domain"] = *cfg.DomainName
	}

	containerID, err := o.client.RunContainer(ctx, RunContainerOptions{
		Name:         containerName,
		Image:        cfg.Image,
		NetworkName:  networkName,
		EnvVars:      cfg.EnvVars,
		PortBindings: portBindings,
		Labels:       labels,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	// Health check
	if cfg.HealthPath != "" && cfg.ExposeType == "port" && cfg.ExposedPort != nil {
		if err := o.waitForHealthy(ctx, *cfg.ExposedPort, cfg.HealthPath, 30*time.Second); err != nil {
			// Don't fail deploy on health check failure, just log
			fmt.Printf("Health check warning: %v\n", err)
		}
	}

	return &DeployResult{
		ContainerID: containerID,
		Slot:        slot,
		NetworkName: networkName,
	}, nil
}

func (o *Orchestrator) Rollback(ctx context.Context, cfg DeployConfig) error {
	// Stop current active slot, switch to opposite
	currentSlot := cfg.ActiveSlot
	var targetSlot string
	if currentSlot == "blue" {
		targetSlot = "green"
	} else {
		targetSlot = "blue"
	}

	// Check if target slot container exists and is running
	targetContainerName := fmt.Sprintf("cp-%s-%s-%s-%s", cfg.ProjectSlug, cfg.EnvSlug, cfg.ServiceSlug, targetSlot)
	targetID, running, _ := o.client.FindContainerByName(ctx, targetContainerName)
	if targetID == "" || !running {
		return fmt.Errorf("no rollback target available in slot %s", targetSlot)
	}

	return nil // Caller updates active_slot in DB; traffic switches via proxy config
}

func (o *Orchestrator) StopService(ctx context.Context, cfg DeployConfig) error {
	for _, slot := range []string{"blue", "green"} {
		containerName := fmt.Sprintf("cp-%s-%s-%s-%s", cfg.ProjectSlug, cfg.EnvSlug, cfg.ServiceSlug, slot)
		id, _, _ := o.client.FindContainerByName(ctx, containerName)
		if id != "" {
			o.client.StopContainer(ctx, id)
			o.client.RemoveContainer(ctx, id)
		}
	}
	return nil
}

func (o *Orchestrator) waitForHealthy(ctx context.Context, port int, path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("http://localhost:%d%s", port, path)

	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil && resp.StatusCode < 500 {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("health check timed out after %v", timeout)
}

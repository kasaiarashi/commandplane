package docker

import (
	"context"
	"io"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"

	networktypes "github.com/docker/docker/api/types/network"
)

type Client struct {
	cli *client.Client
}

func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &Client{cli: cli}, nil
}

func (c *Client) CreateNetwork(ctx context.Context, name string) (string, error) {
	existing, err := c.cli.NetworkList(ctx, networktypes.ListOptions{
		Filters: filters.NewArgs(filters.Arg("name", name)),
	})
	if err != nil {
		return "", err
	}
	for _, n := range existing {
		if n.Name == name {
			return n.ID, nil
		}
	}

	resp, err := c.cli.NetworkCreate(ctx, name, networktypes.CreateOptions{
		Driver: "bridge",
	})
	if err != nil {
		return "", err
	}
	return resp.ID, nil
}

func (c *Client) RemoveNetwork(ctx context.Context, name string) error {
	return c.cli.NetworkRemove(ctx, name)
}

type RunContainerOptions struct {
	Name          string
	Image         string
	NetworkName   string
	EnvVars       map[string]string
	PortBindings  map[string]string // "8080/tcp": "hostPort"
	Labels        map[string]string
	RestartPolicy string
}

func (c *Client) RunContainer(ctx context.Context, opts RunContainerOptions) (string, error) {
	// Pull image first
	reader, err := c.cli.ImagePull(ctx, opts.Image, image.PullOptions{})
	if err != nil {
		return "", err
	}
	io.Copy(io.Discard, reader)
	reader.Close()

	// Build env slice
	env := make([]string, 0, len(opts.EnvVars))
	for k, v := range opts.EnvVars {
		env = append(env, k+"="+v)
	}

	// Port bindings
	exposedPorts := nat.PortSet{}
	portBindings := nat.PortMap{}
	for containerPort, hostPort := range opts.PortBindings {
		p := nat.Port(containerPort)
		exposedPorts[p] = struct{}{}
		portBindings[p] = []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: hostPort}}
	}

	restartPolicyMode := container.RestartPolicyUnlessStopped
	if opts.RestartPolicy != "" {
		restartPolicyMode = container.RestartPolicyMode(opts.RestartPolicy)
	}

	containerConfig := &container.Config{
		Image:        opts.Image,
		Env:          env,
		ExposedPorts: exposedPorts,
		Labels:       opts.Labels,
	}

	hostConfig := &container.HostConfig{
		PortBindings: portBindings,
		RestartPolicy: container.RestartPolicy{
			Name: restartPolicyMode,
		},
	}

	networkingConfig := &network.NetworkingConfig{}
	if opts.NetworkName != "" {
		networkingConfig.EndpointsConfig = map[string]*network.EndpointSettings{
			opts.NetworkName: {},
		}
	}

	resp, err := c.cli.ContainerCreate(ctx, containerConfig, hostConfig, networkingConfig, nil, opts.Name)
	if err != nil {
		return "", err
	}

	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return resp.ID, err
	}

	return resp.ID, nil
}

func (c *Client) StopContainer(ctx context.Context, containerID string) error {
	timeout := 30
	return c.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

func (c *Client) RemoveContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})
}

func (c *Client) GetContainerLogs(ctx context.Context, containerID string, tail string) (string, error) {
	reader, err := c.cli.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
		Timestamps: true,
	})
	if err != nil {
		return "", err
	}
	defer reader.Close()

	buf := new(strings.Builder)
	io.Copy(buf, reader)
	return buf.String(), nil
}

func (c *Client) IsContainerRunning(ctx context.Context, containerID string) (bool, error) {
	inspect, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return false, err
	}
	return inspect.State.Running, nil
}

func (c *Client) FindContainerByName(ctx context.Context, name string) (string, bool, error) {
	containers, err := c.cli.ContainerList(ctx, container.ListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.Arg("name", "/"+name)),
	})
	if err != nil {
		return "", false, err
	}
	for _, ctr := range containers {
		for _, n := range ctr.Names {
			if n == "/"+name {
				return ctr.ID, ctr.State == "running", nil
			}
		}
	}
	return "", false, nil
}

func (c *Client) GetSystemInfo(ctx context.Context) (map[string]interface{}, error) {
	info, err := c.cli.Info(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"containers_running": info.ContainersRunning,
		"containers_paused":  info.ContainersPaused,
		"containers_stopped": info.ContainersStopped,
		"images":             info.Images,
		"memory_total":       info.MemTotal,
		"ncpu":               info.NCPU,
	}, nil
}

package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type CaddyClient struct {
	adminURL string
}

func NewCaddyClient(adminURL string) *CaddyClient {
	return &CaddyClient{adminURL: adminURL}
}

type CaddyRoute struct {
	Match    []CaddyMatch  `json:"match"`
	Handle   []CaddyHandle `json:"handle"`
	Terminal bool          `json:"terminal"`
}

type CaddyMatch struct {
	Host []string `json:"host,omitempty"`
	Path []string `json:"path,omitempty"`
}

type CaddyHandle struct {
	Handler   string          `json:"handler"`
	Upstreams []CaddyUpstream `json:"upstreams,omitempty"`
	Routes    []CaddyRoute    `json:"routes,omitempty"`
}

type CaddyUpstream struct {
	Dial string `json:"dial"`
}

func (c *CaddyClient) UpsertRoute(id, domain, upstreamAddr string) error {
	route := map[string]interface{}{
		"@id": id,
		"match": []map[string]interface{}{
			{"host": []string{domain}},
		},
		"handle": []map[string]interface{}{
			{
				"handler": "reverse_proxy",
				"upstreams": []map[string]interface{}{
					{"dial": upstreamAddr},
				},
			},
		},
		"terminal": true,
	}

	data, err := json.Marshal(route)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/config/apps/http/servers/srv0/routes/%s", c.adminURL, id)
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("caddy API returned %d", resp.StatusCode)
	}
	return nil
}

func (c *CaddyClient) DeleteRoute(id string) error {
	url := fmt.Sprintf("%s/config/apps/http/servers/srv0/routes/%s", c.adminURL, id)
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func RouteID(projectSlug, envSlug, serviceSlug string) string {
	return fmt.Sprintf("cp-%s-%s-%s", projectSlug, envSlug, serviceSlug)
}

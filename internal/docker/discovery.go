package docker

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
)

type IngestFunc func(ctx context.Context, projectID string, payloads []model.IngestPayload) error

type Discovery struct {
	dockerHost string
	ingestFn   IngestFunc
	getProject func(projectName string) (id string, apiKey string, err error)

	mu      sync.Mutex
	tailers map[string]context.CancelFunc // containerID -> cancel
	client  *http.Client
}

func NewDiscovery(dockerHost string, ingestFn IngestFunc, getProject func(string) (string, string, error)) *Discovery {
	return &Discovery{
		dockerHost: dockerHost,
		ingestFn:   ingestFn,
		getProject: getProject,
		tailers:    make(map[string]context.CancelFunc),
		client: &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return net.Dial("unix", dockerHost)
				},
			},
			Timeout: 0, // no timeout for streaming
		},
	}
}

// Start begins watching Docker events and discovering existing containers.
// Returns error only if the Docker socket is unreachable (caller should treat as optional).
func (d *Discovery) Start(ctx context.Context) error {
	log.Printf("[docker] probing %s", d.dockerHost)

	if _, err := d.client.Get("http://localhost/version"); err != nil {
		return err
	}

	log.Printf("[docker] connected, discovering containers")

	if err := d.discoverExisting(ctx); err != nil {
		log.Printf("[docker] discover: %v", err)
	}

	go d.watchEvents(ctx)
	return nil
}

type containerInfo struct {
	ID     string            `json:"Id"`
	Names  []string          `json:"Names"`
	Labels map[string]string `json:"Labels"`
	State  string            `json:"State"`
}

func (d *Discovery) discoverExisting(ctx context.Context) error {
	resp, err := d.client.Get("http://localhost/containers/json?all=true")
	if err != nil {
		return fmt.Errorf("list containers: %w", err)
	}
	defer resp.Body.Close()

	var containers []containerInfo
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	for _, c := range containers {
		if c.State != "running" {
			continue
		}
		if !hasLogwiseLabel(c.Labels) {
			continue
		}
		d.startTailing(ctx, c)
	}

	return nil
}

func hasLogwiseLabel(labels map[string]string) bool {
	if labels == nil {
		return false
	}
	v, ok := labels["logwise.enable"]
	return ok && (v == "true" || v == "1")
}

func containerService(labels map[string]string, names []string) string {
	if s := labels["logwise.service"]; s != "" {
		return s
	}
	if len(names) > 0 {
		return strings.TrimPrefix(names[0], "/")
	}
	return "unknown"
}

func containerProject(labels map[string]string) string {
	return labels["logwise.project"]
}

func (d *Discovery) startTailing(ctx context.Context, c containerInfo) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.tailers[c.ID]; exists {
		return
	}

	ctx, cancel := context.WithCancel(ctx)
	d.tailers[c.ID] = cancel

	service := containerService(c.Labels, c.Names)
	projectName := containerProject(c.Labels)

	go func() {
		defer cancel()
		d.tailContainer(ctx, c.ID, service, projectName)
		d.mu.Lock()
		delete(d.tailers, c.ID)
		d.mu.Unlock()
	}()
}

func (d *Discovery) stopTailing(containerID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if cancel, ok := d.tailers[containerID]; ok {
		cancel()
		delete(d.tailers, containerID)
	}
}

func (d *Discovery) tailContainer(ctx context.Context, containerID, service, projectName string) {
	// Resolve project
	projectID, _, err := d.getProject(projectName)
	if err != nil || projectID == "" {
		// Auto-create project for this project name
		log.Printf("[docker] project %q not found, skipping container %s", projectName, containerID[:12])
		return
	}

	url := fmt.Sprintf("http://localhost/containers/%s/logs?stdout=true&stderr=true&follow=true&tail=10&timestamps=true", containerID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}

	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("[docker] tail %s: %v", containerID[:12], err)
		return
	}
	defer resp.Body.Close()

	log.Printf("[docker] tailing container %s (%s) -> project %s", containerID[:12], service, projectID)

	reader := bufio.NewReader(resp.Body)
	// Docker multiplexes stdout/stderr: header[8] + payload
	header := make([]byte, 8)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		_, err := io.ReadFull(reader, header)
		if err != nil {
			if err != io.EOF && ctx.Err() == nil {
				log.Printf("[docker] read %s: %v", containerID[:12], err)
			}
			return
		}

		size := int(header[4])<<24 | int(header[5])<<16 | int(header[6])<<8 | int(header[7])
		buf := make([]byte, size)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return
		}

		msg := string(buf)
		// Docker timestamp format: "2006-01-02T15:04:05.999999999Z "
		ts := time.Now().UTC()
		if len(msg) > 30 && msg[0] == '2' {
			if t, err := time.Parse(time.RFC3339Nano, strings.SplitN(msg, " ", 2)[0]); err == nil {
				ts = t
				msg = strings.TrimPrefix(msg, strings.SplitN(msg, " ", 2)[0]+" ")
			}
		}

		level := model.LevelInfo
		msg = strings.TrimSpace(msg)
		if strings.Contains(strings.ToUpper(msg), "ERROR") || strings.Contains(strings.ToUpper(msg), "FATAL") || strings.Contains(strings.ToUpper(msg), "PANIC") {
			level = model.LevelError
		} else if strings.Contains(strings.ToUpper(msg), "WARN") || strings.Contains(strings.ToUpper(msg), "WARNING") {
			level = model.LevelWarn
		}

		payload := model.IngestPayload{
			Service:   service,
			Level:     level,
			Message:   msg,
			Timestamp: &ts,
		}

		if err := d.ingestFn(ctx, projectID, []model.IngestPayload{payload}); err != nil {
			log.Printf("[docker] ingest %s: %v", containerID[:12], err)
		}
	}
}

type dockerEvent struct {
	Type   string `json:"Type"`
	Action string `json:"Action"`
	Actor  struct {
		ID         string            `json:"ID"`
		Attributes map[string]string `json:"Attributes"`
	} `json:"Actor"`
}

func (d *Discovery) watchEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/events?filters=%7B%22type%22%3A%5B%22container%22%5D%7D", nil)
		if err != nil {
			return
		}

		resp, err := d.client.Do(req)
		if err != nil {
			log.Printf("[docker] events: %v, retrying in 5s", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
			continue
		}

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			var evt dockerEvent
			if err := json.Unmarshal(scanner.Bytes(), &evt); err != nil {
				continue
			}
			if evt.Type != "container" {
				continue
			}
			switch evt.Action {
			case "start":
				c := containerInfo{
					ID:     evt.Actor.ID,
					Labels: evt.Actor.Attributes,
					Names:  []string{evt.Actor.Attributes["name"]},
					State:  "running",
				}
				if hasLogwiseLabel(c.Labels) {
					log.Printf("[docker] container %s started, tailing", evt.Actor.ID[:12])
					d.startTailing(ctx, c)
				}
			case "die", "stop", "kill":
				log.Printf("[docker] container %s stopped", evt.Actor.ID[:12])
				d.stopTailing(evt.Actor.ID)
			}
		}
		resp.Body.Close()
	}
}

package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ---- Slack ----

type SlackNotifier struct{}

type slackMsg struct {
	Text   string       `json:"text"`
	Blocks []slackBlock `json:"blocks,omitempty"`
}
type slackBlock struct {
	Type string    `json:"type"`
	Text slackText `json:"text,omitempty"`
}
type slackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func (n *SlackNotifier) Send(ctx context.Context, a Alert, count int64, samples []string) error {
	msg := fmt.Sprintf("🚨 *%s* — %d matching logs in %ds (threshold: %d)\n", a.Name, count, a.ThresholdWindowSeconds, a.ThresholdCount)
	if len(samples) > 0 {
		msg += "```\n" + strings.Join(samples, "\n") + "\n```"
	}

	body, _ := json.Marshal(slackMsg{Text: msg})
	return n.post(ctx, a.ChannelConfig, body)
}

func (n *SlackNotifier) post(ctx context.Context, webhookURL string, body []byte) error {
	req, _ := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("slack returned %d", resp.StatusCode)
	}
	return nil
}

// ---- Discord ----

type DiscordNotifier struct{}

func (n *DiscordNotifier) Send(ctx context.Context, a Alert, count int64, samples []string) error {
	type discordMsg struct {
		Content string `json:"content"`
	}

	msg := fmt.Sprintf("🚨 **%s** — %d matching logs in %ds (threshold: %d)\n", a.Name, count, a.ThresholdWindowSeconds, a.ThresholdCount)
	if len(samples) > 0 {
		msg += "```\n" + strings.Join(samples, "\n") + "\n```"
	}

	body, _ := json.Marshal(discordMsg{Content: msg})
	req, _ := http.NewRequestWithContext(ctx, "POST", a.ChannelConfig, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("discord returned %d", resp.StatusCode)
	}
	return nil
}

// ---- Email (SMTP placeholder) ----

type EmailNotifier struct{}

func (n *EmailNotifier) Send(ctx context.Context, a Alert, count int64, samples []string) error {
	// For MVP: log the alert. Full SMTP in v1.1.
	// The "email" channel config is a JSON with {to, smtp_host, smtp_port, ...}
	return fmt.Errorf("email notifier not implemented (use webhook instead)")
}

// ---- Generic Webhook ----

type WebhookNotifier struct{}

func (n *WebhookNotifier) Send(ctx context.Context, a Alert, count int64, samples []string) error {
	type webhookPayload struct {
		AlertName string   `json:"alert_name"`
		Count     int64    `json:"count"`
		Threshold int      `json:"threshold"`
		WindowSec int      `json:"window_seconds"`
		Samples   []string `json:"sample_logs"`
		Timestamp string   `json:"timestamp"`
	}
	payload := webhookPayload{
		AlertName: a.Name,
		Count:     count,
		Threshold: a.ThresholdCount,
		WindowSec: a.ThresholdWindowSeconds,
		Samples:   samples,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", a.ChannelConfig, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned %d", resp.StatusCode)
	}
	return nil
}

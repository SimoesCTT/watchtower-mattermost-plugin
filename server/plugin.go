package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/pluginapi"
)

type configuration struct {
	WebhookSecret   string
	AlertChannelID  string
	DiskThreshold   float64
	MemoryThreshold float64
	LoadThreshold   float64
}

type Plugin struct {
	plugin.MattermostPlugin
	client *pluginapi.Client
	botID  string
	mu     sync.RWMutex
	config *configuration
	kvMu   sync.Mutex
}

func (p *Plugin) getConfig() *configuration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.config == nil {
		return &configuration{DiskThreshold: 90, MemoryThreshold: 90, LoadThreshold: 8}
	}
	c := *p.config
	return &c
}

func (p *Plugin) OnConfigurationChange() error {
	var c configuration
	if err := p.API.LoadPluginConfiguration(&c); err != nil {
		return err
	}
	p.mu.Lock()
	p.config = &c
	p.mu.Unlock()
	return nil
}

func (p *Plugin) OnActivate() error {
	p.client = pluginapi.NewClient(p.API, p.Driver)
	botID, err := p.client.Bot.EnsureBot(&model.Bot{
		Username:    "watchtower-bot",
		DisplayName: "Watchtower",
		Description: "Linux server health alerts, by SimoesCTT.",
	}, pluginapi.ProfileImagePath("assets/icon.png"))
	if err != nil {
		return fmt.Errorf("ensure bot: %w", err)
	}
	p.botID = botID
	return p.API.RegisterCommand(&model.Command{
		Trigger:          "watchtower",
		DisplayName:      "Watchtower",
		Description:      "Linux health status from agent reports",
		AutoComplete:     true,
		AutoCompleteDesc: "Watchtower: /watchtower status|test",
		AutoCompleteHint: "status | test | help",
	})
}

const reportsKey = "watchtower-reports-v1"

func (p *Plugin) loadReports() map[string]Report {
	out := map[string]Report{}
	raw, appErr := p.API.KVGet(reportsKey)
	if appErr != nil || raw == nil {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}

func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/health":
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	case "/webhook":
	default:
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"POST only"}`, http.StatusMethodNotAllowed)
		return
	}
	cfg := p.getConfig()
	presented := r.Header.Get("X-Watchtower-Secret")
	if presented == "" {
		presented = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	if !secretOK(cfg.WebhookSecret, presented) {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	var report Report
	if !readJSONBody(w, r, 16*1024, &report) {
		return
	}
	report.Host = strings.TrimSpace(report.Host)
	if report.Host == "" || len(report.Host) > 128 ||
		report.DiskUsedPercent < 0 || report.DiskUsedPercent > 100 ||
		report.MemoryUsedPercent < 0 || report.MemoryUsedPercent > 100 ||
		report.Load1 < 0 || len(report.FailedServices) > 50 {
		http.Error(w, `{"error":"invalid report fields"}`, http.StatusBadRequest)
		return
	}
	for _, svc := range report.FailedServices {
		if len(svc) > 128 {
			http.Error(w, `{"error":"invalid service name"}`, http.StatusBadRequest)
			return
		}
	}
	report.ReceivedAt = time.Now().Unix()
	breaches := evaluate(report, thresholds{cfg.DiskThreshold, cfg.MemoryThreshold, cfg.LoadThreshold})

	p.kvMu.Lock()
	all := p.loadReports()
	if _, exists := all[report.Host]; !exists && len(all) >= 200 {
		p.kvMu.Unlock()
		http.Error(w, `{"error":"host limit reached"}`, http.StatusTooManyRequests)
		return
	}
	all[report.Host] = report
	if raw, err := json.Marshal(all); err == nil {
		_ = p.API.KVSet(reportsKey, raw)
	}
	p.kvMu.Unlock()

	posted := false
	if len(breaches) > 0 && cfg.AlertChannelID != "" {
		post := &model.Post{UserId: p.botID, ChannelId: cfg.AlertChannelID, Message: formatReport(report, breaches)}
		if _, appErr := p.API.CreatePost(post); appErr == nil {
			posted = true
		} else {
			p.API.LogWarn("watchtower: alert post failed", "error", appErr.Error())
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"host": report.Host, "healthy": len(breaches) == 0, "breaches": breaches, "posted": posted,
	})
}

const watchtowerHelp = "#### Watchtower\n" +
	"- Agents POST health JSON to `/plugins/com.simoesctt.watchtower/webhook` with header `X-Watchtower-Secret`.\n" +
	"- `/watchtower status` — last report per host.\n" +
	"- `/watchtower test` — synthetic unhealthy report.\n" +
	"- `/watchtower help` — this text."

func (p *Plugin) ExecuteCommand(_ *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	rest := strings.TrimSpace(strings.TrimPrefix(args.Command, "/watchtower"))
	sub, _, _ := strings.Cut(rest, " ")
	cfg := p.getConfig()
	t := thresholds{cfg.DiskThreshold, cfg.MemoryThreshold, cfg.LoadThreshold}
	switch strings.ToLower(sub) {
	case "", "help":
		return ephemeral(watchtowerHelp), nil
	case "status":
		p.kvMu.Lock()
		all := p.loadReports()
		p.kvMu.Unlock()
		if len(all) == 0 {
			return ephemeral("No Watchtower reports received yet. Check the agent and webhook secret."), nil
		}
		hosts := make([]string, 0, len(all))
		for h := range all {
			hosts = append(hosts, h)
		}
		sort.Strings(hosts)
		var b strings.Builder
		b.WriteString("#### Watchtower status\n")
		for _, h := range hosts {
			r := all[h]
			breaches := evaluate(r, t)
			icon := "✅"
			if len(breaches) > 0 {
				icon = "🚨"
			}
			fmt.Fprintf(&b, "- %s `%s` (%s): disk %.1f%%, memory %.1f%%, load1 %.2f",
				icon, h, reportAge(r, time.Now()), r.DiskUsedPercent, r.MemoryUsedPercent, r.Load1)
			if len(breaches) > 0 {
				fmt.Fprintf(&b, " — %s", strings.Join(breaches, "; "))
			}
			b.WriteString("\n")
		}
		return ephemeral(truncate(b.String(), 8000)), nil
	case "test":
		r := Report{Host: "watchtower.test", DiskUsedPercent: 96, MemoryUsedPercent: 55,
			Load1: 2.0, CPUCount: 4, FailedServices: []string{"example.service"}, ReceivedAt: time.Now().Unix()}
		return inChannel("Synthetic test report:\n" + formatReport(r, evaluate(r, t))), nil
	default:
		return ephemeral(watchtowerHelp), nil
	}
}

func main() { plugin.ClientMain(&Plugin{}) }

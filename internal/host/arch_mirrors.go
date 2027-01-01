package host

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

// Запрос выполняется только к Arch. Адреса локальных зеркал остаются на машине.
func archMirrors(ctx context.Context) ([]facts.Mirror, error) {
	servers, err := run(ctx, "pacman-conf", "-r", "core", "Server")
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://archlinux.org/mirrors/status/json/", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("статус зеркал Arch недоступен")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("статус зеркал Arch: HTTP %d", resp.StatusCode)
	}
	return mirrorStats(strings.Fields(string(servers)), io.LimitReader(resp.Body, 4<<20))
}

func mirrorStats(servers []string, body io.Reader) ([]facts.Mirror, error) {
	var data struct {
		URLs []struct {
			URL        string  `json:"url"`
			Active     bool    `json:"active"`
			Delay      *int    `json:"delay"`
			Completion float64 `json:"completion_pct"`
		} `json:"urls"`
	}
	if err := json.NewDecoder(body).Decode(&data); err != nil || len(data.URLs) == 0 {
		return nil, fmt.Errorf("некорректный статус зеркал")
	}
	var result []facts.Mirror
	for i, server := range servers[:min(20, len(servers))] {
		u, err := url.Parse(server)
		if err != nil || u.Host == "" || u.User != nil {
			continue
		}
		prefix, _, ok := strings.Cut(u.Path, "/core/os/")
		if !ok {
			continue
		}
		base := u.Scheme + "://" + u.Host + prefix + "/"
		for _, record := range data.URLs {
			if record.URL == base {
				result = append(result, facts.Mirror{Position: i + 1, Active: record.Active, Delay: record.Delay, Completion: record.Completion})
				break
			}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("для настроенных зеркал нет данных Arch")
	}
	return result, nil
}

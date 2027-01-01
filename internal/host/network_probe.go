package host

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

// Модуль не может подставить адрес назначения или параметры запроса.
const testDomain = "archlinux.org"

func probe(ctx context.Context, id string) (facts.Probe, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	switch id {
	case "network.dns":
		ips, err := net.DefaultResolver.LookupHost(ctx, testDomain)
		if err != nil || len(ips) == 0 {
			return facts.Probe{State: "dns"}, nil
		}
		return facts.Probe{State: "ok"}, nil
	case "network.internet":
		client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		req, err := http.NewRequestWithContext(ctx, "HEAD", "https://"+testDomain+"/", nil)
		if err != nil {
			return facts.Probe{}, err
		}
		resp, err := client.Do(req)
		if err != nil {
			var dns *net.DNSError
			if errors.As(err, &dns) {
				return facts.Probe{State: "dns"}, nil
			}
			return facts.Probe{State: "https"}, nil
		}
		resp.Body.Close()
		return facts.Probe{State: "http", Code: resp.StatusCode}, nil
	case "network.latency":
		cmd := exec.CommandContext(ctx, "ping", "-n", "-c", "3", "-W", "2", testDomain)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		cmd.WaitDelay = time.Second
		out, err := cmd.Output()
		var exit *exec.ExitError
		if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
			return facts.Probe{}, fmt.Errorf("ping: измерение недоступно")
		}
		return parsePing(string(out))
	}
	return facts.Probe{}, fmt.Errorf("неизвестное сетевое измерение")
}

var packetSummary = regexp.MustCompile(`([0-9]+) packets transmitted, ([0-9]+) received`)
var pingTimes = regexp.MustCompile(`min/avg/max/[^=]+ = [0-9.]+/([0-9.]+)/`)

func parsePing(raw string) (facts.Probe, error) {
	var v facts.Probe
	m := packetSummary.FindStringSubmatch(raw)
	if m == nil {
		return v, fmt.Errorf("ping: нет статистики")
	}
	v.State = "icmp"
	v.Sent, _ = strconv.Atoi(m[1])
	v.Received, _ = strconv.Atoi(m[2])
	if v.Sent != 3 || v.Received > v.Sent {
		return v, fmt.Errorf("ping: неполный замер")
	}
	if v.Received == 0 {
		return v, nil
	}
	times := pingTimes.FindStringSubmatch(raw)
	if times == nil {
		return v, fmt.Errorf("ping: нет времени ответа")
	}
	var err error
	v.Milliseconds, err = strconv.ParseFloat(times[1], 64)
	return v, err
}

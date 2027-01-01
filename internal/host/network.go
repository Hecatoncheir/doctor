package host

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

type netSample struct {
	linkOnce, routeOnce sync.Once
	links               []facts.Link
	routes              facts.Routes
	linkErr, routeErr   error
}

func (n *netSample) read(ctx context.Context, id string) (any, error) {
	switch id {
	case "network.proxy":
		return proxyNames(os.Getenv), nil
	case "network.wifi":
		data, err := os.ReadFile("/proc/net/wireless")
		if err != nil {
			return nil, fmt.Errorf("нет данных Wi-Fi")
		}
		return wireless(string(data))
	case "network.traffic":
		return traffic(ctx)
	}
	n.linkOnce.Do(func() { n.links, n.linkErr = readLinks() })
	if n.linkErr != nil {
		return nil, n.linkErr
	}
	if id == "network.interfaces" || id == "network.mtu" {
		return n.links, nil
	}
	n.routeOnce.Do(func() { n.routes, n.routeErr = readRoutes(ctx, n.links) })
	if n.routeErr != nil {
		return nil, n.routeErr
	}
	switch id {
	case "network.gateway", "network.ipv6", "network.vpn":
		return n.routes, nil
	case "network.dns", "network.internet", "network.latency":
		if !n.routes.Online {
			return facts.Probe{State: "offline"}, nil
		}
		if len(n.routes.Gateways) == 0 {
			return facts.Probe{State: "route"}, nil
		}
		return probe(ctx, id)
	}
	return nil, fmt.Errorf("нет источника сети")
}

// Из переменных окружения берём только факт настройки, без значений и адресов.
func proxyNames(get func(string) string) []string {
	names := []string{}
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY"} {
		if get(name) != "" || get(strings.ToLower(name)) != "" {
			names = append(names, name)
		}
	}
	return names
}

func readLinks() ([]facts.Link, error) {
	devs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := []facts.Link{}
	for _, dev := range devs {
		if dev.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := dev.Addrs()
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать адреса интерфейсов")
		}
		l := facts.Link{Name: dev.Name, MTU: dev.MTU, Up: dev.Flags&net.FlagUp != 0 && dev.Flags&net.FlagRunning != 0, Addresses: []string{}}
		for _, addr := range addrs {
			l.Addresses = append(l.Addresses, addr.String())
		}
		l.Tunnel = isTunnel(dev.Name)
		out = append(out, l)
	}
	return out, nil
}

func isTunnel(name string) bool {
	path := filepath.Join("/sys/class/net", name)
	if _, err := os.Stat(filepath.Join(path, "tun_flags")); err == nil {
		return true
	}
	return sysValue(path, "type") == "65534" || strings.HasPrefix(name, "ppp")
}

type routeRow struct {
	Dst     string   `json:"dst"`
	Gateway string   `json:"gateway"`
	Dev     string   `json:"dev"`
	Flags   []string `json:"flags"`
	Type    string   `json:"type"`
}

func readRoutes(ctx context.Context, links []facts.Link) (facts.Routes, error) {
	v := linkState(links)
	if !v.Online {
		return v, nil
	}
	for _, family := range []string{"-4", "-6"} {
		raw, err := run(ctx, "ip", "-j", family, "route", "show", "table", "all")
		if err != nil {
			return v, err
		}
		var rows []routeRow
		if err = json.Unmarshal(raw, &rows); err != nil || rows == nil {
			return v, fmt.Errorf("ip: нет маршрутов в формате JSON")
		}
		addRoutes(&v, rows, family == "-6")
	}
	return v, nil
}

func linkState(links []facts.Link) facts.Routes {
	v := facts.Routes{Gateways: []string{}, Tunnels: map[string]int{}}
	for _, l := range links {
		if !l.Up {
			continue
		}
		v.Online = true
		if l.Tunnel {
			v.Tunnels[l.Name] = 0
		}
		for _, addr := range l.Addresses {
			ip, _, _ := net.ParseCIDR(addr)
			if ip.To4() == nil && ip.IsGlobalUnicast() {
				v.IPv6Address = true
			}
		}
	}
	return v
}

func addRoutes(v *facts.Routes, rows []routeRow, ipv6 bool) {
	for _, r := range rows {
		if r.Dev == "" || r.Dev == "lo" || r.Type != "" && r.Type != "unicast" || slices.Contains(r.Flags, "linkdown") {
			continue
		}
		if _, ok := v.Tunnels[r.Dev]; ok {
			v.Tunnels[r.Dev]++
		}
		if r.Dst != "default" {
			continue
		}
		label := "IPv4"
		if ipv6 {
			label = "IPv6"
			v.IPv6 = true
		}
		v.Gateways = append(v.Gateways, strings.TrimSpace(label+" · "+r.Dev+" "+r.Gateway))
	}
}

func wireless(raw string) ([]facts.Wireless, error) {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 2 || !strings.Contains(lines[0], "Quality") {
		return nil, fmt.Errorf("нет данных Wi-Fi")
	}
	result := []facts.Wireless{}
	for _, line := range lines[2:] {
		f := strings.Fields(line)
		if len(f) < 4 {
			return nil, fmt.Errorf("нет данных сигнала")
		}
		q, err := strconv.ParseFloat(f[2], 64)
		s, e := strconv.ParseFloat(f[3], 64)
		if err != nil || e != nil {
			return nil, fmt.Errorf("неверный уровень сигнала")
		}
		result = append(result, facts.Wireless{Name: strings.TrimSuffix(f[0], ":"), Quality: q, Signal: s})
	}
	return result, nil
}

func linkCounters() map[string][2]uint64 {
	result := map[string][2]uint64{}
	dirs, _ := filepath.Glob("/sys/class/net/*")
	for _, dir := range dirs {
		if filepath.Base(dir) == "lo" {
			continue
		}
		root := filepath.Join(dir, "statistics")
		rx, e := strconv.ParseUint(sysValue(root, "rx_bytes"), 10, 64)
		tx, err := strconv.ParseUint(sysValue(root, "tx_bytes"), 10, 64)
		if err == nil && e == nil {
			result[filepath.Base(dir)] = [2]uint64{rx, tx}
		}
	}
	return result
}

func traffic(ctx context.Context) ([]facts.Traffic, error) {
	before := linkCounters()
	start := time.Now()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(500 * time.Millisecond):
	}
	after := linkCounters()
	elapsed := time.Since(start).Seconds()
	out := []facts.Traffic{}
	for name, b := range before {
		a, ok := after[name]
		if !ok || a[0] < b[0] || a[1] < b[1] {
			continue
		}
		out = append(out, facts.Traffic{Name: name, Rx: float64(a[0]-b[0]) / elapsed, Tx: float64(a[1]-b[1]) / elapsed})
	}
	slices.SortFunc(out, func(a, b facts.Traffic) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

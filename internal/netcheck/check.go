package netcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func Register(id, name, en string) {
	words := map[string]string{
		"name": en, "unknown": "Data unavailable", "none": "No active interfaces. Offline mode", "up": "Active interfaces", "noaddr": "No address",
		"route": "No default route", "routes": "Default routes", "vpn": "Possible tunnel interfaces", "tunnel": "No active tunnel interfaces detected",
		"ipv6": "IPv6 address and default route", "noipv6": "IPv6 is not configured", "partial": "Only address or route available for IPv6",
		"dns": "Unable to resolve archlinux.org", "https": "HTTPS connection to archlinux.org failed",
		"ok": "Resolved archlinux.org", "failed": "No ICMP replies. ICMP may be blocked", "received": "Replies", "ms": "ms",
		"proxy": "Proxy variables", "wifi": "No Wi-Fi signal data", "signal": "Signal", "quality": "Quality",
		"traffic": "Traffic per interface", "rate": "KiB/s", "tool": "Read routing tables", "ping": "Measure latency and packet loss",
	}
	c := sdk.Check{ID: id, Name: name, Version: "1.0.0", Category: "network", Profiles: []string{"network"}, Platforms: []string{"linux"},
		Execution: &sdk.Execution{Cost: "light"}, Requires: []string{id}, Translations: sdk.Translations{"en": words}, Run: func(in sdk.Input) sdk.Result { return evaluate(in, id) }}
	switch id {
	case "network.internet", "network.dns", "network.latency":
		c.Execution = &sdk.Execution{Cost: "periodic", Network: true}
	case "network.traffic", "network.wifi":
		c.Monitoring = &sdk.Monitoring{Supported: true, Interval: 5}
	}
	switch id {
	case "network.gateway", "network.vpn", "network.ipv6", "network.dns", "network.latency", "network.internet":
		c.Tools = []sdk.Tool{{Binary: "ip", Description: "Получить таблицу маршрутов", Packages: map[string]string{"arch": "iproute2"}}}
		words["tool.ip"] = words["tool"]
	}
	if id == "network.latency" {
		c.Tools = append(c.Tools, sdk.Tool{Binary: "ping", Description: "Измерить задержку и потери", Packages: map[string]string{"arch": "iputils"}})
		words["tool.ping"] = words["ping"]
	}
	sdk.Register(c)
}

func unknown(in sdk.Input) sdk.Result {
	return sdk.Unknown(in.Text("unknown", "Данные недоступны"))
}
func offline(in sdk.Input) sdk.Result {
	return sdk.Skip(in.Text("none", "Нет активных интерфейсов. Автономный режим"))
}

func evaluate(in sdk.Input, id string) sdk.Result {
	switch id {
	case "network.interfaces", "network.mtu":
		return links(in, id)
	case "network.gateway", "network.vpn", "network.ipv6":
		return routes(in, id)
	case "network.wifi":
		return wifi(in, id)
	case "network.traffic":
		return traffic(in, id)
	case "network.proxy":
		keys, err := sdk.Fact[[]string](in, id)
		if err != nil || keys == nil {
			return unknown(in)
		}
		r := sdk.Info(fmt.Sprintf("%s · %d", in.Text("proxy", "Переменные прокси"), len(keys)))
		r.Details = keys
		return r
	default:
		return probe(in, id)
	}
}

func links(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.Link](in, id)
	if err != nil || v == nil {
		return unknown(in)
	}
	r := sdk.Pass("")
	for _, l := range v {
		if !l.Up {
			continue
		}
		text := strings.Join(l.Addresses, ", ")
		if id == "network.mtu" {
			text = fmt.Sprintf("MTU %d", l.MTU)
			if l.MTU < 1280 && strings.Contains(strings.Join(l.Addresses, ","), ":") {
				r.Status = "WARN"
			}
		} else if text == "" {
			text = in.Text("noaddr", "Нет адреса")
			r.Status = "WARN"
		}
		r.Details = append(r.Details, l.Name+" · "+text)
	}
	if len(r.Details) == 0 {
		return offline(in)
	}
	r.Message = fmt.Sprintf("%s · %d", in.Text("up", "Активные интерфейсы"), len(r.Details))
	return r
}

func routes(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.Routes](in, id)
	if err != nil || v.Gateways == nil || v.Tunnels == nil {
		return unknown(in)
	}
	if !v.Online {
		return offline(in)
	}
	switch id {
	case "network.ipv6":
		if v.IPv6 && v.IPv6Address {
			return sdk.Pass(in.Text("ipv6", "Есть адрес и маршрут IPv6"))
		}
		if !v.IPv6 && !v.IPv6Address {
			return sdk.Skip(in.Text("noipv6", "IPv6 не настроен"))
		}
		return sdk.Info(in.Text("partial", "Для IPv6 обнаружен только адрес или только маршрут"))
	case "network.vpn":
		if len(v.Tunnels) == 0 {
			return sdk.Skip(in.Text("tunnel", "Активные туннели не обнаружены"))
		}
		r := sdk.Info(fmt.Sprintf("%s · %d", in.Text("vpn", "Возможные туннельные интерфейсы"), len(v.Tunnels)))
		for name, n := range v.Tunnels {
			r.Details = append(r.Details, fmt.Sprintf("%s · %d", name, n))
		}
		slices.Sort(r.Details)
		return r
	}
	if len(v.Gateways) == 0 {
		return sdk.Warn(in.Text("route", "Нет маршрута по умолчанию"))
	}
	r := sdk.Pass(fmt.Sprintf("%s · %d", in.Text("routes", "Маршруты по умолчанию"), len(v.Gateways)))
	r.Details = v.Gateways
	return r
}

func wifi(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.Wireless](in, id)
	if err != nil || v == nil {
		return unknown(in)
	}
	if len(v) == 0 {
		return sdk.Skip(in.Text("wifi", "Нет данных о сигнале Wi-Fi"))
	}
	r := sdk.Info("")
	for _, w := range v {
		text := fmt.Sprintf("%s · %s %.0f · %s %.0f", w.Name, in.Text("quality", "Качество"), w.Quality, in.Text("signal", "Сигнал"), w.Signal)
		if w.Signal < 0 {
			text += " dBm"
		}
		if w.Signal < -75 {
			r.Status = "WARN"
		}
		r.Details = append(r.Details, text)
	}
	r.Message = r.Details[0]
	return r
}

func traffic(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.Traffic](in, id)
	if err != nil || v == nil {
		return unknown(in)
	}
	if len(v) == 0 {
		return sdk.Skip(in.Text("unknown", "Данные недоступны"))
	}
	r := sdk.Info(in.Text("traffic", "Трафик по интерфейсам"))
	for _, l := range v {
		r.Details = append(r.Details, fmt.Sprintf("%s · ↓ %.1f ↑ %.1f %s", l.Name, l.Rx/1024, l.Tx/1024, in.Text("rate", "КиБ/с")))
	}
	return r
}

func probe(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.Probe](in, id)
	if err != nil {
		return unknown(in)
	}
	switch v.State {
	case "offline":
		return offline(in)
	case "route":
		return sdk.Warn(in.Text("route", "Нет маршрута по умолчанию"))
	case "dns":
		return sdk.Warn(in.Text("dns", "Не удалось определить адрес archlinux.org"))
	case "https":
		return sdk.Warn(in.Text("https", "Не удалось подключиться по HTTPS к archlinux.org"))
	case "ok":
		return sdk.Pass(in.Text("ok", "Получен адрес archlinux.org"))
	case "http":
		text := fmt.Sprintf("https://archlinux.org/ · HTTP %d", v.Code)
		if v.Code >= 200 && v.Code < 400 {
			return sdk.Pass(text)
		}
		return sdk.Warn(text)
	case "icmp":
		if v.Sent <= 0 || v.Received > v.Sent || v.Received < 0 {
			return unknown(in)
		}
		if v.Received == 0 {
			return sdk.Warn(in.Text("failed", "Нет ответов ICMP. Возможна фильтрация ICMP"))
		}
		loss := 100 * (1 - float64(v.Received)/float64(v.Sent))
		r := sdk.Pass(fmt.Sprintf("archlinux.org · %.1f %s · %s %d/%d", v.Milliseconds, in.Text("ms", "мс"), in.Text("received", "Ответы"), v.Received, v.Sent))
		if loss > 0 {
			r.Status = "WARN"
		}
		r.Metrics = []sdk.Metric{{Key: "icmp.loss", Label: "ICMP", Value: loss, Unit: "%", Kind: "gauge"}, {Key: "icmp.rtt", Label: "RTT", Value: v.Milliseconds, Unit: "ms", Kind: "gauge"}}
		return r
	}
	return unknown(in)
}

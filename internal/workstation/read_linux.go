package workstation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Запросы к локальным службам не принимают адреса и аргументы от модулей.
func Read(ctx context.Context, key string) (Data, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Data{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if Heavy(key) {
		group := map[string]string{"dev.caches": "dev", "gaming.shaders": "shaders", "ai.models": "models", "ai.duplicates": "models"}[key]
		v, err := inspect(ctx, home, group, nil, time.Now().Add(-30*24*time.Hour))
		if key == "ai.duplicates" && err == nil {
			err = v.duplicates(ctx, home)
		}
		return v.data, err
	}
	d := newData()
	switch key {
	case "dev.toolchains":
		d.binaries("git git-lfs go node npm pnpm yarn python python3 pip pyenv uv rustc rustup cargo gcc clang cmake ninja")
		d.Present["venv"] = exists(os.Getenv("VIRTUAL_ENV"))
		if d.Present["go"] {
			for _, name := range []string{"GOROOT", "GOPATH", "GOCACHE", "GOMODCACHE"} {
				path, err := output(ctx, "go", "env", name)
				if err != nil {
					d.Missing = append(d.Missing, name)
					continue
				}
				d.Present[name] = exists(strings.Split(path, ":")[0])
			}
		}
	case "dev.mobile":
		d.binaries("adb emulator sdkmanager flutter java javac gradle mvn")
		for _, root := range []string{os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"), filepath.Join(home, "Android/Sdk"), "/opt/android-sdk"} {
			if !exists(root) {
				continue
			}
			d.Present["android.sdk"] = true
			for _, name := range []string{"platforms", "ndk", "system-images", "build-tools", "emulator"} {
				d.Values[name] += entries(filepath.Join(root, name))
			}
			break
		}
		d.Values["avd"] = glob(filepath.Join(home, ".android/avd/*.avd"))
	case "dev.containers":
		d.binaries("docker podman")
		for _, name := range []string{"docker", "podman"} {
			if d.Present[name] {
				d.containers(ctx, name)
			}
		}
	case "gaming.steam":
		d.steam(home)
	case "gaming.runtime":
		d.runtime(home)
	case "ai.compute":
		d.compute(ctx)
	case "ai.ollama":
		d.ollama(ctx)
	default:
		return Data{}, errors.New("неизвестный источник")
	}
	return d, ctx.Err()
}

func exists(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}
func entries(path string) int64 { list, _ := os.ReadDir(path); return int64(len(list)) }
func glob(pattern string) int64 { paths, _ := filepath.Glob(pattern); return int64(len(paths)) }

func (d Data) binaries(names string) {
	for _, name := range strings.Fields(names) {
		_, err := exec.LookPath(name)
		d.Present[name] = err == nil
	}
}

type buffer struct{ strings.Builder }

func (b *buffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 2<<20 {
		return 0, errors.New("слишком большой ответ")
	}
	return b.Builder.Write(p)
}

func output(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = "/"
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GOTOOLCHAIN=local", "GOWORK=off", "GOENV=off")
	cmd.WaitDelay = time.Second
	var b buffer
	cmd.Stdout = &b
	err := cmd.Run()
	return strings.TrimSpace(b.String()), err
}

// Прямой доступ к локальным API через Unix-сокеты исключает запуск
// отключённого Podman и подключение к удалённому контексту Docker.
func (d *Data) containers(ctx context.Context, name string) {
	socket := filepath.Join("/run/user", strconv.Itoa(os.Getuid()), name, name+".sock")
	if name == "docker" && !exists(socket) {
		socket = "/var/run/docker.sock"
	}
	if !exists(socket) {
		d.Missing = append(d.Missing, name)
		return
	}
	var df struct {
		Containers []json.RawMessage
		Images     []json.RawMessage
		Volumes    []json.RawMessage
		BuildCache []struct{ Size int64 }
	}
	err := getJSON(ctx, localSocket(socket), "http://localhost/system/df", &df)
	if err != nil {
		d.Missing = append(d.Missing, name)
		return
	}
	d.Present[name+".active"] = true
	d.Values[name+".containers"] = int64(len(df.Containers))
	d.Values[name+".images"] = int64(len(df.Images))
	d.Values[name+".volumes"] = int64(len(df.Volumes))
	d.Values[name+".build-cache"] = int64(len(df.BuildCache))
	for _, c := range df.BuildCache {
		d.Values[name+".build.bytes"] += c.Size
	}
}

func getJSON(ctx context.Context, tr *http.Transport, url string, result any) error {
	client := http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(result)
}

func localSocket(path string) *http.Transport {
	return &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}
}

func (d *Data) ollama(ctx context.Context) {
	d.binaries("ollama")
	for _, key := range []string{"tags", "ps"} {
		var reply struct {
			Models []struct {
				Size int64
				VRAM int64 `json:"size_vram"`
			}
		}
		if err := getJSON(ctx, &http.Transport{}, "http://127.0.0.1:11434/api/"+key, &reply); err != nil {
			d.Missing = append(d.Missing, key)
			continue
		}
		d.Present["ollama.active"] = true
		d.Values["ollama."+key] = int64(len(reply.Models))
		for _, m := range reply.Models {
			if key == "ps" {
				d.Values["vram.bytes"] += m.VRAM
			} else {
				d.Values["models.bytes"] += m.Size
			}
		}
	}
	for _, port := range []string{"8080", "1234"} {
		var result struct{ Data []json.RawMessage }
		if err := getJSON(ctx, &http.Transport{}, "http://127.0.0.1:"+port+"/v1/models", &result); err == nil && result.Data != nil {
			d.Values["localhost."+port] = int64(len(result.Data))
		}
	}
}

func (d *Data) compute(ctx context.Context) {
	d.binaries("nvcc nvidia-smi rocminfo rocm-smi hipcc")
	if d.Present["nvidia-smi"] {
		data, err := output(ctx, "nvidia-smi", "--query-gpu=driver_version,memory.total", "--format=csv,noheader,nounits")
		if err != nil {
			d.Missing = append(d.Missing, "nvidia-smi")
		} else {
			for line := range strings.Lines(data) {
				var major, minor, mib int64
				parts := strings.Split(strings.TrimSpace(line), ",")
				if len(parts) != 2 {
					continue
				}
				if _, err := fmt.Sscanf(parts[0], "%d.%d", &major, &minor); err != nil {
					continue
				}
				mib, _ = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
				d.Values["nvidia.driver"] = major
				d.Values["nvidia.minor"] = minor
				d.Values["gpu.count"]++
				d.Values["vram.bytes"] += mib << 20
			}
		}
	}
	if d.Present["nvcc"] {
		data, _ := output(ctx, "nvcc", "--version")
		match := regexp.MustCompile(`release ([0-9]+)\.`).FindStringSubmatch(data)
		if len(match) == 2 {
			d.Values["cuda.major"], _ = strconv.ParseInt(match[1], 10, 64)
		} else {
			d.Missing = append(d.Missing, "nvcc")
		}
	}
	if d.Present["rocminfo"] {
		data, err := output(ctx, "rocminfo")
		if err != nil {
			d.Missing = append(d.Missing, "rocminfo")
		} else {
			d.Values["rocm.gpus"] = int64(len(regexp.MustCompile(`(?m)^\s*Name:\s+gfx[0-9]+`).FindAllString(data, -1)))
		}
	}
	d.Present["/dev/kfd"] = exists("/dev/kfd")
}

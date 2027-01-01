package host

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Аргументы команд фиксированы. На границу WASM попадают только числовые
// показатели, имена проблемных служб и уже сгруппированные события.
func platformFact(ctx context.Context, platform, key string) (any, error) {
	switch platform {
	case "windows":
		return windowsFact(ctx, key)
	case "darwin":
		return macFact(ctx, key)
	}
	return nil, errors.New("для этой ОС нет источника данных")
}

const winPrelude = `$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
`

func windowsFact(ctx context.Context, key string) (any, error) {
	scripts := map[string]string{
		"system.memory": `$os=Get-CimInstance Win32_OperatingSystem
@{total=1024L*$os.TotalVisibleMemorySize;available=1024L*$os.FreePhysicalMemory}|ConvertTo-Json -Compress`,
		"system.failed": `$services=Get-CimInstance Win32_Service -Filter "State='Stopped' AND StartMode='Auto'"
$names=@($services | Where-Object { $_.ExitCode -notin 0,1077 } | ForEach-Object { $_.Name })
ConvertTo-Json -InputObject $names -Compress`,
		"system.journal": `$errors=Get-WinEvent -LogName System -MaxEvents 5000 | Where-Object { $_.Level -in 1,2 }
$result=@($errors | Group-Object Level | ForEach-Object {
 @{kind="EventLog.$($_.Name)";count=$_.Count;first=$_.Group[-1].TimeCreated.ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ");last=$_.Group[0].TimeCreated.ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")}
})
ConvertTo-Json -InputObject $result -Compress`,
	}
	script, ok := scripts[key]
	if !ok {
		return nil, errors.New("нет источника Windows")
	}
	root := os.Getenv("SystemRoot")
	if !filepath.IsAbs(root) {
		return nil, errors.New("не задан SystemRoot")
	}
	name := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	out, err := platformOutput(ctx, name, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", winPrelude+script)
	if err != nil {
		return nil, err
	}
	if !json.Valid(out) {
		return nil, errors.New("некорректный ответ Windows")
	}
	return json.RawMessage(out), nil
}

func platformOutput(ctx context.Context, program string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = time.Second
	output := limitedOutput{max: 8 << 20}
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(program), err)
	}
	return output.buf.Bytes(), nil
}

func macFact(ctx context.Context, key string) (any, error) {
	switch key {
	case "system.memory":
		total, err := run(ctx, "/usr/sbin/sysctl", "-n", "hw.memsize")
		if err != nil {
			return nil, err
		}
		data, err := run(ctx, "/usr/bin/vm_stat")
		if err != nil {
			return nil, err
		}
		return macMemory(string(total), string(data))
	case "system.failed":
		out, err := run(ctx, "/bin/launchctl", "list")
		if err != nil {
			return nil, err
		}
		return launchFailures(string(out))
	case "system.journal":
		return unifiedLog(ctx)
	}
	return nil, errors.New("нет источника macOS")
}

func macMemory(size, data string) (p.Memory, error) {
	var m p.Memory
	var page uint64
	total, err := strconv.ParseUint(strings.TrimSpace(size), 10, 64)
	header, body, _ := strings.Cut(data, "\n")
	if _, scanErr := fmt.Sscanf(header, "Mach Virtual Memory Statistics: (page size of %d bytes)", &page); scanErr != nil || page == 0 || err != nil || total == 0 {
		return m, errors.New("неизвестный размер памяти или страницы")
	}
	pages := map[string]uint64{}
	for line := range strings.Lines(body) {
		name, raw, _ := strings.Cut(line, ":")
		n, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(raw), "."), 10, 64)
		if err == nil {
			pages[name] = n
		}
	}
	if _, ok := pages["Pages free"]; !ok {
		return m, errors.New("нет свободных страниц")
	}
	m.Total = total
	m.Available = (pages["Pages free"] + pages["Pages inactive"] + pages["Pages speculative"]) * page
	return m, nil
}

func launchFailures(data string) ([]string, error) {
	names := []string{}
	if !strings.HasPrefix(data, "PID") {
		return nil, errors.New("неизвестный ответ launchd")
	}
	for line := range strings.Lines(data) {
		parts := strings.Fields(line)
		if len(parts) != 3 || parts[0] != "-" {
			continue
		}
		code, err := strconv.Atoi(parts[1])
		if err == nil && code > 0 {
			names = append(names, parts[2])
		}
	}
	return names, nil
}

func unifiedLog(ctx context.Context) ([]facts.EventGroup, error) {
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/log", "show", "--last", "2m", "--style", "ndjson", "--predicate", `messageType == error OR messageType == fault`)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	groups, parseErr := macLog(out)
	if parseErr != nil {
		cancel()
	}
	return groups, errors.Join(parseErr, cmd.Wait())
}

func macLog(data io.Reader) ([]facts.EventGroup, error) {
	groups := eventGroups{"system.journal": {}}
	scanner := bufio.NewScanner(data)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		var entry struct{ Timestamp, MessageType string }
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, errors.New("некорректная запись Unified Logging")
		}
		if entry.MessageType != "Error" && entry.MessageType != "Fault" {
			continue
		}
		stamp, err := time.Parse("2006-01-02 15:04:05.999999999-0700", entry.Timestamp)
		if err != nil {
			return nil, errors.New("неизвестный формат времени Unified Logging")
		}
		groups.record("system.journal", entry.MessageType, stamp.UTC().Format(time.RFC3339))
	}
	return groups["system.journal"], scanner.Err()
}

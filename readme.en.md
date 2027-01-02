<p align="right"><a href="readme.md">Русский</a> · <strong>English</strong></p>

<a id="doctor" href="https://hecatoncheir.github.io/doctor/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/night-en.png">
    <img src="docs/images/day-en.png" width="100%" alt="Doctor — diagnostics in your terminal">
  </picture>
</a>

<p align="center">
  <a href="https://hecatoncheir.github.io/doctor/">Website</a> ·
  <a href="https://hecatoncheir.github.io/doctor/#install"><strong>Download&nbsp;Doctor</strong></a> ·
  <a href="https://hecatoncheir.github.io/doctor/#demo">Demo</a> ·
  <a href="https://hecatoncheir.github.io/doctor/#checks">Check&nbsp;catalog</a> ·
  <a href="changelog.md">What's&nbsp;new</a>
</p>

**Doctor** helps you find out why your computer is slow, runs hot, or takes a long time to boot. Run `doctor` for a system overview or [start with a symptom](#diagnose-a-symptom). Results appear as each check finishes.

![Doctor on Arch Linux. The left pane lists checks and the right pane shows usage for each logical CPU](docs/images/report-en.png)

During a run only active categories appear. They expand automatically. When the run finishes, all categories return collapsed, including those with skipped checks.

Use <kbd>↑</kbd> and <kbd>↓</kbd> to select a check. Press <kbd>→</kbd> to focus its details, <kbd>Space</kbd> to expand them, or <kbd>Enter</kbd> to run the check again.

## Getting started

| Task | Where to go |
|---|---|
| Run Doctor | [Installation](#install-from-a-release) · [First run](#first-run) · [Build from source](#build-from-source) |
| Customize the report | [Controls](#terminal-interface) · [Profiles](#diagnostic-profiles) · [Themes and languages](#themes-and-languages) |
| Track changes | [Monitoring](#monitoring) · [History and snapshots](#history-and-snapshots) · [Background mode](#background-mode) |
| Maintain your system | [Install missing tools](#install-missing-tools) · [Updates and cleanup](#updates-and-cleanup) |
| Automate diagnostics | [Commands and JSON](#commands) · [MCP server](mcp.md) |
| Add a check | [WASM modules](#add-a-check) · [Go SDK](sdk/readme.md) · [Ready-to-use modules](https://github.com/Hecatoncheir/doctor-checks) |

[Doctor v1.4.0](https://github.com/Hecatoncheir/doctor/releases/tag/v1.4.0) includes [105 built-in checks](#built-in-checks). Arch Linux has the broadest coverage. On Windows and macOS, Doctor can check the system volume, memory, services, and logs. [Platform support](#other-operating-systems) depends on the data sources available on your system.

Run `doctor check hardware.dualsense` to see CRC errors by connection type (USB, Bluetooth or unknown), time range and recurrence across previous boots. Other Bluetooth errors appear separately because they may involve a different device.

In a combined report, `system.kernel` shows INFO when all actionable events are already covered by `graphics.drm` or `hardware.dualsense`. The original events remain in the details. On AMD processors, the standard Intel TDX unsupported message is informational. The `system.restart` check now lists process and deleted library names alongside PIDs.

Doctor is written in Go. Each check runs as a separate WebAssembly module. Copy a `.wasm` file into `checks/` and Doctor will discover it the next time it starts.

[Architecture and WASI protocol](architecture.md) · [Roadmap](todo.md) · [Test results](docs/m10-verification.md) (in Russian)

<details>
<summary>What's new in v1.4.0 and which hardware still needs testing</summary>

Monitor temperatures for up to two minutes through MCP and see each reading in Doctor Desktop. On Linux, Doctor shows which services recovered, checks whether waiting for the network affected startup, and suggests next steps when disk space is low. [M13 test results](docs/m13-verification.md) (in Russian). [Full changelog](changelog.md).

**Hardware coverage.** This release still needs validation on physical [SATA SSDs and HDDs](https://github.com/Hecatoncheir/doctor/issues/30), [AMD and Intel GPUs](https://github.com/Hecatoncheir/doctor/issues/34), and [a machine with accessible EDAC counters and SMBIOS tables](https://github.com/Hecatoncheir/doctor/issues/62). See the [test report](docs/m5-verification.md) for results and limitations.

</details>

## Install from a release

Choose your interface on the [releases page](https://github.com/Hecatoncheir/doctor/releases).

**Doctor Desktop** bundles its own engine and leaves your CLI installation unchanged.

| OS | File | Installation |
|---|---|---|
| Linux x86-64 | `Doctor-Desktop-v1.4.0-linux-amd64.run` | Run `sh ./Doctor-Desktop-v1.4.0-linux-amd64.run` without sudo |
| Windows x64 | `Doctor-Desktop-v1.4.0-windows-amd64-setup.exe` | Run the installer and open Doctor Desktop from the Start menu |
| macOS | `Doctor-Desktop-v1.4.0-macos-universal.dmg` | Drag Doctor Desktop to Applications |

**For the terminal**, choose a `Doctor-v…` installer. It includes the standard build with built-in checks. Choose `amd64` for Intel or AMD processors and `arm64` for 64-bit ARM.

| OS | File | Installation |
|---|---|---|
| Linux | `Doctor-<version>-linux-<arch>.run` | Run `sh ./filename.run` without sudo |
| Windows | `Doctor-<version>-windows-<arch>-setup.exe` | Run the installer and open Doctor from the Start menu |
| macOS | `Doctor-<version>-macos-universal.dmg` | Open the image and run `Install Doctor.command`. The same image works on Intel and Apple silicon |

On Linux and macOS, the installer places Doctor in `~/.local/bin/doctor`. If your shell cannot find `doctor`, add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration. On Windows, the executable is at `%LOCALAPPDATA%\Programs\Doctor\doctor.exe`. The installers leave `PATH` unchanged.

Each release includes a `SHA256SUMS` checksum file and standalone `doctor-*` and `doctor-minimal-*` binaries for manual installation and self-updates. The Windows and macOS installers are unsigned. The macOS image has yet to undergo Apple notarization. Your operating system may display a warning when you open them.

### Portable archives and Arch Linux

Releases after v0.2.0 provide a portable archive for each platform and architecture, with both builds and documentation. Use ZIP on Windows and tar.gz on Linux and macOS. macOS archive names use `darwin`.

On Arch Linux, download the release's `PKGBUILD` into a separate directory, review it, and run `makepkg -si` there as a regular user. The recipe downloads the x86_64 or aarch64 archive and verifies its SHA-256 checksum and both binary versions before packaging. The `doctor-bin` package installs `doctor` and `doctor-minimal` in `/usr/bin`. To update, use the new release's recipe. If you previously used the .run installer, check which executable takes precedence with `type -a doctor`.

## First run

To switch the terminal interface to English, run `doctor settings`, select **Язык** (Language), and choose **English**. This setting is independent of the README and website language.

Run `doctor` in a terminal. If prompted to select checks, choose **Recommended** to get started. You can also choose **All applicable checks** or **Select manually**. To change your selection later, open **Settings → Check selection**. Settings also lets you change startup behavior, theme, and language.

Use the arrow keys to navigate, Space to toggle an item, Enter to confirm, and Esc to go back. Use PgUp and PgDn to scroll through long reports.

For a one-time report or live monitoring, try these commands.

```bash
doctor check                 # Print a report without opening the menu
doctor diagnose slow-boot    # Investigate slow startup
doctor monitor               # Watch readings change over time
```

Doctor saves your choices in your user configuration directory, typically `~/.config/doctor/config.json` on Linux. You can run diagnostics as a regular user without sudo.

## Build from source

You need Go 1.26 or later and Make. The first build downloads Go dependencies. The resulting executable includes the WASM runtime and built-in checks.

```bash
git clone https://github.com/Hecatoncheir/doctor.git
cd doctor
make -j4 build
./doctor
```

## Commands

| Command | Result |
|---|---|
| `./doctor` | Open the terminal interface, diagnostics, and settings |
| `./doctor check` | Run the selected checks once without opening the menu |
| `./doctor check --json` | Print a structured report for scripts |
| `./doctor all` | Run all applicable checks, including those disabled in settings |
| `./doctor storage` | Run all applicable storage checks |
| `./doctor check storage.space` | Run a single check by ID |
| `./doctor list --json` | List manifests, sources, enabled state, and applicability |
| `./doctor settings` | Configure checks, profiles, network access, theme, and language |
| `./doctor profiles --json` | List profile IDs and applicable checks |
| `./doctor check @performance` | Run the performance profile once |
| `./doctor check cpu` | Run a category regardless of the current selection |
| `./doctor monitor` | Monitor active checks in groups |
| `./doctor recommendations` | Review active module dependencies and select tools to install |
| `./doctor install nvme` | Find a package for a missing tool and ask for confirmation |
| `./doctor install <URL>` | Download prebuilt modules from Git |
| `./doctor version` | Show the version and build variant |
| `./doctor updates managers` | Show package manager versions and available updates |
| `./doctor updates system` | Check official packages for updates and include the AUR if yay is available |
| `./doctor self-update --check` | Check for stable Doctor releases |
| `./doctor updates modules` | Check for updates to modules installed from Git |
| `./doctor clean` | Estimate how much space you could reclaim from pacman and yay caches |
| `./doctor mcp` | [Start the MCP server and review action confirmation rules](mcp.md) |
| `./doctor diagnose freezes` | Investigate possible causes of freezes |
| `./doctor explain system.memory/warn` | Explain a result code |
| `./doctor history` | Show history, database size, and retention periods |
| `./doctor snapshot system.memory` | Save a manual snapshot |
| `./doctor diff 1 2` | Compare two saved results |
| `./doctor export 2 html` | Print a redacted report |
| `./doctor journal` | View the action log |
| `./doctor background status` | Check the current user's systemd timer |
| `./doctor --help` | Show brief help |

Without saved settings, the CLI uses the recommended selection. An explicit category or ID takes precedence. For one-time diagnostics, exit code 0 means no FAIL, CRITICAL, or execution errors. The report still includes warnings, skipped checks, and unknown results. Code 1 indicates FAIL or CRITICAL. Code 2 indicates an execution error, an invalid module, or no matching checks. Use `check --json` to handle UNKNOWN and SKIP separately.

## Diagnose a symptom

Choose **Diagnose a symptom** in the terminal menu or run `doctor diagnose` to list the same nine scenarios. Specify `slow`, `freezes`, `black-screen`, `no-sound`, `no-internet`, `overheating`, `disk-full`, `slow-boot`, or `game-crashes` to start one.

```bash
doctor diagnose freezes
doctor diagnose no-internet --json
doctor explain system.watchdog/warn
doctor explain storage.space --json
```

A scenario selects relevant checks for one run and leaves your saved profiles unchanged. Network requests follow your permission settings. In JSON, `hypotheses` lists possible explanations and ways to test them. The `evidence` field references result codes in the same report's `results`. See `message`, `details`, and `metrics` for observations, timestamps, and readings. The `unavailable` section lists skipped checks, execution errors, and missing data.

A result code combines the module ID and lowercase status with a `/`. It stays the same across languages. Pass a code or ID to `doctor explain` to see the sources, status meaning, suggested next step, and command for a fresh reading. Viewing help runs no checks. Module authors can translate `explain` in the module dictionary.

## Diagnostic profiles

Open **Profiles** in `doctor settings`. Select one or more profiles with Space and press Enter to review the combined list. On the second screen, disable individual checks or add modules. Doctor remembers the profiles and your exceptions. New checks in those profiles become active automatically.

`doctor profiles` shows the number of available checks. Zero means no installed module in that profile applies to this platform. Run `doctor check @storage` or `doctor check @performance --json` once without changing your settings. External network checks have a separate switch, off by default. It controls diagnostics only. You can still explicitly request software installation.

To run a heavy check, select it and press Enter or pass its exact ID through the CLI or MCP. Even `doctor all` reports SKIP for heavy checks. A regular run also returns SKIP for modules that require elevated privileges. See the [SDK guide](sdk/readme.md) for the manifest fields.

If a regular Linux check cannot read memory module information, choose **Updates and cleanup → Read SMBIOS once** or run `doctor inspect memory.modules`. Doctor previews the commands for each slot. Both `--dry-run` and `--json` show only the plan. After confirmation, Doctor uses `sudo -n` to read the first 96 bytes of each SMBIOS Type 17 record. If sudo requires a password, authenticate first with `sudo -v` in the same terminal. Doctor never accepts your password. Approval covers a single run. The report contains the slot number, capacity, memory type, and speed.

## Built-in checks

Search the [online catalog](https://hecatoncheir.github.io/doctor/#checks) by name or ID, filter by category, and copy the command to run a check.

<details>
<summary>Show checks, data sources, and measurement details</summary>

| ID | What Doctor checks | How it works |
|---|---|---|
| `cpu.usage` | Overall and per-CPU usage | Samples counters twice, 200 ms apart |
| `cpu.load` | Load averages over 1, 5, and 15 minutes | Also shows the logical CPU count |
| `cpu.frequency` | CPUFreq frequencies and ranges | Reports values by frequency policy |
| `cpu.governor` | Frequency governors | Groups readings by policy |
| `cpu.microcode` | Active microcode version | Reads the installed version without consulting update catalogs |
| `cpu.throttling` | Thermal throttling counters | Returns UNKNOWN when counters are unavailable |
| `system.pressure` | CPU, memory, and I/O pressure stall information (PSI) | Uses 10, 60, and 300 second windows |
| `system.processes` | Top five processes by CPU and resident memory | Reports PIDs and short names, omitting command arguments. CPU percentages refer to the whole system |
| `gpu.devices`, `gpu.driver` | PCI graphics devices and drivers | On Arch, compares the loaded NVIDIA kernel module version with NVML |
| `gpu.usage`, `gpu.memory` | GPU and video memory usage | For NVIDIA, lists up to 10 processes per card by VRAM usage, omitting command lines |
| `gpu.temperature`, `gpu.power`, `gpu.throttling` | Temperature, power, and reasons for lower clock speeds | Uses the driver's temperature threshold. Idle states and software power limits alone do not trigger WARN |
| `gpu.nvidia.errors`, `graphics.drm` | NVIDIA Xid errors, page flip timeouts, and other DRM events | Reads the latest 5,000 available kernel messages from this boot |
| `graphics.session`, `graphics.displays` | Session type, displays, resolutions, and refresh rates | On Wayland, queries physical modes via Mutter using busctl or via wlr-randr. Fallbacks include XRandR, XWayland logical modes, and DRM connectors |
| `graphics.vulkan`, `graphics.opengl` | System Vulkan ICDs, Vulkan devices, and GLX renderer | Device enumeration requires vulkaninfo from vulkan-tools. GLX requires glxinfo from mesa-utils |
| `storage.mounts`, `storage.inodes` | Mounted local filesystems and free inodes | WARN below 10%, CRITICAL below 5%. For each writable filesystem short on space, shows the GiB to free to reach 10%, rounded up to two decimals |
| `storage.io` | Read and write throughput and average latency | Samples each drive for 250 ms. Omits latency if no operations completed |
| `storage.space` | Capacity and available space on the system volume | WARN below 10%, CRITICAL below 5% |
| `storage.deleted` | Deleted files still open on local drives | Reports allocated space, PIDs, and the number of inaccessible processes. Hides file names |
| `storage.large` | Large directories under the home directory | Requires the exact ID. Lists up to ten directories at each of the first four levels |
| `system.memory` | Available RAM, cache, buffers, and reclaimable kernel memory | WARN below 5%. The `memory.usage` filter selects the same check |
| `memory.swap` | Swap usage and activity | At 95% or higher, considers ZRAM, available RAM, and activity over 250 ms |
| `memory.zram` | Algorithm, original and compressed sizes, allocated RAM | Includes overhead in the compression ratio |
| `memory.oom` | Out-of-memory kills | Separates the counter since boot from events in the sampled log |
| `memory.ecc`, `memory.modules` | EDAC counters, RAM type, capacity, and speed | Returns UNKNOWN if data is unavailable. Runs without privilege escalation |
| `memory.growth` | Sustained growth in a process's resident set size (RSS) | Monitoring only. Uses five readings at least 30 seconds apart |
| `system.services` | Failed systemd system services | Reports the count and up to five names |
| `system.kernel`, `system.journal` | Kernel and other journal errors at priorities 0–3 | Compares groups of kernel errors across the current boot and up to three previous boots. Reads up to 5,000 entries per boot and reports available samples and UTC times |
| `system.coredumps`, `system.watchdog` | systemd-coredump records, hangs, and kernel lockups | Reads up to the latest 5,000 entries from this boot. Message text stays on the host |
| `system.services.user`, `system.timers` | User services and system timers | Reports the number of loaded units and lists failures |
| `system.time` | Clock synchronization | Reads NTPSynchronized via timedatectl |
| `system.restart`, `system.zombies` | Processes still mapping deleted executable libraries and zombie processes | Reports up to 25 PIDs. Returns UNKNOWN if access is incomplete and no issue was found |
| `system.limits` | System-wide open file and thread limits | Warns at 90% usage or higher |
| `system.boot`, `system.boot.slow` | Uptime since kernel start and the ten slowest services to start | Warns when a service takes at least 30 seconds. Services can start in parallel, so durations are reported separately |
| `packages.arch` | Local package database via pacman -Dk | Shows the yay version if installed |
| `arch.kernel`, `arch.reboot` | Running kernel and installed module trees | Warns if the running kernel loses its `modules.dep` after an update |
| `arch.initramfs`, `arch.dkms` | Standard images under /boot and DKMS modules | Checks image presence, size, and modification time. Returns UNKNOWN for custom boot layouts without `vmlinuz-*` |
| `arch.pacnew`, `arch.ignored` | Upgrade leftovers under /etc and pacman exclusions | For .pacnew files up to 256 KiB, compares active lines and # comments. Reports names and types of differences, omits contents, and skips symlinks |
| `arch.foreign`, `arch.aur`, `arch.updates` | Foreign packages, AUR updates, and repository updates | Lists foreign packages locally. Update checks require network permission and either yay for the AUR or checkupdates with fakeroot for repositories |
| `arch.cache`, `arch.orphans` | Old package archives and unused dependencies | Uses the `doctor clean` preview rules. Diagnostics delete nothing |
| `arch.integrity`, `arch.rebuild` | Packages with missing files and rebuild candidates | Requires an exact ID. Uses `pacman -Qkq` and `checkrebuild`. File contents are outside the scope of this check |
| `arch.mirrors` | Arch status for the first 20 core mirrors | With network permission, fetches the [Arch mirror status](https://archlinux.org/mirrors/status/json/) and matches URLs locally. Warns on delays over an hour, success rates below 95%, or inactive mirrors |
| `arch.keyring` | archlinux-keyring version | Suggests checking for updates after 120 days |
| `network.interfaces`, `network.gateway`, `network.mtu`, `network.ipv6` | Active interfaces, addresses, default routes, MTU, and IPv6 | Uses local data. Shows offline mode if no interface is active |
| `network.traffic`, `network.wifi` | Per-interface receive and transmit rates, signal quality and strength | Samples throughput over half a second, every 5 seconds in monitoring mode. Reads signal data from /proc/net/wireless |
| `network.vpn`, `network.proxy` | Possible tunnel interfaces, route counts, and proxy variable names | A tunnel alone cannot establish that a VPN works. Variable values and credentials stay private |
| `network.dns`, `network.internet`, `network.latency` | DNS lookup of archlinux.org, HTTPS HEAD, and three ICMP probes to that host | Requires explicit network permission. A single host failure or missing ICMP replies cannot establish a general outage |
| `storage.nvme` | Health, temperature, wear, spare capacity, media errors, and critical flags | Uses nvme-cli or the UDisks2 cache via busctl. Some data is available through sysfs |
| `storage.smart` | SMART status, temperature, and selected SATA SSD/HDD attributes | Direct ATA connections. Requires smartctl from smartmontools. Skips drives in standby |
| `storage.trim` | Discard support, mount options, and fstrim.timer | Reads the schedule and any available service result |
| `storage.errors` | I/O errors, filesystem errors, and NVMe/ATA resets | Samples the latest 5,000 kernel messages from this boot |
| `storage.fstab` | Local devices in /etc/fstab and active mounts | Handles optional nofail and x-systemd.automount entries separately |
| `storage.btrfs`, `storage.snapshots` | Device error counters, scrub status, and snapshots | Mounted Btrfs volumes only. Requires btrfs-progs |
| `hardware.sensors` | Peak reading, sensors, and thresholds for each channel | Optional check in the full selection. Requires lm_sensors |
| `hardware.fans`, `hardware.cooling` | Fan speeds and cooling states | Checks fault flags, alarms, and minimum speeds. A stopped fan can be normal in their absence |
| `hardware.board`, `hardware.pcie` | Motherboard, BIOS version, UEFI, and current PCIe link speeds | Shows link widths, BAR and bridge window allocation errors, and driver status after failures |
| `hardware.bluetooth`, `power.peripherals` | Adapter state, connected devices, and battery charge | Shows BlueZ and system peripheral battery data separately, omitting MAC addresses |
| `hardware.usb`, `hardware.usb.events` | USB ports and negotiated speeds | Groups events by port and device name from the journal, or by port alone when unnamed. Warns after three disconnects in one group |
| `audio.pipewire`, `audio.errors` | PipeWire, WirePlumber, devices, and playback streams | Checks node errors, audio dropouts, and journal service errors. Omits application names |
| `hardware.firmware`, `power.profile` | Local firmware versions from the active fwupd service and power profile | Runs without online update requests |
| `security.secureboot`, `security.tpm`, `security.lsm` | Secure Boot, TPM devices, SELinux, and AppArmor | Reads EFI and sysfs without changing settings |
| `security.firewall`, `security.autoupdates` | Known firewall and automatic update services | Reports service state. Filtering rules and custom schedules may be configured separately |
| `security.encryption` | dm-crypt layer in the lsblk device tree | Covers system mount points. Other encryption methods may be invisible here |
| `security.audit` | [arch-audit](https://man.archlinux.org/man/arch-audit.1.en) for installed Arch packages | Requires network permission. Shows the total and up to 60 names |
| `security.certificates`, `security.backups` | Certificate validity and backup age | See setup instructions below |
| `power.battery` | System battery capacity, charge, cycles, and wear | Compares full and design capacities in the same units. Warns at 30% wear or higher |

</details>

Run `doctor check @gaming` to check graphics or `doctor check @storage` for drives. Available metrics depend on the driver. Doctor uses `nvidia-smi` for NVIDIA and reads sysfs metrics for AMD and Intel. Missing readings appear as unavailable.

Run `doctor check memory` to check memory. Doctor measures swap occupancy and activity separately. Processes may keep data in swap even with free RAM. For `memory.growth`, Doctor warns if a process's RSS rises at each of five readings over at least two minutes and the total increase reaches both 128 MiB and 25%. Investigate that process before concluding it has a memory leak.

Swap usage of 95% or higher usually triggers `WARN`. Doctor reports `INFO` instead if all swap is on ZRAM, at least 10% of RAM is available, and combined read and write throughput is below 1 MiB/s. With incomplete data, the warning remains. These thresholds apply to a single measurement.

On Linux, `doctor mcp` can fill in missing desktop environment variables through the user's systemd service. See [access requirements](mcp.md). If the session type and display variables remain unknown, `graphics.session` uses `loginctl` to look for a single active local graphical session belonging to the current user. Doctor can identify the session type even without GLX access. `graphics.opengl` requires `DISPLAY`. The Vulkan check retains the ICD list and reports a missing `vulkaninfo`.

To investigate disk usage, run `doctor check storage.deleted` or explicitly request `doctor check storage.large`. The latter scans subdirectories of your home directory for up to one minute. It skips symbolic links and nested mounts and counts hard links once. The report lists paths relative to your home directory down to four levels. Each size includes all descendants, so avoid adding sizes across levels. Files directly in the home directory are excluded from directory totals. Both checks are read-only.

### Certificates and backups

Run `doctor check @security`. On Linux, Doctor uses `~/.config/doctor` by default and respects `XDG_CONFIG_HOME`.

To check expiry dates, put up to 200 public X.509 certificates in the `certificates/` subdirectory. Use one PEM or DER certificate per .crt or .cer file, up to 1 MiB each. Keep private keys out of this directory. File names, contents, and subject names stay on the host. The report numbers files in alphabetical order. Doctor warns if a certificate is not yet valid, has expired, or has at most 30 full days left. The check covers dates only and skips trust chain validation.

The backup check looks for system timers for borgmatic, restic-backup, and btrbk. If systemd recorded when the corresponding service last completed successfully, Doctor shows the elapsed time. With a custom schedule, your backup tool can write `backup.json` to Doctor's configuration directory after a successful run.

```json
{"enabled":true,"last_success":"2026-12-30T12:00:00Z","max_age_hours":168}
```

Set `last_success` to the actual time of the last successful backup in RFC 3339 format. Omit it if unknown. The default `max_age_hours` is 168 hours. When this file exists, Doctor uses it instead of searching for timers. The check measures backup age without attempting a restore.

## Terminal interface

Doctor opens immediately and loads the check list in the background. Up to four checks run at once. Results appear as they arrive. You can select a row, read details, open the menu, or exit while checks are running.

Your profile determines **which checks appear**. **Settings → On opening the report** determines **which checks run automatically**.

| Mode | What runs |
|---|---|
| Quick checks | Lightweight checks and modules with no declared cost. This is the default |
| All except heavy checks | Quick and periodic checks |
| On demand only | Select a row and press Enter. There are no automatic measurements |
| Custom selection | Mark checks with Space and save with Enter |

Other available checks stay in the list as **On demand**. Heavy checks always require an explicit request. When Doctor shows SKIP, the details explain why. Startup settings apply only to the interactive report. `doctor check`, `doctor monitor`, and MCP `doctor_check` requests keep their usual selections.

At **100 columns or wider**, Doctor lists checks on the left and displays details for the selected check on the right. Press → or `l` to focus **Details**. Move within the pane with ↑ and ↓ or `k` and `j`. The selected check stays highlighted on the left. Space expands the right pane to full width. If paccache is installed and a quick estimate is available, the bottom of the list shows how much space you could reclaim.

In narrower windows, Doctor switches to a single report. Rows with details have a `▸` or `▾` marker. You can expand several rows at once. Long results wrap within their column. Resizing preserves your selection and expanded rows.

![Single report in the Gruvbox theme with the current GPU temperature and threshold expanded](docs/images/compact-en.png)

| Key | Action |
|---|---|
| ↑ / `k`, ↓ / `j` | Select a check or menu action |
| Space on a category | Expand or collapse the category |
| Enter on a category | Run enabled checks in the category. Start heavy checks individually |
| Enter on a check | Run or repeat just that check |
| Space on a check | Expand or collapse details |
| → / `l` | Focus the first line of Details, even after scrolling |
| ← / `h` | Return to the check list or collapse details |
| PgUp / PgDn | Scroll the report or move one page within Details |
| Home / End | Jump to the start or end of Details |
| Mouse wheel | Scroll the area under the pointer |
| Tab or `m` | Switch between checks and menu actions |
| Enter on an action | Perform the selected action |
| Esc | Go back or exit from the main screen |

### Monitoring

![Doctor monitor showing CPU usage, GPU temperature, video memory, RAM, and disk usage in separate panels](docs/images/monitor-en.png)

Choose **Actions → Monitor** or run `doctor monitor`. Memory and disk share the **Resources** panel. The package database and services share **System**. Bars show the percentage in use. External checks have their own panels. In narrow windows, panels stack vertically.

Doctor checks the schedule every second. CPU usage and memory refresh every 2 seconds, clock speeds, temperatures, and GPU metrics every 3 seconds, and PSI, processes, and disk activity every 5 seconds. Filesystems and inodes refresh every 30 seconds. Doctor checks kernel logs, NVMe, and displays every 5 minutes, the TRIM timer, fstab, and Arch database every 15 minutes, and SATA SMART and Btrfs every 30 minutes. Modules without a schedule run once on entry and again on request. Doctor skips scheduled refreshes while a measurement is in progress.

Press `p` to pause automatic refreshes or `r` to take a reading even while paused. Enter runs only the selected check. Space toggles details. Esc exits monitoring and stops refreshes. Doctor keeps the latest result for each check in memory between readings. For `memory.growth` it also retains the last five process samples until you exit monitoring. To save readings to disk, enable [history recording](#history-and-snapshots).

### Themes and languages

Run `doctor settings`. The first time you open Settings, Doctor creates `themes` and `languages` directories next to `config.json`. The usual locations are `~/.config/doctor/` on Linux, `~/Library/Application Support/doctor/` on macOS, and `%AppData%\doctor\` on Windows. The selection menu shows the exact path.

The built-in themes are [Doctor](internal/presentation/themes/doctor.json) and [Gruvbox](internal/presentation/themes/gruvbox.json). To create a theme, copy a JSON file into `themes/`, give it a unique `id`, and edit the colors. You only need to specify differences from Doctor, as in this example for `themes/ocean.json`.

```json
{
  "id": "ocean",
  "name": "Ocean",
  "colors": {"background": "#0c1726", "accent": "#66e0ff", "selection": "#173649"}
}
```

To add a language, start with the [Russian](internal/presentation/languages/ru.json) or [English](internal/presentation/languages/en.json) dictionary. Save your file in `languages/`. This partial translation for `languages/de.json` includes a check name and a message template.

```json
{
  "id": "de",
  "name": "Deutsch",
  "messages": {"settings": "Einstellungen", "theme": "Farbschema", "language": "Sprache"},
  "modules": {
    "hardware.sensors": {"name": "Temperatursensoren", "peak": "Maximum {0} · insgesamt {1}"}
  }
}
```

Return to Settings and select the new file. Changes work without rebuilding. Doctor reads regular UTF-8 `.json` files up to 256 KiB. Use `#RRGGBB` for colors. Doctor skips duplicate IDs and invalid files and shows a warning in Settings. If the selected file disappears, Doctor restores the default Doctor theme or Russian language. Missing UI strings fall back to Russian. Modules can [bundle their own translations](sdk/readme.md) in a single WASM file. Technical errors and output from external programs may remain in their original language.

### Hardware details

`doctor check hardware.sensors` shows the hottest sensor and every reading. Doctor compares each sensor with its own limits from `sensors -j`. Reaching `max` triggers `WARN` and reaching `crit` triggers `CRITICAL`. Valid thresholds are above 0 and at most 200 °C. For NVMe sensors without valid `max` and `crit` values, Doctor flags readings at or above 80 °C as `WARN` using its own guideline. This alone cannot confirm overheating. Composite thresholds apply only to Composite, never to Sensor 1 or Sensor 2. The most severe finding determines the overall status.

Monitoring waits for 30 seconds of continuous readings at or above the NVMe advisory threshold before reporting `WARN`. Hardware alarms and sensor limits take effect immediately. Details include CPU or drive utilization when available. A device change, missing channel or gap over seven seconds resets the timer. Unidentified drives use the single-reading assessment. The last 16 samples stay in session memory. Recording history is opt-in.

For a one-time report, run `doctor check @storage`. In Codex, call `doctor_check` with `target` set to `@storage` for the same selection. Diagnostics never start TRIM, scrub, drive tests, or filesystem repairs.

`doctor check storage.nvme` requests SMART data through nvme-cli without sudo. If direct access fails, Doctor tries busctl to read cached data from an already running UDisks2 service. Details show the cache age. Doctor excludes data older than 30 minutes from the assessment and leaves the service and cache untouched. It also reads controller state and temperature from sysfs and temperature thresholds from hwmon. Nonzero critical warning flags trigger `CRITICAL`. Media errors, wear of at least 100%, or spare capacity below threshold trigger `WARN`. Incomplete data or access denial produces `UNKNOWN` unless another reading reveals an issue. Details include reasons and next steps for each controller, such as the device path when access is denied. If nvme-cli is missing and no fallback is available, Doctor offers to install nvme-cli. Scroll through the full output with PgUp and PgDn.

For `storage.smart`, Doctor uses [smartctl](https://man.archlinux.org/man/smartctl.8.en) in read-only mode. It skips USB bridges. A sleeping drive or unknown power state provides insufficient evidence to confirm drive health.

For `storage.trim`, an active timer indicates a schedule. Its last trigger time cannot confirm successful processing of a particular filesystem. When all supported volumes use discard at mount time, a missing timer causes no warning.

`storage.snapshots` reports sizes only when [qgroup](https://btrfs.readthedocs.io/en/latest/btrfs-qgroup.html) data is available for every snapshot. Doctor sums the exclusive bytes of individual snapshots. This excludes shared blocks, so deleting several snapshots may reclaim a different amount of space.

## Install missing tools

Each WASM module can declare the tools it needs, their purpose, and package names. When a command is missing, Doctor marks the result SKIP and lists the recommended tools separately. Running diagnostics never installs packages.

Press **→** or **`l`** to focus the first line of **Details**. In a narrow window, the pane takes the full width. Scroll down to **Recommendations**. This section appears at the end of the details only when the selected check needs additional tools. End moves to the last line.

For the combined list, choose **Tab → Recommendations and installation**. Each tool appears once even when several checks need it.

- Select a tool using ↑ and ↓ or `k` and `j`. Press Enter to review its installation plan.
- To select multiple tools, mark them with Space. Enter then opens plans only for those tools. Doctor requests confirmation for each package separately.
- Press ←, `h`, or Esc to return to the checks without installing anything.

Doctor looks up the exact package name with `pacman -Si`. If this finds nothing and yay is available, Doctor searches the AUR. It shows the package and source before installing. Official packages use `sudo pacman -S --needed`. AUR packages use `yay -S --aur --needed` as a regular user. Review AUR build scripts. After installation, Doctor checks that the command is on PATH. If you started from **Details**, Doctor reruns only the selected check and returns focus to its row. This works in manual mode and while monitoring is paused. The row lists any remaining dependencies.

Installation from the combined menu refreshes the checks that need the selected tools and focuses the first affected check. Other results stay in place. Cancelling before installation leaves all results untouched.

## Updates and cleanup

Open **Updates and cleanup** in the terminal menu. In the CLI, `updates` checks versions, while `update` previews a plan and asks for confirmation. With `update`, `self-update`, and `clean`, either `--dry-run` or `--json` prevents changes.

| Command | Behavior and actions requiring confirmation |
|---|---|
| `doctor update system` | Perform a full Arch upgrade with yay -Syu or sudo pacman -Syu |
| `doctor update managers` | If pacman, yay, or flatpak has an update, offer a full Arch upgrade and list the other affected packages |
| `doctor update flatpak` | Update user applications and runtimes. Use flatpak-system for a system-wide installation |
| `doctor clean` or `doctor clean summary` | Estimate pacman and yay archives and project free space per filesystem including eligible Go and pip files older than 30 days. JSON `forecast` shows available space before and after cleanup and the remaining gap to 10%. No deletion |
| `doctor clean cache` | Clean the configured pacman cache directories, keeping the newest version of each package |
| `doctor clean yay` | Apply the same rule to archives in the default yay build directory |
| `doctor clean orphans` | List unused dependencies. To remove packages, specify their names after orphans |
| `doctor clean flatpak` | Remove unused user runtimes, keeping application data. Use flatpak-system for system runtimes |
| `doctor update modules` | Update managed WASM modules. Optionally specify one ID such as dev.build-reserve |
| `doctor self-update` | Replace the executable with a stable release after verifying SHA-256 |

Update checks and archive cleanup require checkupdates and paccache from pacman-contrib. checkupdates also requires fakeroot. If needed, run `doctor install checkupdates` and `doctor install fakeroot`. Previewing unused Flatpak runtimes requires python-gobject and the Flatpak library. Doctor flags known development tools among `pacman -Qdtq` candidates based on commands on PATH and files such as `go.mod` and `CMakeLists.txt` in the current directory. Review every candidate, including unmarked packages. Cleaning archives reduces the number of versions available for local rollback.

Doctor checks [GitHub Releases](https://github.com/Hecatoncheir/doctor/releases) for updates. If no stable release exists, Doctor reports this and leaves the executable in place. The installation directory must be writable. Use self-update for standalone binaries. For package-managed installations, use the same package manager to upgrade. Restart Doctor after replacement.

### Review and merge .pacnew files on Arch Linux

Use a path relative to `/etc` without the `.pacnew` suffix. The maintenance menu also offers merge and restore.

```sh
doctor pacnew diff locale.gen
doctor pacnew merge locale.gen --dry-run
doctor pacnew merge locale.gen
doctor pacnew merge locale.gen 1 2 --dry-run
```

Only the local terminal displays the diff. Previews and JSON show hunk numbers, positions and line counts. Omit numbers to accept or skip each hunk. Press `q` to cancel. Doctor keeps enabled locales in the proposed `locale.gen` and rejects a selection that would disable them.

Writing requires local confirmation via sudo. Doctor rechecks both files and saves an adjacent backup before replacement. Keep the `doctor pacnew rollback <backup-name>` command from the plan. Rollback restores the entire file and backs up the current version. The original `.pacnew` stays in place and may still appear in diagnostics.

Both files must be readable UTF-8 text up to 256 KiB in protected directories. Doctor rejects links, extended attributes, unsafe permissions and overly large comparisons. Validate service-specific syntax separately.

## Add a check

Create a directory next to the executable and build the example from this repository. Doctor itself needs no rebuild.

```bash
mkdir -p checks/storage
GOOS=wasip1 GOARCH=wasm go build -o checks/storage/reserve.wasm ./examples/sdk
./doctor storage.reserve
```

At startup, Doctor scans subdirectories of `checks/` next to the binary and the user directory `~/.config/doctor/checks/` on Linux. New external modules are enabled by default. Setting `DOCTOR_CHECKS` replaces both external paths with one directory, including the installation location for Git modules. Built-in checks remain available.

Choose **Add modules from Git** or install from a repository with these commands.

```bash
./doctor install https://github.com/Hecatoncheir/doctor-checks.git
./doctor check dev.build-reserve
```

The catalog includes `dev.build-reserve` for Linux. It compares available memory and system volume space with the estimated resources needed to build a project.

Doctor accepts public HTTPS URLs and local `file:///absolute/path` URLs. On Arch Linux, it offers to install Git if missing. The current commit of the default branch must contain prebuilt `.wasm` files. Doctor skips source builds, lists the modules, and installs the entire set after confirmation. A duplicate ID blocks installation.

**Review the source before installing.** Doctor reads WASM metadata in an isolated process before you confirm writing files to disk. To pin a revision, append `#` and the full Git commit hash in 40 or 64 lowercase hexadecimal digits to the URL. Updates skip pinned modules.

To verify signatures, create `publishers.json` next to Doctor's configuration file. On Linux this is typically `~/.config/doctor/publishers.json`. Replace the placeholder with a real public key obtained from the publisher through an independent channel.

```json
{
  "required": true,
  "keys": {
    "https://example.org/checks.git": "<Ed25519 public key as 64 hexadecimal digits>"
  }
}
```

The URL must exactly match the installation URL without its fragment. Each `name.wasm` needs an adjacent `name.wasm.sig` containing a 64-byte binary signature of the WASM contents. With `required: true`, Doctor rejects unknown sources. With `false`, only listed URLs require signatures. Without this file, Git installation is allowed without signature verification. This setting excludes modules copied manually into `checks/`.

Doctor records the update source for modules it installs. Update checks skip manually added WASM files. If a check predates source tracking, you can link it to a repository when both its file and ID match.

```bash
./doctor track https://github.com/Hecatoncheir/doctor-checks.git dev.build-reserve
./doctor updates modules
./doctor rollback modules dev.build-reserve --dry-run
./doctor rollback modules dev.build-reserve
```

Rollback requires a backup from a previous update. Doctor verifies both versions before replacing files. After rollback, the version that was active becomes the backup.

### Official checks for the minimal build

Run `doctor-minimal install official recommended` or choose the download option from the menu. Replace `recommended` with `all` or a profile ID if desired. Omitting the selection keeps your previous choice. After confirmation, Doctor downloads the shared `official.wasm` file for its release and enables the selected checks. The executable contains the expected SHA-256 checksum. If it changes after an upgrade, run `doctor-minimal install official` again. Local builds without `OFFICIAL_SHA256` disable this download.

## Development

```bash
make modules        # Build individual official checks in builtin/
make build          # Build the standard binary with go:embed
make minimal        # Build doctor-minimal for external modules only
make test           # Build checks and run tests
make test-sdk       # Test the SDK independently of the workspace
make vet            # Run static analysis on the app and SDK
make test-c         # Build and test the C WASI example with Clang and wasm-ld
```

Run `make build` after changing module code. The standard build produces the combined `builtin/official.wasm` image. Use `make modules` for standalone WASM files. The minimal build contains no built-in checks.

The examples [with the SDK](examples/sdk/main.go) and [without it](examples/hello/main.go) share a protocol. If the [fact catalog](architecture.md) already exposes the data you need, you can build an extension without modifying the host.

### Standalone Go SDK

Install the SDK separately for an external module with its own `go.mod`.

```bash
go get github.com/Hecatoncheir/doctor/sdk@v0.2.0
```

The SDK requires Go 1.21 or later and uses only the standard library. The import path remains unchanged. This repository connects the application and SDK through `go.work` so local changes take effect immediately. The WASI message format remains at version 1. See the [SDK guide](sdk/readme.md) and [versioning notes](architecture.md).

### Release Doctor

[GitHub Actions](https://github.com/Hecatoncheir/doctor/actions/workflows/release.yml) publishes a release when you push an application tag such as `v1.2.3`. A tag like `v1.2.3-rc.1` creates a prerelease, which `doctor self-update` skips. SDK tags such as `sdk/v1.2.3` never trigger an application release.

1. Optionally add a section such as `## [1.2.3] - 2026-01-01` or `## v1.2.3` to [changelog.md](changelog.md). Release notes include the text and subsections up to the next heading of the same or higher level. If the file or entry is missing, publication proceeds without notes.
2. Commit and push your changes to GitHub. Tag the intended commit and push that tag. For version 1.2.3, run `git tag v1.2.3` and `git push origin v1.2.3`.
3. Check GitHub Actions. Publication follows tests, installer checks on three operating systems, and release asset verification.

To run the workflow without creating a tag or release, run `gh workflow run release.yml --ref main`. The `preview` artifact retains the `v0.0.0-ci.1` test files, checksums, and `notes.md` for seven days.

For a local build without installers, run `make assets VERSION=vX.Y.Z` with the desired tag version. The standard and minimal binaries for your OS and architecture appear in `dist/`. The default version is `dev`.

## Roadmap

See [todo.md](todo.md) for milestones, limitations, and acceptance criteria. The sections below cover history, maintenance, background monitoring, and the example graphical client.

## History and snapshots

Automatic recording is off by default. History requires SQLite 3.40 or later on PATH. On Arch, install it with `doctor install sqlite3`. Open **History and snapshots** to view, compare, export, set retention periods, or delete records.

```sh
doctor history settings on 24 30 90 128
doctor snapshot system.memory
doctor history
doctor history 1
doctor history hourly
doctor diff 1 2
doctor export 1 markdown > report.md
doctor export 1 html > report.html
doctor clean history --dry-run
doctor clean history 1 --dry-run
doctor history settings off
```

A snapshot runs checks matching the specified filter or the current profile. Manual snapshots work independently of automatic recording. Replace the sample IDs with actual IDs from the list. Use `history list 100` or `history hourly 100` for the next page of 100 entries. All times are UTC. Exports from the terminal interface go next to the settings file and preserve existing files.

When recording is enabled, Doctor saves diagnostic results and new monitoring samples to `history.sqlite` next to the settings file. The four numbers set sample retention in hours, hourly average retention in days, report retention in days, and the database limit in MiB. The example uses the defaults. Each write updates averages and removes expired data. When the database exceeds the limit, Doctor removes the oldest automatic records first. Manual snapshots remain until you explicitly delete them. Doctor warns if they exhaust the budget. Disabling recording preserves the database.

After confirmation, `clean history` deletes all automatic records. Supply space-separated IDs to delete only the specified manual snapshots. Doctor cancels cleanup if the database changes after the preview.

Doctor stores statuses, check IDs, and numeric metrics. It omits messages, paths, sensor labels, process names, logs, and other free text. External modules use stable aliases. HTML and Markdown exports also omit timestamps and settings. Metric values may still reveal details about your hardware, so review the file before sharing.

## Search and maintenance

In a report or monitor view, press `/`, type part of a name, ID, status, detail, metric, or recommendation, and press Enter. Use `n` and `N` to move between matches or Esc to cancel input. Search keeps the full list and runs no checks. During checks, Doctor displays a result counter. When preparing a long-running plan, it displays elapsed time.

`doctor fix appearance` restores defaults for missing themes or languages. `doctor optimize startup` changes full automatic startup to quick checks. The maintenance menu shows these actions when applicable. Add `--dry-run` or `--json` to preview the targets, risk, required permissions, and available rollback. WASM modules cannot supply commands for execution.

Doctor saves the previous settings in `config.json.previous`. Compare the values before confirming `doctor rollback settings`, especially network permission and history recording. Doctor verifies the file after writing. Module updates verify metadata and checksums. Use `doctor rollback modules ID` to revert a module. After system operations, Doctor queries the package manager again. Package changes and archive deletions have no automatic rollback.

Open **Action log** or run `doctor journal --json`. Doctor stores up to 200 recent operations in the `actions` directory next to the settings file. Each record contains the time, action, target, and state. A `started` entry with no completion means the outcome is unknown. Check the current state before retrying. Successful operations use `done` and errors use `failed`. The log excludes previews, cancellations before execution, and SMBIOS reads.

[Cancellation, interruption, and rollback tests on Arch Linux](docs/m7-verification.md)

## Other operating systems

| Platform | Data sources and behavior | Manager |
|---|---|---|
| Debian, Ubuntu | Linux modules with matching data sources. Update previews use the local APT index | [APT](https://manpages.debian.org/trixie/apt/apt-get.8.en.html) |
| Fedora | Linux modules. Exit code 100 during an update check means updates are available | [DNF5](https://dnf5.readthedocs.io/en/latest/commands/check-upgrade.8.html) |
| Windows | System drive, Win32_OperatingSystem, automatic SCM services with exit errors, and up to 5,000 recent System events | [WinGet](https://learn.microsoft.com/en-us/windows/package-manager/winget/upgrade) |
| macOS | Root volume, available memory estimate via vm_stat, launchd jobs in the current session, and two minutes of Unified Logging errors | [Homebrew](https://docs.brew.sh/Manpage) |

Install the appropriate manager first. Before making changes, run `doctor updates` and `doctor updates managers`. Doctor preserves the package manager's interactive prompts. Homebrew checks and refreshes its catalog on a confirmed `brew update`. Windows software installation uses an exact ID from the winget source. If the current user cannot access a system data source, the result may be `UNKNOWN`. Doctor reads this data without requesting elevated privileges.

## Background mode

On Linux with a systemd user manager, choose **Settings → Background monitoring** or run `doctor background on`. Add `--dry-run` to preview the plan. Background monitoring is opt-in. After confirmation, Doctor creates `doctor-monitor.service` and `doctor-monitor.timer` for the current user. The first run is scheduled after about a minute, then every 15 minutes while the user's systemd manager is running.

Only permitted local checks that support monitoring and belong to your automatic startup selection run in the background. If you use manual mode, select at least one automatic check before enabling background monitoring. Privilege escalation is disabled. The first sample records the initial statuses. When a status changes, Doctor writes an event to the journal and calls `notify-send` if installed. On Arch, use `doctor install notify-send` to enable notifications.

```sh
doctor background status
journalctl --user -u doctor-monitor.service
doctor background off
```

Turning monitoring off stops the timer and service and removes both unit files and the last recorded statuses. History and the system journal remain intact. If you move the executable, enable the timer again.

## Local client

[Doctor Desktop](desktop/README.md) is an experimental Flutter client for Linux, Windows and macOS. Run `make desktop-linux` to build the window and its Go companion. It displays resource charts, check details and live MCP activity. Use `doctor mcp` from the same build to publish events.

`doctor service` provides diagnostics to a graphical application over child process pipes. Run the Python 3 and Tk example with `python3 examples/gui.py /path/to/doctor storage.space`. The client can display and refresh check results. Use the main Doctor interface or `doctor mcp` for package management and settings.

## Profiles for development, gaming, and local models

The [doctor-checks catalog](https://github.com/Hecatoncheir/doctor-checks) contains 14 separate modules. Run `doctor install https://github.com/Hecatoncheir/doctor-checks.git` to install them all, or add individual modules from the `checks` directory. Run `doctor check @development`, `doctor check @gaming`, or `doctor check @ai` to include the profile's built-in checks as well.

Directory scans require an exact ID such as `dev.caches`, `gaming.shaders`, `ai.models`, or `ai.duplicates`. The `ai.ollama` check needs network permission and contacts only fixed addresses on 127.0.0.1. Doctor leaves duplicate models and unassociated Proton versions in place.

On Linux, `doctor clean dev` and `doctor clean shaders` estimate the size of eligible files. Specify names to select caches, for example `doctor clean dev go pip --dry-run` or `doctor clean shaders steam mesa --dry-run`. Cleanup covers only standard user directories. Eligible files include Go build artifacts, cached Python wheels, and shader cache files older than 30 days matching fixed patterns. Doctor skips subdirectories, symbolic links, and files with multiple hard links. It rechecks the selection and file attributes after preview. To proceed, run a separate command without `--dry-run` and confirm.

[Portability test results](docs/m8-verification.md)

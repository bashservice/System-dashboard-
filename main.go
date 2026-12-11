package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var spinnerFrames = []string{"|", "/", "-", "\\"}

type blockID string

const (
	blockSystem   blockID = "system"
	blockCPU      blockID = "cpu"
	blockRAM      blockID = "ram"
	blockProcs    blockID = "procs"
	blockDisks    blockID = "disks"
	blockNet      blockID = "net"
	blockSecurity blockID = "security"
)

var allBlocksOrder = []blockID{
	blockSystem,
	blockCPU,
	blockRAM,
	blockProcs,
	blockDisks,
	blockNet,
	blockSecurity,
}

func blockLabel(id blockID) string {
	switch id {
	case blockSystem:
		return "System"
	case blockCPU:
		return "CPU"
	case blockRAM:
		return "RAM/SWAP"
	case blockProcs:
		return "Top Proc"
	case blockDisks:
		return "Dyski"
	case blockNet:
		return "Sieć"
	case blockSecurity:
		return "Bezpieczeństwo"
	default:
		return string(id)
	}
}

type dnsProfile struct {
	Name    string   `json:"name"`
	Servers []string `json:"servers"`
}

type ufwProfile struct {
	Name        string `json:"name"`
	Incoming    string `json:"incoming"`
	Outgoing    string `json:"outgoing"`
	Description string `json:"description"`
}

type tuiConfig struct {
	EnabledBlocks map[blockID]bool `json:"enabled_blocks"`
	DNSProfiles   []dnsProfile     `json:"dns_profiles"`
	UFWProfiles   []ufwProfile     `json:"ufw_profiles"`
}

type actionDef struct {
	id          string
	title       string
	description string
	danger      bool
	run         func(*model) (string, error)
}

type menuCategory struct {
	id      string
	label   string
	actions []actionDef
}

type formKind string

const (
	formNone formKind = ""
	formDNS  formKind = "dns"
	formUFW  formKind = "ufw"
)

type profileActionKind string

const (
	profActNone profileActionKind = ""
	profActDNS  profileActionKind = "dns"
	profActUFW  profileActionKind = "ufw"
	profActNM   profileActionKind = "nm"
)

type nmPopupInputKind string

const (
	nmInputNone       nmPopupInputKind = ""
	nmInputCloneName  nmPopupInputKind = "clone"
	nmInputExportPath nmPopupInputKind = "export"
	nmInputWGPath     nmPopupInputKind = "wg_path"
	nmInputOVPNPath   nmPopupInputKind = "ovpn_path"
	nmInputEthSpec    nmPopupInputKind = "eth_spec"
)

type tickMsg time.Time
type spinTickMsg time.Time

type actionDoneMsg struct {
	title  string
	output string
	err    error
}

type memMetrics struct {
	ramPct    float64
	ramUsed   float64
	ramTotal  float64
	swapPct   float64
	swapUsed  float64
	swapTotal float64
}

type model struct {
	width           int
	height          int
	menus           []menuCategory
	menuOpen        bool
	menuCatIdx      int
	menuItemIdx     int
	settingsMode    bool
	setIdx          int
	confirmDanger   bool
	pendingAction   *actionDef
	formKind        formKind
	formFieldIdx    int
	formName        string
	formValue       string
	formError       string
	profListKind    profileActionKind
	profListIdx     int
	profMenuOpen    bool
	profMenuIdx     int
	nmProfilesCache []nmProfile
	editProfKind    profileActionKind
	editProfIdx     int
	cfg             tuiConfig
	cfgPath         string
	liveWidgetText  string
	lastActionTitle string
	lastActionOut   string
	leftScroll      int
	rightScroll     int
	zoomMode        int // 0=podział, 1=tylko lewe okno, 2=tylko prawe okno
	zoomCycleCount  int
	nmInputKind     nmPopupInputKind
	nmInputBuf      string
	nmTargetUUID    string
	nmTargetName    string
	promptMsg       string
	cursorBlink     bool
	hiddenToShell   bool
	actionRunning   bool
	spinnerIdx      int
}

func configFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "action-mc-tui.json"
	}
	return filepath.Join(home, ".config", "action-mc", "tui.json")
}

func defaultDNSProfiles() []dnsProfile {
	return []dnsProfile{
		{Name: "Proton VPN", Servers: []string{"1.1.1.1"}},
		{Name: "Quad9", Servers: []string{"9.9.9.9", "149.112.112.112"}},
		{Name: "Cloudflare", Servers: []string{"1.1.1.1", "1.0.0.1"}},
		{Name: "AdGuard DNS", Servers: []string{"94.140.14.14", "94.140.15.15"}},
		{Name: "Mullvad DNS", Servers: []string{"194.242.2.2"}},
		{Name: "Control D", Servers: []string{"76.76.2.0", "76.76.10.0"}},
		{Name: "Google DNS", Servers: []string{"8.8.8.8", "8.8.4.4"}},
		{Name: "OpenDNS", Servers: []string{"208.67.222.222", "208.67.220.220"}},
	}
}

func defaultUFWProfiles() []ufwProfile {
	return []ufwProfile{
		{Name: "Dom", Incoming: "deny", Outgoing: "allow", Description: "Blokuj przychodzące, zezwalaj na wychodzące"},
		{Name: "Publiczny", Incoming: "deny", Outgoing: "deny", Description: "Blokuj ruch przychodzący i wychodzący"},
		{Name: "Serwer SSH", Incoming: "limit", Outgoing: "allow", Description: "Limit SSH + ruch wychodzący"},
	}
}

func loadConfig(path string) tuiConfig {
	cfg := tuiConfig{
		EnabledBlocks: map[blockID]bool{
			blockSystem:   true,
			blockCPU:      true,
			blockRAM:      true,
			blockProcs:    false,
			blockDisks:    true,
			blockNet:      true,
			blockSecurity: true,
		},
		DNSProfiles: defaultDNSProfiles(),
		UFWProfiles: defaultUFWProfiles(),
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	var loaded tuiConfig
	if json.Unmarshal(data, &loaded) == nil {
		if len(loaded.EnabledBlocks) > 0 {
			for _, b := range allBlocksOrder {
				if val, ok := loaded.EnabledBlocks[b]; ok {
					cfg.EnabledBlocks[b] = val
				}
			}
		}
		if len(loaded.DNSProfiles) > 0 {
			cfg.DNSProfiles = loaded.DNSProfiles
		}
		if len(loaded.UFWProfiles) > 0 {
			cfg.UFWProfiles = loaded.UFWProfiles
		}
	}
	return cfg
}

func saveConfig(path string, cfg tuiConfig) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if data, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		_ = os.WriteFile(path, data, 0o644)
	}
}

func execShell(command string, timeoutSec int) (string, error) {
	ctxCmd := []string{"sh", "-c", command}
	if timeoutSec > 0 && hasBin("timeout") {
		ctxCmd = []string{"timeout", strconv.Itoa(timeoutSec), "sh", "-c", command}
	}
	cmd := exec.Command(ctxCmd[0], ctxCmd[1:]...)
	out, err := cmd.CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" && err != nil {
		trimmed = err.Error()
	}
	return trimmed, err
}

func hasBin(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func readCPUUsagePct() float64 {
	readStat := func() (total uint64, idle uint64) {
		raw, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "cpu ") {
				fields := strings.Fields(line)[1:]
				var vals []uint64
				for _, f := range fields {
					v, _ := strconv.ParseUint(f, 10, 64)
					vals = append(vals, v)
					total += v
				}
				if len(vals) > 3 {
					idle = vals[3]
				}
				if len(vals) > 4 {
					idle += vals[4]
				}
				return total, idle
			}
		}
		return 0, 0
	}

	t1, i1 := readStat()
	time.Sleep(120 * time.Millisecond)
	t2, i2 := readStat()
	dt := float64(t2 - t1)
	di := float64(i2 - i1)
	if dt <= 0 {
		return 0
	}
	used := (dt - di) / dt * 100.0
	if used < 0 {
		return 0
	}
	if used > 100 {
		return 100
	}
	return used
}

func readMemMetrics() memMetrics {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return memMetrics{}
	}
	kv := map[string]float64{}
	for _, line := range strings.Split(string(raw), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) > 0 {
			v, _ := strconv.ParseFloat(fields[0], 64)
			kv[strings.TrimSpace(parts[0])] = v * 1024
		}
	}
	gib := float64(1024 * 1024 * 1024)
	ramTot := kv["MemTotal"] / gib
	ramAvail := kv["MemAvailable"] / gib
	ramUsed := ramTot - ramAvail
	ramPct := 0.0
	if ramTot > 0 {
		ramPct = ramUsed / ramTot * 100.0
	}

	swapTot := kv["SwapTotal"] / gib
	swapFree := kv["SwapFree"] / gib
	swapUsed := swapTot - swapFree
	swapPct := 0.0
	if swapTot > 0 {
		swapPct = swapUsed / swapTot * 100.0
	}

	return memMetrics{
		ramPct:    ramPct,
		ramUsed:   ramUsed,
		ramTotal:  ramTot,
		swapPct:   swapPct,
		swapUsed:  swapUsed,
		swapTotal: swapTot,
	}
}

func metricColor(pct float64) lipgloss.Color {
	if pct >= 85 {
		return lipgloss.Color("1")
	}
	if pct >= 60 {
		return lipgloss.Color("3")
	}
	return lipgloss.Color("2")
}

func renderASCIIBar(pct float64, width int) string {
	if width < 6 {
		width = 6
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int((pct / 100.0) * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	col := metricColor(pct)

	barFilled := lipgloss.NewStyle().
		Bold(true).
		Foreground(col).
		Render(strings.Repeat("█", filled))

	barEmpty := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Render(strings.Repeat("░", empty))

	pctText := lipgloss.NewStyle().
		Bold(true).
		Foreground(col).
		Render(fmt.Sprintf(" %5.1f%%", pct))

	return "[" + barFilled + barEmpty + "]" + pctText
}

func colorizeLabel(text string, col lipgloss.Color, bold bool) string {
	st := lipgloss.NewStyle().Foreground(col)
	if bold {
		st = st.Bold(true)
	}
	return st.Render(text)
}

func buildLiveWidgetText(cfg tuiConfig, barWidth int) string {
	var sections []string

	for _, b := range allBlocksOrder {
		if !cfg.EnabledBlocks[b] {
			continue
		}
		switch b {
		case blockSystem:
			host, _ := os.Hostname()
			kernel, _ := execShell("uname -sr", 2)
			sec := colorizeLabel("[System] ", lipgloss.Color("6"), true) +
				colorizeLabel(fmt.Sprintf("%s | %s", host, kernel), lipgloss.Color("7"), false)
			sections = append(sections, sec)

		case blockCPU:
			pct := readCPUUsagePct()
			head := colorizeLabel("[CPU]  ", lipgloss.Color("3"), true) +
				renderASCIIBar(pct, barWidth)
			sections = append(sections, head)

		case blockRAM:
			m := readMemMetrics()
			ramLine := colorizeLabel("[RAM]  ", lipgloss.Color("5"), true) +
				renderASCIIBar(m.ramPct, barWidth) +
				colorizeLabel(fmt.Sprintf(" %.1f/%.1fG", m.ramUsed, m.ramTotal), lipgloss.Color("7"), false)

			swapCol := lipgloss.Color("4")
			if m.swapPct >= 75 {
				swapCol = lipgloss.Color("1")
			}
			swapLine := colorizeLabel("[SWAP] ", swapCol, true) +
				renderASCIIBar(m.swapPct, barWidth) +
				colorizeLabel(fmt.Sprintf(" %.1f/%.1fG", m.swapUsed, m.swapTotal), lipgloss.Color("7"), false)

			sections = append(sections, ramLine+"\n"+swapLine)

		case blockProcs:
			top, _ := execShell("ps -eo pid,pcpu,pmem,comm --sort=-pcpu | head -n 4", 2)
			sec := colorizeLabel("[Top CPU]\n", lipgloss.Color("3"), true) +
				colorizeLabel(top, lipgloss.Color("7"), false)
			sections = append(sections, sec)

		case blockDisks:
			dfOut, _ := execShell(`df -h / | tail -n 1 | awk '{print $3 "/" $2 " (" $5 ")"}'`, 2)
			diskCol := lipgloss.Color("2")
			if strings.Contains(dfOut, "9") || strings.Contains(dfOut, "8") {
				diskCol = lipgloss.Color("3")
			}
			sec := colorizeLabel("[Dyski] ", lipgloss.Color("2"), true) +
				colorizeLabel("Root: "+dfOut, diskCol, false)
			sections = append(sections, sec)

		case blockNet:
			ufwSt, _ := execShell(`grep -i '^ENABLED=' /etc/ufw/ufw.conf 2>/dev/null | head -n 1 || echo 'UFW=n/a'`, 2)
			ifaces, _ := execShell(`ip -br addr show scope global 2>/dev/null | awk '{print $1 ":" $3}' | tr '\n' ' ' | sed 's/ $//'`, 2)
			sec := colorizeLabel("[Sieć] ", lipgloss.Color("4"), true) +
				colorizeLabel(fmt.Sprintf("%s | %s", strings.TrimSpace(ufwSt), ifaces), lipgloss.Color("7"), false)
			sections = append(sections, sec)

		case blockSecurity:
			reb := "NIE"
			rebCol := lipgloss.Color("2")
			if _, err := os.Stat("/var/run/reboot-required"); err == nil {
				reb = "TAK"
				rebCol = lipgloss.Color("1")
			}
			clam := "brak"
			if hasBin("clamscan") || hasBin("freshclam") {
				clam = "OK"
			}
			lynis := "brak"
			if matches, _ := filepath.Glob("/var/log/lynis*.html"); len(matches) > 0 {
				lynis = "HTML"
			}
			sec := colorizeLabel("[Bezpieczeństwo] ", lipgloss.Color("1"), true) +
				colorizeLabel("Reboot:", lipgloss.Color("7"), false) +
				colorizeLabel(reb, rebCol, true) +
				colorizeLabel(fmt.Sprintf(" | ClamAV:%s | Lynis:%s", clam, lynis), lipgloss.Color("7"), false)
			sections = append(sections, sec)
		}
	}

	if len(sections) == 0 {
		return colorizeLabel("Wszystkie bloki ukryte. Wciśnij [F9 / m] -> Opcje, aby włączyć.", lipgloss.Color("3"), false)
	}
	return strings.Join(sections, "\n")
}

func applyDNSProfile(p dnsProfile) (string, error) {
	if len(p.Servers) == 0 {
		return "", fmt.Errorf("brak serwerów DNS w profilu %s", p.Name)
	}
	dnsList := strings.Join(p.Servers, " ")
	cmd := fmt.Sprintf(
		`pkexec sh -c 'for i in $(ip -o link show | awk -F": " "{print \$2}" | cut -d@ -f1 | grep -v ^lo$); do resolvectl dns "$i" %s 2>/dev/null || true; done; resolvectl flush-caches 2>/dev/null || true; resolvectl status | head -n 30'`,
		dnsList,
	)
	return execShell(cmd, 20)
}

func applyUFWProfile(p ufwProfile) (string, error) {
	inc := strings.TrimSpace(p.Incoming)
	out := strings.TrimSpace(p.Outgoing)
	if inc == "" {
		inc = "deny"
	}
	if out == "" {
		out = "allow"
	}
	cmd := fmt.Sprintf(
		"pkexec sh -c 'ufw default %s incoming && ufw default %s outgoing && ufw reload && ufw status'",
		inc, out,
	)
	return execShell(cmd, 20)
}

func buildMenus(cfg tuiConfig) []menuCategory {
	var sysActions = []actionDef{
		{
			id: "sys_info", title: "Informacje o systemie", description: "Host, jądro, uptime + zalogowani użytkownicy (who)",
			run: func(_ *model) (string, error) {
				cmd := `hostnamectl 2>/dev/null || uname -a
echo "---"
uptime
echo "=== Zalogowani użytkownicy (who) ==="
who -a 2>/dev/null || who`
				return execShell(cmd, 5)
			},
		},
		{
			id: "logged_users", title: "Zalogowani użytkownicy (who)", description: "Szczegółowa lista zalogowanych użytkowników (who -u)",
			run: func(_ *model) (string, error) {
				return execShell("who -u; echo '---'; who", 5)
			},
		},
		{
			id: "cpu_snap", title: "Szczegóły CPU", description: "Model, rdzenie, taktowanie",
			run: func(_ *model) (string, error) {
				return execShell(`lscpu | grep -E 'Model name|CPU\(s\)|MHz' || head -n 25 /proc/cpuinfo`, 5)
			},
		},
		{
			id: "mem_snap", title: "Szczegóły RAM / SWAP", description: "free -h oraz aktywne swapy",
			run: func(_ *model) (string, error) {
				return execShell("free -h; echo '---'; cat /proc/swaps", 5)
			},
		},
		{
			id: "flush_swap", title: "Zwolnij SWAP", description: "pkexec swapoff -a && swapon -a", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec sh -c 'swapoff -a && swapon -a'", 30)
			},
		},
		{
			id: "top_procs", title: "Top procesy (CPU/RAM)", description: "Najbardziej obciążające procesy",
			run: func(_ *model) (string, error) {
				return execShell("ps -eo pid,ppid,pcpu,pmem,comm --sort=-pcpu | head -n 18", 5)
			},
		},
		{
			id: "disk_scan", title: "Podgląd czyszczenia", description: "Rozmiar cache, logów i kosza (bez usuwania)",
			run: func(_ *model) (string, error) {
				return execShell("du -sh /var/cache/apt/archives ~/.cache ~/.local/share/Trash/files 2>/dev/null || true", 10)
			},
		},
	}

	var netActions = []actionDef{
		{
			id: "net_status", title: "Status sieci i interfejsów", description: "Adresy IP, trasy, połączenia NM",
			run: func(_ *model) (string, error) {
				return execShell("ip -br addr; echo '---'; nmcli -t -f DEVICE,TYPE,STATE,CONNECTION device status 2>/dev/null || true", 5)
			},
		},
		{
			id: "ufw_status", title: "Status zapory UFW", description: "ufw status verbose (z fallbackiem pkexec)",
			run: func(_ *model) (string, error) {
				out, err := execShell("ufw status verbose", 5)
				if err != nil || strings.Contains(out, "uprawnień") || strings.Contains(out, "permission") || out == "" {
					return execShell("pkexec ufw status verbose", 15)
				}
				return out, nil
			},
		},
		{
			id: "open_ufw_profiles", title: "Profile UFW ▸", description: "Lista profili w popup: uruchom, zmień, skasuj",
			run: func(m *model) (string, error) {
				m.profListKind = profActUFW
				m.profListIdx = 0
				m.profMenuOpen = false
				m.profMenuIdx = 0
				m.promptMsg = "Profile UFW: [↑/↓] wybierz, [Enter] opcje (uruchom/zmień/skasuj), [Esc] zamknij"
				return "Otwarto listę profili UFW.", nil
			},
		},
		{
			id: "add_ufw_profile", title: "+ Dodaj profil UFW", description: "Formularz w lewym oknie: nazwa + polityka in/out",
			run: func(m *model) (string, error) {
				m.editProfKind = profActNone
				m.editProfIdx = 0
				m.formKind = formUFW
				m.formFieldIdx = 0
				m.formName = ""
				m.formValue = "deny/allow"
				m.formError = ""
				m.promptMsg = "Nowy profil UFW: wpisz nazwę i politykę in/out, [Enter] zapisz, [Esc] anuluj"
				return "Formularz nowego profilu UFW otwarty w lewym oknie.", nil
			},
		},
		{
			id: "ks_enable", title: "Kill switch: Włącz (WireGuard)", description: "Wbudowany killswitch (killswitch.go)", danger: true,
			run: func(_ *model) (string, error) {
				return ksEnable()
			},
		},
		{
			id: "ks_disable", title: "Kill switch: Wyłącz (domyślny ruch)", description: "Wbudowany killswitch (killswitch.go)", danger: true,
			run: func(_ *model) (string, error) {
				return ksDisable()
			},
		},
		{
			id: "ks_test", title: "Kill switch: Testuj wycieki (IPv4/IPv6)", description: "Wbudowany test wycieków (killswitch.go)", danger: true,
			run: func(_ *model) (string, error) {
				return ksTestLeaks()
			},
		},
		{
			id: "open_dns_profiles", title: "Profile DNS ▸", description: "Lista profili w popup: uruchom, zmień, skasuj",
			run: func(m *model) (string, error) {
				m.profListKind = profActDNS
				m.profListIdx = 0
				m.profMenuOpen = false
				m.profMenuIdx = 0
				m.promptMsg = "Profile DNS: [↑/↓] wybierz, [Enter] opcje (uruchom/zmień/skasuj), [Esc] zamknij"
				return "Otwarto listę profili DNS.", nil
			},
		},
		{
			id: "add_dns_profile", title: "+ Dodaj profil DNS", description: "Formularz w lewym oknie: nazwa + IP serwerów DNS",
			run: func(m *model) (string, error) {
				m.editProfKind = profActNone
				m.editProfIdx = 0
				m.formKind = formDNS
				m.formFieldIdx = 0
				m.formName = ""
				m.formValue = ""
				m.formError = ""
				m.promptMsg = "Nowy profil DNS: wpisz nazwę i adresy IP DNS, [Enter] zapisz, [Esc] anuluj"
				return "Formularz nowego profilu DNS otwarty w lewym oknie.", nil
			},
		},
		{
			id: "restart_dns", title: "Restart DNS", description: "pkexec systemctl restart systemd-resolved && resolvectl flush-caches", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec sh -c 'systemctl restart systemd-resolved && resolvectl flush-caches && resolvectl status | head -n 25'", 20)
			},
		},
		{
			id: "restart_nm", title: "Restartuj NetworkManager", description: "pkexec systemctl restart NetworkManager", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec systemctl restart NetworkManager", 20)
			},
		},
		{
			id: "open_nm_profiles", title: "Profile połączeń ▸", description: "Lista profili NM w popup: aktywuj/wyłącz, backup, przywróć, skasuj",
			run: func(m *model) (string, error) {
				profs, err := nmGetProfiles()
				if err != nil {
					return "", err
				}
				m.nmProfilesCache = profs
				m.profListKind = profActNM
				m.profListIdx = 0
				m.profMenuOpen = false
				m.profMenuIdx = 0
				m.promptMsg = "Profile połączeń: [↑/↓] wybierz, [Enter] opcje, [Esc] zamknij"
				return nmListReport("name")
			},
		},
	}

	var secActions = []actionDef{
		{
			id: "sec_summary", title: "Pełny podgląd bezpieczeństwa", description: "Aktualizacje, UFW, porty, reboot, Lynis, ClamAV",
			run: func(_ *model) (string, error) {
				cmd := `
echo "=== Reboot ==="
test -f /var/run/reboot-required && echo "WYMAGANY" || echo "NIE"
echo "=== UFW ==="
ufw status 2>&1 || true
echo "=== Nasłuchujące porty ==="
ss -tulnp 2>/dev/null || ss -tuln 2>/dev/null || true
echo "=== ClamAV ==="
sigtool --info /var/lib/clamav/daily.cvd /var/lib/clamav/daily.cld 2>/dev/null | head -n 8 || echo "brak baz CVD/CLD"
`
				return execShell(cmd, 10)
			},
		},
		{
			id: "check_updates", title: "Sprawdź dostępne aktualizacje", description: "apt-check / apt list --upgradable",
			run: func(_ *model) (string, error) {
				return execShell("/usr/lib/update-notifier/apt-check 2>&1 || apt list --upgradable 2>/dev/null | head -n 30", 15)
			},
		},
		{
			id: "listening_ports", title: "Lista otwartych portów", description: "ss -tuan / ss -tulnp",
			run: func(_ *model) (string, error) {
				return execShell("ss -tuan", 5)
			},
		},
		{
			id: "clamav_freshclam", title: "Aktualizuj bazy ClamAV", description: "pkexec freshclam", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec freshclam", 60)
			},
		},
		{
			id: "clamav_report", title: "Ostatni raport ClamAV", description: "Ostatnie wpisy z /var/log/clamav",
			run: func(_ *model) (string, error) {
				return execShell("tail -n 30 /var/log/clamav/*.log 2>/dev/null || echo 'Brak logów ClamAV'", 5)
			},
		},
		{
			id: "lynis_audit", title: "Uruchom audyt Lynis", description: "pkexec lynis audit system (w kolorze)", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec env TERM=xterm-256color FORCE_COLOR=1 lynis audit system --quick | tail -n 55", 90)
			},
		},
	}

	var optActions = []actionDef{
		{
			id: "toggle_blocks", title: "Bloki widżetu na żywo...", description: "Włącza lub ukrywa bloki w lewym oknie",
			run: func(m *model) (string, error) {
				m.settingsMode = true
				m.promptMsg = "Bloki widżetu: [↑/↓] wybierz, [Spacja/Enter] przełącz, [Esc] zamknij"
				return "Wybierz bloki widżetu na żywo w lewym oknie.", nil
			},
		},
		{
			id: "show_config", title: "Pokaż konfigurację (tui.json)", description: "Podgląd zapisanych profili DNS i UFW",
			run: func(m *model) (string, error) {
				data, err := os.ReadFile(m.cfgPath)
				if err != nil {
					return fmt.Sprintf("Ścieżka: %s\nBrak pliku lub błąd odczytu: %v", m.cfgPath, err), nil
				}
				return fmt.Sprintf("Ścieżka: %s\n\n%s", m.cfgPath, string(data)), nil
			},
		},
	}

	return []menuCategory{
		{id: "system", label: "System", actions: sysActions},
		{id: "net", label: "Sieć", actions: netActions},
		{id: "security", label: "Bezpieczeństwo", actions: secActions},
		{id: "options", label: "Opcje", actions: optActions},
	}
}

func computeBarWidth(paneWidth int) int {
	barW := paneWidth - 24
	if barW < 8 {
		barW = 8
	}
	if barW > 24 {
		barW = 24
	}
	return barW
}

func initialModel() model {
	cfgPath := configFilePath()
	cfg := loadConfig(cfgPath)
	menus := buildMenus(cfg)
	paneW := 56
	return model{
		width:           120,
		height:          32,
		menus:           menus,
		menuOpen:        false,
		menuCatIdx:      0,
		menuItemIdx:     0,
		setIdx:          0,
		cfg:             cfg,
		cfgPath:         cfgPath,
		liveWidgetText:  buildLiveWidgetText(cfg, computeBarWidth(paneW)),
		lastActionTitle: "Brak wykonanej akcji",
		lastActionOut:   "Masz dwa duże okna robocze poniżej górnego paska menu.\nNaciśnij [F9] lub [m], aby otworzyć rozwijane menu jak w Midnight Commanderze.\n[← / →] zmienia zakładkę menu, [↑ / ↓] wybiera pozycję, [Enter] uruchamia.",
		promptMsg:       "Gotowy ([F9 / m] = menu)",
		cursorBlink:     true,
	}
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func spinTickCmd() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg {
		return spinTickMsg(t)
	})
}

func runActionAsync(act actionDef, mCopy model) tea.Cmd {
	return func() tea.Msg {
		out, err := act.run(&mCopy)
		return actionDoneMsg{
			title:  act.title,
			output: out,
			err:    err,
		}
	}
}

func wrapAndFlattenLines(text string, maxCols int) []string {
	if maxCols < 8 {
		maxCols = 8
	}
	rawLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, rl := range rawLines {
		runes := []rune(rl)
		if len(runes) == 0 {
			out = append(out, "")
			continue
		}
		for len(runes) > maxCols {
			out = append(out, string(runes[:maxCols]))
			runes = runes[maxCols:]
		}
		out = append(out, string(runes))
	}
	return out
}

func renderViewportWithScrollbar(text string, offset int, visibleRows int, textCols int) string {
	if visibleRows < 1 {
		visibleRows = 1
	}
	if textCols < 8 {
		textCols = 8
	}
	allLines := wrapAndFlattenLines(text, textCols)
	total := len(allLines)

	maxOffset := total - visibleRows
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}

	end := offset + visibleRows
	if end > total {
		end = total
	}
	slice := allLines[offset:end]

	hasOverflow := total > visibleRows
	thumbSize := visibleRows
	thumbPos := 0
	if hasOverflow {
		thumbSize = (visibleRows * visibleRows) / total
		if thumbSize < 1 {
			thumbSize = 1
		}
		if thumbSize > visibleRows {
			thumbSize = visibleRows
		}
		scrollRange := visibleRows - thumbSize
		if scrollRange > 0 && maxOffset > 0 {
			thumbPos = (offset * scrollRange) / maxOffset
		}
	}

	var rows []string
	for r := 0; r < visibleRows; r++ {
		lineText := ""
		if r < len(slice) {
			lineText = slice[r]
		}
		runes := []rune(lineText)
		if len(runes) > textCols {
			runes = runes[:textCols]
		}
		padded := string(runes)
		if len(runes) < textCols {
			padded += strings.Repeat(" ", textCols-len(runes))
		}

		sbChar := " "
		if hasOverflow {
			if r >= thumbPos && r < thumbPos+thumbSize {
				sbChar = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6")).Render("█")
			} else {
				sbChar = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("│")
			}
		}
		rows = append(rows, padded+" "+sbChar)
	}
	return strings.Join(rows, "\n")
}

func (m *model) currentFieldPtr() *string {
	if m.formFieldIdx == 0 {
		return &m.formName
	}
	return &m.formValue
}

func (m *model) submitForm() {
	name := strings.TrimSpace(m.formName)
	val := strings.TrimSpace(m.formValue)
	if name == "" {
		m.formError = "Podaj nazwę profilu!"
		m.formFieldIdx = 0
		return
	}
	if val == "" {
		m.formError = "Wartość nie może być pusta!"
		m.formFieldIdx = 1
		return
	}

	if m.formKind == formDNS {
		parts := strings.FieldsFunc(val, func(r rune) bool {
			return r == ',' || r == ';' || r == ' ' || r == '\t'
		})
		var servers []string
		for _, sp := range parts {
			t := strings.TrimSpace(sp)
			if t != "" {
				servers = append(servers, t)
			}
		}
		if len(servers) == 0 {
			m.formError = "Podaj co najmniej jeden adres IP DNS!"
			m.formFieldIdx = 1
			return
		}
		prof := dnsProfile{Name: name, Servers: servers}
		if m.editProfKind == profActDNS && m.editProfIdx >= 0 && m.editProfIdx < len(m.cfg.DNSProfiles) {
			m.cfg.DNSProfiles[m.editProfIdx] = prof
			m.editProfKind = profActNone
			m.editProfIdx = 0
			m.lastActionTitle = "Zmieniono profil DNS"
			m.promptMsg = "Zaktualizowano profil DNS: " + prof.Name
		} else {
			m.cfg.DNSProfiles = append(m.cfg.DNSProfiles, prof)
			m.lastActionTitle = "Dodano profil DNS"
			m.promptMsg = "Zapisano profil DNS: " + prof.Name
		}
		saveConfig(m.cfgPath, m.cfg)
		m.menus = buildMenus(m.cfg)
		m.formKind = formNone
		m.formFieldIdx = 0
		m.formName = ""
		m.formValue = ""
		m.formError = ""
		m.lastActionOut = fmt.Sprintf("Profil: %s\nSerwery: %s\nPlik: %s", prof.Name, strings.Join(prof.Servers, ", "), m.cfgPath)
		return
	}

	if m.formKind == formUFW {
		norm := strings.ToLower(strings.ReplaceAll(val, " ", ""))
		parts := strings.SplitN(norm, "/", 2)
		inc := "deny"
		out := "allow"
		if len(parts) == 2 {
			if parts[0] == "allow" || parts[0] == "deny" || parts[0] == "reject" || parts[0] == "limit" {
				inc = parts[0]
			}
			if parts[1] == "allow" || parts[1] == "deny" || parts[1] == "reject" {
				out = parts[1]
			}
		}
		prof := ufwProfile{
			Name:        name,
			Incoming:    inc,
			Outgoing:    out,
			Description: fmt.Sprintf("Własny profil: incoming=%s, outgoing=%s", inc, out),
		}
		if m.editProfKind == profActUFW && m.editProfIdx >= 0 && m.editProfIdx < len(m.cfg.UFWProfiles) {
			m.cfg.UFWProfiles[m.editProfIdx] = prof
			m.editProfKind = profActNone
			m.editProfIdx = 0
			m.lastActionTitle = "Zmieniono profil UFW"
			m.promptMsg = "Zaktualizowano profil UFW: " + prof.Name
		} else {
			m.cfg.UFWProfiles = append(m.cfg.UFWProfiles, prof)
			m.lastActionTitle = "Dodano profil UFW"
			m.promptMsg = "Zapisano profil UFW: " + prof.Name
		}
		saveConfig(m.cfgPath, m.cfg)
		m.menus = buildMenus(m.cfg)
		m.formKind = formNone
		m.formFieldIdx = 0
		m.formName = ""
		m.formValue = ""
		m.formError = ""
		m.lastActionOut = fmt.Sprintf("Profil: %s\nIncoming: %s\nOutgoing: %s\nPlik: %s", prof.Name, prof.Incoming, prof.Outgoing, m.cfgPath)
	}
}

func (m *model) handleFormKey(key string) bool {
	if m.formKind == formNone {
		return false
	}
	m.formError = ""
	switch key {
	case "esc", "ctrl+c":
		m.formKind = formNone
		m.editProfKind = profActNone
		m.editProfIdx = 0
		m.formFieldIdx = 0
		m.formName = ""
		m.formValue = ""
		m.formError = ""
		m.promptMsg = "Anulowano formularz"
		return true
	case "up", "shift+tab":
		if m.formFieldIdx > 0 {
			m.formFieldIdx--
		} else {
			m.formFieldIdx = 1
		}
		return true
	case "down", "tab":
		m.formFieldIdx = (m.formFieldIdx + 1) % 2
		return true
	case "backspace":
		ptr := m.currentFieldPtr()
		runes := []rune(*ptr)
		if len(runes) > 0 {
			*ptr = string(runes[:len(runes)-1])
		}
		return true
	case "enter":
		if m.formFieldIdx == 0 && strings.TrimSpace(m.formValue) == "" {
			m.formFieldIdx = 1
			return true
		}
		m.submitForm()
		return true
	default:
		ptr := m.currentFieldPtr()
		if len([]rune(key)) == 1 {
			*ptr += key
			return true
		}
		if key == "space" {
			*ptr += " "
			return true
		}
		return true
	}
}

func (m *model) handleProfilePopupKey(key string) (bool, tea.Cmd) {
	if m.profListKind == profActNone {
		return false, nil
	}

	var count int
	maxSubOpt := 2
	switch m.profListKind {
	case profActDNS:
		count = len(m.cfg.DNSProfiles)
	case profActUFW:
		count = len(m.cfg.UFWProfiles)
	case profActNM:
		count = len(m.nmProfilesCache)
		maxSubOpt = 10
	}

	if m.profMenuOpen {
		switch key {
		case "esc":
			m.profMenuOpen = false
			m.profMenuIdx = 0
			m.promptMsg = "Powrót do listy profili: [↑/↓] wybierz, [Enter] opcje, [Esc] zamknij"
			return true, nil
		case "up", "k":
			if m.profMenuIdx > 0 {
				m.profMenuIdx--
			}
			return true, nil
		case "down", "j":
			if m.profMenuIdx < maxSubOpt {
				m.profMenuIdx++
			}
			return true, nil
		case "enter":
			opt := m.profMenuIdx
			m.profMenuOpen = false
			m.profMenuIdx = 0

			if m.profListKind == profActNM && m.profListIdx >= 0 && m.profListIdx < len(m.nmProfilesCache) {
				prof := m.nmProfilesCache[m.profListIdx]
				m.profListKind = profActNone
				switch opt {
				case 0:
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Odświeżanie profili NM..."
					act := actionDef{
						id: "nm_refresh", title: "Odśwież profile NM",
						run: func(_ *model) (string, error) { return nmListReport("name") },
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 1:
					m.actionRunning = true
					m.spinnerIdx = 0
					subcmd := "up"
					label := "Aktywuj NM: " + prof.Name
					if prof.Status == "Aktywne" {
						subcmd = "down"
						label = "Wyłącz NM: " + prof.Name
					}
					m.promptMsg = label + "..."
					act := actionDef{
						id: "nm_toggle", title: label, danger: false,
						run: func(_ *model) (string, error) {
							return nmRunPrivileged("connection", subcmd, "uuid", prof.UUID)
						},
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 2:
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Szczegóły profilu: " + prof.Name + "..."
					act := actionDef{
						id: "nm_inspect", title: "Szczegóły NM: " + prof.Name,
						run: func(_ *model) (string, error) { return nmInspectProfile(prof.UUID) },
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 3:
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Przełączanie autoconnect: " + prof.Name + "..."
					act := actionDef{
						id: "nm_autoconnect", title: "Autoconnect NM: " + prof.Name,
						run: func(_ *model) (string, error) { return nmToggleAutoconnect(prof.UUID) },
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 4:
					m.nmInputKind = nmInputCloneName
					m.nmInputBuf = prof.Name + "-kopia"
					m.nmTargetUUID = prof.UUID
					m.nmTargetName = prof.Name
					m.promptMsg = "Nowa nazwa kopii [" + prof.Name + "-kopia]: [Enter] zatwierdź, [Esc] anuluj"
					return true, nil
				case 5:
					m.nmInputKind = nmInputExportPath
					ext := ".nmconnection"
					if prof.Type == "vpn" {
						ext = ".ovpn"
					}
					m.nmInputBuf = prof.Name + ext
					m.nmTargetUUID = prof.UUID
					m.nmTargetName = prof.Name
					m.promptMsg = "Ścieżka eksportu: [Enter] zapisz, [Esc] anuluj"
					return true, nil
				case 6:
					m.nmInputKind = nmInputWGPath
					m.nmInputBuf = ""
					m.promptMsg = "Ścieżka pliku WireGuard (.conf): [Enter] importuj, [Esc] anuluj"
					return true, nil
				case 7:
					m.nmInputKind = nmInputOVPNPath
					m.nmInputBuf = ""
					m.promptMsg = "Ścieżka pliku OpenVPN (.ovpn): [Enter] importuj, [Esc] anuluj"
					return true, nil
				case 8:
					m.nmInputKind = nmInputEthSpec
					m.nmInputBuf = "Wired-profil|*|192.168.1.100/24|192.168.1.1|1.1.1.1"
					m.promptMsg = "Ethernet (Nazwa|if|IP/maska|gw|dns): [Enter] dodaj, [Esc] anuluj"
					return true, nil
				case 9:
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Backup profili NM..."
					act := actionDef{
						id: "nm_backup", title: "Backup profili NM", danger: false,
						run: func(_ *model) (string, error) { return nmBackupDefault() },
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 10:
					act := actionDef{
						id: "nm_delete", title: "Usuń profil NM: " + prof.Name, description: "UUID: " + prof.UUID, danger: true,
						run: func(_ *model) (string, error) {
							return nmRunPrivileged("connection", "delete", "uuid", prof.UUID)
						},
					}
					m.pendingAction = &act
					m.confirmDanger = true
					m.promptMsg = "Potwierdź usunięcie profilu NM: [y] tak, [n] nie"
					return true, nil
				}
			}

			if m.profListKind == profActDNS && m.profListIdx >= 0 && m.profListIdx < len(m.cfg.DNSProfiles) {
				prof := m.cfg.DNSProfiles[m.profListIdx]
				kind := m.profListKind
				idx := m.profListIdx
				m.profListKind = profActNone
				switch opt {
				case 0:
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Wykonywanie DNS: " + prof.Name + "..."
					act := actionDef{
						id: "dns_run", title: "DNS: " + prof.Name, danger: false,
						run: func(_ *model) (string, error) { return applyDNSProfile(prof) },
					}
					return true, tea.Batch(runActionAsync(act, *m), spinTickCmd())
				case 1:
					m.profListKind = profActNone
					m.profMenuOpen = false
					m.editProfKind = kind
					m.editProfIdx = idx
					m.formKind = formDNS
					m.formFieldIdx = 0
					m.formName = prof.Name
					m.formValue = strings.Join(prof.Servers, " ")
					m.formError = ""
					m.promptMsg = "Zmiana profilu DNS: [↑/↓] pole, [Enter] zapisz, [Esc] anuluj"
					return true, nil
				case 2:
					m.cfg.DNSProfiles = append(m.cfg.DNSProfiles[:idx], m.cfg.DNSProfiles[idx+1:]...)
					saveConfig(m.cfgPath, m.cfg)
					m.menus = buildMenus(m.cfg)
					ts := time.Now().Format("15:04:05")
					m.lastActionTitle = fmt.Sprintf("[%s] Skasowano profil DNS: %s", ts, prof.Name)
					m.lastActionOut = fmt.Sprintf("Skasowano profil DNS: %s\nZapisano w: %s", prof.Name, m.cfgPath)
					m.promptMsg = "Skasowano profil DNS: " + prof.Name
					return true, nil
				}
			}

			if m.profListKind == profActUFW && m.profListIdx >= 0 && m.profListIdx < len(m.cfg.UFWProfiles) {
				prof := m.cfg.UFWProfiles[m.profListIdx]
				kind := m.profListKind
				idx := m.profListIdx
				m.profListKind = profActNone
				switch opt {
				case 0:
					act := actionDef{
						id: "ufw_run", title: "UFW: " + prof.Name, description: prof.Description, danger: true,
						run: func(_ *model) (string, error) { return applyUFWProfile(prof) },
					}
					m.pendingAction = &act
					m.confirmDanger = true
					m.promptMsg = "Potwierdź zastosowanie profilu UFW: [y] tak, [n] nie"
					return true, nil
				case 1:
					m.profListKind = profActNone
					m.profMenuOpen = false
					m.editProfKind = kind
					m.editProfIdx = idx
					m.formKind = formUFW
					m.formFieldIdx = 0
					m.formName = prof.Name
					m.formValue = prof.Incoming + "/" + prof.Outgoing
					m.formError = ""
					m.promptMsg = "Zmiana profilu UFW: [↑/↓] pole, [Enter] zapisz, [Esc] anuluj"
					return true, nil
				case 2:
					m.cfg.UFWProfiles = append(m.cfg.UFWProfiles[:idx], m.cfg.UFWProfiles[idx+1:]...)
					saveConfig(m.cfgPath, m.cfg)
					m.menus = buildMenus(m.cfg)
					ts := time.Now().Format("15:04:05")
					m.lastActionTitle = fmt.Sprintf("[%s] Skasowano profil UFW: %s", ts, prof.Name)
					m.lastActionOut = fmt.Sprintf("Skasowano profil UFW: %s\nZapisano w: %s", prof.Name, m.cfgPath)
					m.promptMsg = "Skasowano profil UFW: " + prof.Name
					return true, nil
				}
			}
			return true, nil
		}
		return true, nil
	}

	switch key {
	case "esc":
		m.profListKind = profActNone
		m.profListIdx = 0
		m.profMenuOpen = false
		m.profMenuIdx = 0
		m.promptMsg = "Zamknięto listę profili"
		return true, nil
	case "up", "k":
		if m.profListIdx > 0 {
			m.profListIdx--
		}
		return true, nil
	case "down", "j":
		if m.profListIdx < count-1 {
			m.profListIdx++
		}
		return true, nil
	case "enter":
		if count > 0 {
			m.profMenuOpen = true
			m.profMenuIdx = 0
			m.promptMsg = "Akcja profilu: [↑/↓] wybierz opcję, [Enter] zatwierdź, [Esc] wstecz"
		}
		return true, nil
	}
	return true, nil
}

func (m model) handleNMInputKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "ctrl+c":
		m.nmInputKind = nmInputNone
		m.nmInputBuf = ""
		m.nmTargetUUID = ""
		m.nmTargetName = ""
		m.promptMsg = "Anulowano akcję NM"
		return m, nil
	case "backspace":
		runes := []rune(m.nmInputBuf)
		if len(runes) > 0 {
			m.nmInputBuf = string(runes[:len(runes)-1])
		}
		return m, nil
	case "space":
		m.nmInputBuf += " "
		return m, nil
	case "enter":
		val := strings.TrimSpace(m.nmInputBuf)
		kind := m.nmInputKind
		uuid := m.nmTargetUUID
		name := m.nmTargetName
		m.nmInputKind = nmInputNone
		m.nmInputBuf = ""
		m.nmTargetUUID = ""
		m.nmTargetName = ""

		m.actionRunning = true
		m.spinnerIdx = 0
		switch kind {
		case nmInputCloneName:
			if val == "" {
				val = name + "-kopia"
			}
			m.promptMsg = "Duplikowanie profilu NM..."
			act := actionDef{
				id: "nm_clone", title: "Duplikuj NM: " + val,
				run: func(_ *model) (string, error) { return nmCloneProfile(uuid, val) },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputExportPath:
			if val == "" {
				val = name + ".nmconnection"
			}
			m.promptMsg = "Eksport profilu NM..."
			act := actionDef{
				id: "nm_export", title: "Eksport NM: " + name,
				run: func(_ *model) (string, error) { return nmExportProfile(uuid, val) },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputWGPath:
			m.promptMsg = "Import WireGuard (.conf)..."
			act := actionDef{
				id: "nm_wg", title: "WireGuard z pliku: " + val,
				run: func(_ *model) (string, error) { return nmImportWireGuardFile(val, "") },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputOVPNPath:
			m.promptMsg = "Import OpenVPN (.ovpn)..."
			act := actionDef{
				id: "nm_ovpn", title: "OpenVPN z pliku: " + val,
				run: func(_ *model) (string, error) { return nmImportOpenVPNFile(val, "", "", "") },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputEthSpec:
			parts := strings.Split(val, "|")
			pAt := func(i int) string {
				if i < len(parts) {
					return strings.TrimSpace(parts[i])
				}
				return ""
			}
			eName := pAt(0)
			if eName == "" {
				eName = "Wired-profil"
			}
			eIf := pAt(1)
			eIP := pAt(2)
			eGW := pAt(3)
			eDNS := pAt(4)
			m.promptMsg = "Dodawanie profilu Ethernet..."
			act := actionDef{
				id: "nm_eth", title: "Ethernet: " + eName,
				run: func(_ *model) (string, error) { return nmAddEthernetProfile(eName, eIf, eIP, eGW, eDNS) },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		}
		m.actionRunning = false
		return m, nil
	default:
		if len([]rune(key)) == 1 {
			m.nmInputBuf += key
		}
		return m, nil
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		leftW := m.width / 2
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))

	case spinTickMsg:
		if m.actionRunning {
			m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
			return m, spinTickCmd()
		}
		return m, nil

	case tickMsg:
		m.cursorBlink = !m.cursorBlink
		leftW := m.width / 2
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))
		return m, tickCmd()

	case actionDoneMsg:
		m.actionRunning = false
		ts := time.Now().Format("15:04:05")
		m.lastActionTitle = fmt.Sprintf("[%s] %s", ts, msg.title)
		m.lastActionOut = msg.output
		m.rightScroll = 0
		if msg.err != nil {
			m.promptMsg = fmt.Sprintf("Błąd: %v", msg.err)
		} else {
			m.promptMsg = "Gotowe: " + msg.title
		}
		leftW := m.width / 2
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))

	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+o" {
			m.hiddenToShell = !m.hiddenToShell
			if m.hiddenToShell {
				m.promptMsg = "Ukryto do powłoki (Ctrl+O wraca do action-mc)"
				return m, tea.ExitAltScreen
			} else {
				leftW := m.width / 2
				m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))
				m.promptMsg = "Przywrócono action-mc (Ctrl+O ukrywa do powłoki)"
				return m, tea.EnterAltScreen
			}
		}
		if m.hiddenToShell {
			return m, nil
		}

		if m.nmInputKind != nmInputNone {
			return m.handleNMInputKey(key)
		}

		if m.handleFormKey(key) {
			return m, nil
		}

		if m.profListKind != profActNone {
			handled, cmd := m.handleProfilePopupKey(key)
			if handled {
				return m, cmd
			}
		}

		if m.confirmDanger && m.pendingAction != nil {
			switch key {
			case "y", "Y", "enter":
				act := *m.pendingAction
				m.confirmDanger = false
				m.pendingAction = nil
				m.actionRunning = true
				m.spinnerIdx = 0
				m.promptMsg = "Wykonywanie: " + act.title + "..."
				return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
			case "n", "N", "esc", "q":
				m.confirmDanger = false
				m.pendingAction = nil
				m.promptMsg = "Anulowano akcję"
				return m, nil
			}
			return m, nil
		}

		if m.settingsMode {
			switch key {
			case "esc", "q":
				m.settingsMode = false
				saveConfig(m.cfgPath, m.cfg)
				leftW := m.width / 2
				m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))
				m.promptMsg = "Zapisano bloki widżetu"
			case "up", "k":
				if m.setIdx > 0 {
					m.setIdx--
				}
			case "down", "j":
				if m.setIdx < len(allBlocksOrder)-1 {
					m.setIdx++
				}
			case " ", "enter":
				b := allBlocksOrder[m.setIdx]
				m.cfg.EnabledBlocks[b] = !m.cfg.EnabledBlocks[b]
				saveConfig(m.cfgPath, m.cfg)
				leftW := m.width / 2
				m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))
			}
			return m, nil
		}

		if m.menuOpen {
			switch key {
			case "esc", "f9":
				m.menuOpen = false
				m.promptMsg = "Menu zamknięte ([F9 / m] = menu)"
			case "left", "h", "shift+tab":
				m.menuCatIdx = (m.menuCatIdx - 1 + len(m.menus)) % len(m.menus)
				m.menuItemIdx = 0
			case "right", "l", "tab":
				m.menuCatIdx = (m.menuCatIdx + 1) % len(m.menus)
				m.menuItemIdx = 0
			case "up", "k":
				if m.menuItemIdx > 0 {
					m.menuItemIdx--
				}
			case "down", "j":
				items := m.menus[m.menuCatIdx].actions
				if m.menuItemIdx < len(items)-1 {
					m.menuItemIdx++
				}
			case "enter":
				items := m.menus[m.menuCatIdx].actions
				if len(items) > 0 && m.menuItemIdx < len(items) {
					chosen := items[m.menuItemIdx]
					m.menuOpen = false
					if chosen.id == "open_dns_profiles" || chosen.id == "open_ufw_profiles" || chosen.id == "open_nm_profiles" ||
						chosen.id == "add_dns_profile" || chosen.id == "add_ufw_profile" || chosen.id == "toggle_blocks" {
						var mMut = m
						_, _ = chosen.run(&mMut)
						return mMut, nil
					}
					if chosen.danger {
						cp := chosen
						m.pendingAction = &cp
						m.confirmDanger = true
						m.promptMsg = "Wymagane potwierdzenie [y/n]: " + chosen.title
						return m, nil
					}
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Wykonywanie: " + chosen.title + "..."
					return m, tea.Batch(runActionAsync(chosen, m), spinTickCmd())
				}
			}
			return m, nil
		}

		switch key {
		case "ctrl+c", "q", "f10":
			saveConfig(m.cfgPath, m.cfg)
			return m, tea.Quit
		case "z":
			m.zoomCycleCount++
			if m.zoomCycleCount%4 == 0 {
				m.zoomMode = 0
				m.hiddenToShell = true
				m.promptMsg = "Ukryto do powłoki (Ctrl+O lub kolejne 'z' wraca do action-mc)"
				return m, tea.ExitAltScreen
			}
			m.zoomMode = (m.zoomMode + 1) % 3
			leftW := m.width / 2
			if m.zoomMode == 1 {
				leftW = m.width - 2
			}
			m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW))
			switch m.zoomMode {
			case 1:
				m.promptMsg = "Powiększono LEWE okno ([z] = przełącz widok)"
			case 2:
				m.promptMsg = "Powiększono PRAWE okno ([z] = przełącz widok)"
			default:
				m.promptMsg = "Widok dwuokienny ([z] = powiększ okno)"
			}
			return m, nil
		case "f9", "m", "enter":
			m.menuOpen = true
			m.promptMsg = "Menu otwarte: [←/→] kategoria, [↑/↓] akcja, [Enter] uruchom, [Esc] zamknij"
		case "left", "h":
			m.menuOpen = true
			m.menuCatIdx = (m.menuCatIdx - 1 + len(m.menus)) % len(m.menus)
			m.menuItemIdx = 0
			m.promptMsg = "Menu otwarte: [←/→] kategoria, [↑/↓] akcja, [Enter] uruchom"
		case "right", "l":
			m.menuOpen = true
			m.menuCatIdx = (m.menuCatIdx + 1) % len(m.menus)
			m.menuItemIdx = 0
			m.promptMsg = "Menu otwarte: [←/→] kategoria, [↑/↓] akcja, [Enter] uruchom"
		case "pgup":
			if m.rightScroll > 0 {
				m.rightScroll -= 4
				if m.rightScroll < 0 {
					m.rightScroll = 0
				}
			}
		case "pgdown":
			m.rightScroll += 4
		case "up", "k":
			if m.leftScroll > 0 {
				m.leftScroll -= 2
				if m.leftScroll < 0 {
					m.leftScroll = 0
				}
			}
		case "down", "j":
			m.leftScroll += 2
		}
	}

	return m, nil
}

func renderFormBox(m model) string {
	f1Prefix := "  "
	f2Prefix := "  "
	f1Cur := ""
	f2Cur := ""
	if m.formFieldIdx == 0 {
		f1Prefix = "▸ "
		f1Cur = "█"
	} else {
		f2Prefix = "▸ "
		f2Cur = "█"
	}

	if m.formKind == formDNS {
		lines := []string{
			"FORMULARZ: PROFIL DNS",
			"",
			f1Prefix + "Nazwa profilu:",
			"  [" + m.formName + f1Cur + "]",
			"",
			f2Prefix + "IP serwerów (np. 1.1.1.1 9.9.9.9):",
			"  [" + m.formValue + f2Cur + "]",
		}
		if m.formError != "" {
			lines = append(lines, "", "Błąd: "+m.formError)
		}
		lines = append(lines, "", "[↑/↓] zmień pole  [Enter] zapisz  [Esc] anuluj")
		return strings.Join(lines, "\n")
	}

	lines := []string{
		"FORMULARZ: PROFIL UFW",
		"",
		f1Prefix + "Nazwa profilu:",
		"  [" + m.formName + f1Cur + "]",
		"",
		f2Prefix + "Polityka in/out (deny/allow, deny/deny):",
		"  [" + m.formValue + f2Cur + "]",
	}
	if m.formError != "" {
		lines = append(lines, "", "Błąd: "+m.formError)
	}
	lines = append(lines, "", "[↑/↓] zmień pole  [Enter] zapisz  [Esc] anuluj")
	return strings.Join(lines, "\n")
}

func renderProfilePopup(m model, paneW int) string {
	boxW := paneW - 4
	if boxW < 36 {
		boxW = 36
	}
	if boxW > 64 {
		boxW = 64
	}

	var title string
	var items []string
	switch m.profListKind {
	case profActDNS:
		title = " PROFILE DNS (POPUP) "
		for _, p := range m.cfg.DNSProfiles {
			items = append(items, fmt.Sprintf("%s (%s)", p.Name, strings.Join(p.Servers, ", ")))
		}
	case profActNM:
		title = " PROFILE POŁĄCZEŃ (POPUP) "
		for _, p := range m.nmProfilesCache {
			items = append(items, fmt.Sprintf("%s [%s] (%s)", p.Name, p.Status, p.Type))
		}
	default:
		title = " PROFILE UFW (POPUP) "
		for _, p := range m.cfg.UFWProfiles {
			items = append(items, fmt.Sprintf("%s (%s/%s)", p.Name, p.Incoming, p.Outgoing))
		}
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Width(boxW).
		Render(title))

	if len(items) == 0 {
		rows = append(rows, lipgloss.NewStyle().
			Foreground(lipgloss.Color("3")).
			Width(boxW).
			Render(" Brak zapisanych profili. "))
	} else {
		for i, lbl := range items {
			txt := " " + lbl
			runes := []rune(txt)
			if len(runes) > boxW {
				txt = string(runes[:boxW-1]) + "…"
			} else {
				txt += strings.Repeat(" ", boxW-len(runes))
			}
			if i == m.profListIdx {
				rows = append(rows, lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color("0")).
					Background(lipgloss.Color("2")).
					Render(txt))
			} else {
				rows = append(rows, lipgloss.NewStyle().
					Foreground(lipgloss.Color("15")).
					Background(lipgloss.Color("4")).
					Render(txt))
			}
		}
	}

	if m.profMenuOpen && len(items) > 0 && m.profListIdx < len(items) {
		subOpts := []string{"uruchom", "zmień", "skasuj"}
		if m.profListKind == profActNM && m.profListIdx < len(m.nmProfilesCache) {
			toggleLbl := "aktywuj"
			if m.nmProfilesCache[m.profListIdx].Status == "Aktywne" {
				toggleLbl = "wyłącz"
			}
			subOpts = []string{
				"odśwież",
				toggleLbl,
				"szczegóły",
				"przełącz autoconnect",
				"duplikuj profil",
				"eksportuj profil",
				"+ wireguard (.conf)",
				"+ openvpn (.ovpn)",
				"+ ethernet (dhcp/static)",
				"backup wszystkich",
				"usuń",
			}
		}
		rows = append(rows, lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("3")).
			Width(boxW).
			Render(" Wybierz akcję dla profilu: "))

		for j, optName := range subOpts {
			sTxt := "   ▸ " + optName
			sRunes := []rune(sTxt)
			if len(sRunes) > boxW {
				sTxt = string(sRunes[:boxW-1]) + "…"
			} else {
				sTxt += strings.Repeat(" ", boxW-len(sRunes))
			}
			if j == m.profMenuIdx {
				rows = append(rows, lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color("0")).
					Background(lipgloss.Color("6")).
					Render(sTxt))
			} else {
				rows = append(rows, lipgloss.NewStyle().
					Foreground(lipgloss.Color("15")).
					Background(lipgloss.Color("0")).
					Render(sTxt))
			}
		}
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Padding(0, 1).
		Render(strings.Join(rows, "\n"))
}

func renderDropdownMenu(m model, paneW int) string {
	cat := m.menus[m.menuCatIdx]
	boxW := paneW - 4
	if boxW < 34 {
		boxW = 34
	}
	if boxW > 64 {
		boxW = 64
	}

	var rows []string
	header := fmt.Sprintf(" MENU: %s ", strings.ToUpper(cat.label))
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Width(boxW).
		Render(header))

	for i, act := range cat.actions {
		tag := ""
		if act.danger {
			tag = " [!]"
		}
		txt := fmt.Sprintf(" %s%s", act.title, tag)
		runes := []rune(txt)
		if len(runes) > boxW {
			txt = string(runes[:boxW-1]) + "…"
		} else {
			txt += strings.Repeat(" ", boxW-len(runes))
		}
		if i == m.menuItemIdx {
			rows = append(rows, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("2")).
				Render(txt))
		} else {
			rows = append(rows, lipgloss.NewStyle().
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("4")).
				Render(txt))
		}
	}

	desc := ""
	if len(cat.actions) > 0 && m.menuItemIdx < len(cat.actions) {
		desc = " " + cat.actions[m.menuItemIdx].description
	}
	dRunes := []rune(desc)
	if len(dRunes) > boxW {
		desc = string(dRunes[:boxW-1]) + "…"
	} else {
		desc += strings.Repeat(" ", boxW-len(dRunes))
	}
	rows = append(rows, lipgloss.NewStyle().
		Foreground(lipgloss.Color("3")).
		Background(lipgloss.Color("0")).
		Render(desc))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Padding(0, 1).
		Render(strings.Join(rows, "\n"))
}

// overlayAt composes fg block on top of bg block starting at (col, row) while preserving ANSI escape codes.
func overlayAt(col, row int, fg, bg string) string {
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")

	takeVisualCols := func(s string, maxCols int, fromStart bool) string {
		if maxCols <= 0 {
			if fromStart {
				return ""
			}
			return s
		}
		var out strings.Builder
		vis := 0
		inESC := false
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if inESC {
				if !fromStart && vis >= maxCols {
					out.WriteByte(ch)
				}
				if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
					inESC = false
				}
				continue
			}
			if ch == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
				inESC = true
				if !fromStart && vis >= maxCols {
					out.WriteString("\x1b[")
				}
				i++
				continue
			}
			r := []rune(s[i:])
			if len(r) == 0 {
				break
			}
			ru := r[0]
			rLen := len(string(ru))
			if fromStart {
				if vis < maxCols {
					out.WriteRune(ru)
				}
			} else {
				if vis >= maxCols {
					out.WriteRune(ru)
				}
			}
			vis++
			i += rLen - 1
		}
		return out.String()
	}

	fgVisualWidth := func(s string) int {
		vis := 0
		inESC := false
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if inESC {
				if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
					inESC = false
				}
				continue
			}
			if ch == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
				inESC = true
				i++
				continue
			}
			r := []rune(s[i:])
			if len(r) == 0 {
				break
			}
			ru := r[0]
			vis++
			i += len(string(ru)) - 1
		}
		return vis
	}

	for rIdx := 0; rIdx < len(fgLines); rIdx++ {
		targetRow := row + rIdx
		if targetRow < 0 || targetRow >= len(bgLines) {
			continue
		}
		fgLine := fgLines[rIdx]
		fgW := fgVisualWidth(fgLine)
		bgLine := bgLines[targetRow]
		leftPart := takeVisualCols(bgLine, col, true)
		rightPart := takeVisualCols(bgLine, col+fgW, false)
		bgLines[targetRow] = leftPart + fgLine + "\x1b[0m" + rightPart
	}
	return strings.Join(bgLines, "\n")
}

func (m model) View() string {
	if m.hiddenToShell {
		return ""
	}
	w := m.width
	if w < 60 {
		w = 80
	}
	h := m.height
	if h < 18 {
		h = 24
	}

	var barItems []string
	for i, cat := range m.menus {
		lbl := fmt.Sprintf(" %s ", cat.label)
		if m.menuOpen && i == m.menuCatIdx {
			barItems = append(barItems, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("6")).
				Render(lbl))
		} else {
			barItems = append(barItems, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("3")).
				Background(lipgloss.Color("4")).
				Render(lbl))
		}
	}

	topBar := lipgloss.NewStyle().
		Background(lipgloss.Color("4")).
		Foreground(lipgloss.Color("15")).
		Width(w).
		MaxWidth(w).
		Height(1).
		MaxHeight(1).
		Padding(0, 1).
		Render(strings.Join(barItems, "  "))

	workH := h - 3
	if workH < 10 {
		workH = 10
	}

	leftW := w / 2
	if leftW < 30 {
		leftW = 30
	}
	rightW := w - leftW - 2
	if rightW < 30 {
		rightW = 30
	}
	if m.zoomMode == 1 {
		leftW = w - 2
	} else if m.zoomMode == 2 {
		rightW = w - 2
	}

	paneBoxH := workH - 2
	if paneBoxH < 6 {
		paneBoxH = 6
	}
	paneRows := paneBoxH - 1
	if paneRows < 2 {
		paneRows = 2
	}

	var leftContent string
	var leftTitle string
	if m.formKind != formNone {
		leftTitle = "LEWE OKNO: FORMULARZ"
		leftContent = renderFormBox(m)
	} else if m.confirmDanger && m.pendingAction != nil {
		leftTitle = "LEWE OKNO: POTWIERDZENIE"
		leftContent = fmt.Sprintf(
			"POTWIERDŹ AKCJĘ\n\nAkcja: %s\nOpis:  %s\n\n[y / Enter] wykonaj\n[n / Esc] anuluj",
			m.pendingAction.title,
			m.pendingAction.description,
		)
	} else if m.settingsMode {
		leftTitle = "LEWE OKNO: BLOKI WIDŻETU"
		var rows []string
		rows = append(rows, "BLOKI WIDŻETU ([Spacja/Enter] przełącz)")
		for i, b := range allBlocksOrder {
			mark := "[ ]"
			if m.cfg.EnabledBlocks[b] {
				mark = "[x]"
			}
			prefix := "  "
			if i == m.setIdx {
				prefix = "▸ "
			}
			rows = append(rows, fmt.Sprintf("%s%s %s", prefix, mark, blockLabel(b)))
		}
		rows = append(rows, "", "[Esc] zapisz i zamknij")
		leftContent = strings.Join(rows, "\n")
	} else {
		leftTitle = "LEWE OKNO: WIDŻET (NA ŻYWO)"
		leftContent = m.liveWidgetText
	}

	leftTextCols := leftW - 4
	if leftTextCols < 12 {
		leftTextCols = 12
	}
	leftViewport := renderViewportWithScrollbar(leftContent, m.leftScroll, paneRows, leftTextCols)
	leftPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("2")).
		Width(leftW).
		MaxWidth(w).
		Height(paneBoxH).
		MaxHeight(paneBoxH + 2).
		Padding(0, 1).
		Render(leftTitle + "\n" + leftViewport)

	rightTextCols := rightW - 4
	if rightTextCols < 12 {
		rightTextCols = 12
	}
	rightViewport := renderViewportWithScrollbar(m.lastActionOut, m.rightScroll, paneRows, rightTextCols)
	rightHeader := "PRAWE OKNO: " + m.lastActionTitle
	if m.actionRunning {
		sp := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		rightHeader = fmt.Sprintf("PRAWE OKNO: [%s] Trwa akcja...", sp)
	}
	rightPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("5")).
		Width(rightW).
		MaxWidth(w).
		Height(paneBoxH).
		MaxHeight(paneBoxH + 2).
		Padding(0, 1).
		Render(rightHeader + "\n" + rightViewport)

	var mainBody string
	switch m.zoomMode {
	case 1:
		mainBody = leftPanel
	case 2:
		mainBody = rightPanel
	default:
		mainBody = lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	}

	_ = lipgloss.Height(mainBody)
	if m.formKind == formNone && m.menuOpen {
		dd := renderDropdownMenu(m, leftW)
		mainBody = overlayAt(2, 0, dd, mainBody)
	} else if m.formKind == formNone && m.profListKind != profActNone {
		pp := renderProfilePopup(m, leftW)
		mainBody = overlayAt(2, 0, pp, mainBody)
	}

	curChar := " "
	if m.cursorBlink {
		curChar = "█"
	}
	cursorStyled := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2")).Render(curChar)
	promptPrefix := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6")).Render("action-mc> ")

	spinBadge := ""
	if m.actionRunning {
		sp := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		spinBadge = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3")).Render(" ["+sp+"]") + " "
	}
	promptDisplay := m.promptMsg
	if m.nmInputKind != nmInputNone {
		promptDisplay = m.promptMsg + " [" + m.nmInputBuf + "]"
	}
	terminalBar := lipgloss.NewStyle().
		Background(lipgloss.Color("0")).
		Foreground(lipgloss.Color("15")).
		Width(w).
		MaxWidth(w).
		Height(1).
		MaxHeight(1).
		Padding(0, 1).
		Render(promptPrefix + spinBadge + promptDisplay + " " + cursorStyled)

	bottomBar := lipgloss.NewStyle().
		Background(lipgloss.Color("7")).
		Foreground(lipgloss.Color("0")).
		Width(w).
		MaxWidth(w).
		Height(1).
		MaxHeight(1).
		Padding(0, 1).
		Render(" Ctrl+O: powłoka  z: powiększ/ukryj  F9/m: menu  ←→: kategoria  ↑↓: akcja/lewe  PgUp/PgDn: prawe  q/F10: wyjście ")

	return topBar + "\n" + mainBody + "\n" + terminalBar + "\n" + bottomBar
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Błąd: %v\n", err)
		os.Exit(1)
	}
}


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

type actionDef struct {
	id          string
	title       string
	description string
	danger      bool
	run         func() (string, error)
}

type categoryDef struct {
	id      string
	label   string
	block   blockID
	actions []actionDef
}

type tuiConfig struct {
	EnabledBlocks map[blockID]bool `json:"enabled_blocks"`
}

type tickMsg time.Time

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
	categories      []categoryDef
	catIdx          int
	actIdx          int
	settingsMode    bool
	setIdx          int
	confirmDanger   bool
	pendingAction   *actionDef
	cfg             tuiConfig
	cfgPath         string
	liveWidgetText  string
	lastActionTitle string
	lastActionOut   string
	resultScroll    int
	statusMsg       string
}

func configFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "action-mc-tui.json"
	}
	return filepath.Join(home, ".config", "action-mc", "tui.json")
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
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	var loaded tuiConfig
	if json.Unmarshal(data, &loaded) == nil && len(loaded.EnabledBlocks) > 0 {
		for _, b := range allBlocksOrder {
			if val, ok := loaded.EnabledBlocks[b]; ok {
				cfg.EnabledBlocks[b] = val
			}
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
		return colorizeLabel("Wszystkie bloki ukryte. Wciśnij [s], aby włączyć.", lipgloss.Color("3"), false)
	}
	return strings.Join(sections, "\n")
}

func buildCategories() []categoryDef {
	return []categoryDef{
		{
			id:    "system",
			label: "System",
			block: blockSystem,
			actions: []actionDef{
				{
					id: "sys_info", title: "Informacje o systemie", description: "Host, jądro, dystrybucja, uptime",
					run: func() (string, error) {
						return execShell("hostnamectl 2>/dev/null || uname -a; echo '---'; uptime", 5)
					},
				},
				{
					id: "cpu_snap", title: "Szczegóły CPU", description: "Model, rdzenie, taktowanie",
					run: func() (string, error) {
						return execShell(`lscpu | grep -E 'Model name|CPU\(s\)|MHz' || head -n 25 /proc/cpuinfo`, 5)
					},
				},
				{
					id: "mem_snap", title: "Szczegóły RAM / SWAP", description: "free -h oraz aktywne swapy",
					run: func() (string, error) {
						return execShell("free -h; echo '---'; cat /proc/swaps", 5)
					},
				},
				{
					id: "flush_swap", title: "Zwolnij SWAP", description: "pkexec swapoff -a && swapon -a", danger: true,
					run: func() (string, error) {
						return execShell("pkexec sh -c 'swapoff -a && swapon -a'", 30)
					},
				},
				{
					id: "top_procs", title: "Top procesy (CPU/RAM)", description: "Najbardziej obciążające procesy",
					run: func() (string, error) {
						return execShell("ps -eo pid,ppid,pcpu,pmem,comm --sort=-pcpu | head -n 18", 5)
					},
				},
				{
					id: "disk_scan", title: "Podgląd czyszczenia", description: "Rozmiar cache, logów i kosza (bez usuwania)",
					run: func() (string, error) {
						return execShell("du -sh /var/cache/apt/archives ~/.cache ~/.local/share/Trash/files 2>/dev/null || true", 10)
					},
				},
			},
		},
		{
			id:    "net",
			label: "Sieć",
			block: blockNet,
			actions: []actionDef{
				{
					id: "net_status", title: "Status sieci i interfejsów", description: "Adresy IP, trasy, połączenia NM",
					run: func() (string, error) {
						return execShell("ip -br addr; echo '---'; nmcli -t -f DEVICE,TYPE,STATE,CONNECTION device status 2>/dev/null || true", 5)
					},
				},
				{
					id: "ufw_status", title: "Status zapory UFW", description: "ufw status verbose (z fallbackiem pkexec)",
					run: func() (string, error) {
						out, err := execShell("ufw status verbose", 5)
						if err != nil || strings.Contains(out, "uprawnień") || strings.Contains(out, "permission") || out == "" {
							return execShell("pkexec ufw status verbose", 15)
						}
						return out, nil
					},
				},
				{
					id: "ufw_dom", title: "Profil UFW: Dom", description: "deny incoming, allow outgoing, reload", danger: true,
					run: func() (string, error) {
						return execShell("pkexec sh -c 'ufw default deny incoming && ufw default allow outgoing && ufw reload'", 20)
					},
				},
				{
					id: "ufw_public", title: "Profil UFW: Publiczny", description: "deny incoming, deny outgoing, reload", danger: true,
					run: func() (string, error) {
						return execShell("pkexec sh -c 'ufw default deny incoming && ufw default deny outgoing && ufw reload'", 20)
					},
				},
				{
					id: "ks_enable", title: "Kill switch: Włącz", description: "~/ufw-killswitchv10.sh enable", danger: true,
					run: func() (string, error) {
						return execShell("pkexec bash ~/ufw-killswitchv10.sh enable", 20)
					},
				},
				{
					id: "ks_disable", title: "Kill switch: Wyłącz", description: "~/ufw-killswitchv10.sh disable", danger: true,
					run: func() (string, error) {
						return execShell("pkexec bash ~/ufw-killswitchv10.sh disable", 20)
					},
				},
				{
					id: "ks_test", title: "Kill switch: Test wycieków", description: "~/ufw-killswitchv10.sh test",
					run: func() (string, error) {
						return execShell("bash ~/ufw-killswitchv10.sh test", 20)
					},
				},
				{
					id: "dns_quad9", title: "DNS: Quad9 (9.9.9.9)", description: "resolvectl dns na aktywnych interfejsach", danger: true,
					run: func() (string, error) {
						return execShell(`pkexec sh -c 'for i in $(ip -o link show | awk -F": " "{print \$2}" | cut -d@ -f1 | grep -v ^lo$); do resolvectl dns "$i" 9.9.9.9 149.112.112.112 2>/dev/null || true; done; resolvectl status | head -n 30'`, 15)
					},
				},
				{
					id: "dns_cf", title: "DNS: Cloudflare (1.1.1.1)", description: "resolvectl dns na aktywnych interfejsach", danger: true,
					run: func() (string, error) {
						return execShell(`pkexec sh -c 'for i in $(ip -o link show | awk -F": " "{print \$2}" | cut -d@ -f1 | grep -v ^lo$); do resolvectl dns "$i" 1.1.1.1 1.0.0.1 2>/dev/null || true; done; resolvectl status | head -n 30'`, 15)
					},
				},
				{
					id: "restart_dns", title: "Restart DNS", description: "pkexec systemctl restart systemd-resolved && resolvectl flush-caches", danger: true,
					run: func() (string, error) {
						return execShell("pkexec sh -c 'systemctl restart systemd-resolved && resolvectl flush-caches && resolvectl status | head -n 25'", 20)
					},
				},
				{
					id: "restart_nm", title: "Restartuj NetworkManager", description: "pkexec systemctl restart NetworkManager", danger: true,
					run: func() (string, error) {
						return execShell("pkexec systemctl restart NetworkManager", 20)
					},
				},
			},
		},
		{
			id:    "security",
			label: "Bezpieczeństwo",
			block: blockSecurity,
			actions: []actionDef{
				{
					id: "sec_summary", title: "Pełny podgląd bezpieczeństwa", description: "Aktualizacje, UFW, porty, reboot, Lynis, ClamAV",
					run: func() (string, error) {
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
					run: func() (string, error) {
						return execShell("/usr/lib/update-notifier/apt-check 2>&1 || apt list --upgradable 2>/dev/null | head -n 30", 15)
					},
				},
				{
					id: "listening_ports", title: "Lista otwartych portów", description: "ss -tuan / ss -tulnp",
					run: func() (string, error) {
						return execShell("ss -tuan", 5)
					},
				},
				{
					id: "clamav_freshclam", title: "Aktualizuj bazy ClamAV", description: "pkexec freshclam", danger: true,
					run: func() (string, error) {
						return execShell("pkexec freshclam", 60)
					},
				},
				{
					id: "clamav_report", title: "Ostatni raport ClamAV", description: "Ostatnie wpisy z /var/log/clamav",
					run: func() (string, error) {
						return execShell("tail -n 30 /var/log/clamav/*.log 2>/dev/null || echo 'Brak logów ClamAV'", 5)
					},
				},
				{
					id: "lynis_audit", title: "Uruchom audyt Lynis", description: "pkexec lynis audit system --no-colors", danger: true,
					run: func() (string, error) {
						return execShell("pkexec lynis audit system --no-colors | tail -n 45", 90)
					},
				},
			},
		},
	}
}

func computeLeftWidth(termWidth int) int {
	w := termWidth
	if w < 60 {
		w = 80
	}
	lw := w * 42 / 100
	if lw < 36 {
		lw = 36
	}
	if lw > w-34 {
		lw = w - 34
	}
	if lw < 28 {
		lw = 28
	}
	return lw
}

func computeBarWidth(leftWidth int) int {
	barW := leftWidth - 24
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
	cats := buildCategories()
	lw := computeLeftWidth(120)
	return model{
		width:           120,
		height:          32,
		categories:      cats,
		catIdx:          0,
		actIdx:          0,
		setIdx:          0,
		cfg:             cfg,
		cfgPath:         cfgPath,
		liveWidgetText:  buildLiveWidgetText(cfg, computeBarWidth(lw)),
		lastActionTitle: "Brak wykonanej akcji",
		lastActionOut:   "Wybierz kategorię [Tab / ← / →], wybierz akcję [↑ / ↓] i naciśnij [Enter].\nKlawisz [s] przełącza bloki widżetu na żywo (pod menu).\nKlawisze [PgUp / PgDn] przewijają panel wyników ze stałym rozmiarem i bocznym paskiem przewijania.",
		statusMsg:       "Gotowy",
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

func runActionAsync(act actionDef) tea.Cmd {
	return func() tea.Msg {
		out, err := act.run()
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

	// Oblicz pozycję i długość suwaka paska przewijania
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
		// Dopełnienie lub przycięcie wiersza do stałej szerokości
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

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		lw := computeLeftWidth(m.width)
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(lw))

	case tickMsg:
		lw := computeLeftWidth(m.width)
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(lw))
		return m, tickCmd()

	case actionDoneMsg:
		ts := time.Now().Format("15:04:05")
		m.lastActionTitle = fmt.Sprintf("[%s] %s", ts, msg.title)
		m.lastActionOut = msg.output
		m.resultScroll = 0
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Błąd: %v", msg.err)
		} else {
			m.statusMsg = "OK"
		}
		lw := computeLeftWidth(m.width)
		m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(lw))

	case tea.KeyMsg:
		key := msg.String()

		if m.confirmDanger && m.pendingAction != nil {
			switch key {
			case "y", "Y", "enter":
				act := *m.pendingAction
				m.confirmDanger = false
				m.pendingAction = nil
				m.statusMsg = "Wykonywanie: " + act.title + "..."
				return m, runActionAsync(act)
			case "n", "N", "esc", "q":
				m.confirmDanger = false
				m.pendingAction = nil
				m.statusMsg = "Anulowano"
				return m, nil
			}
			return m, nil
		}

		if m.settingsMode {
			switch key {
			case "esc", "s", "q":
				m.settingsMode = false
				saveConfig(m.cfgPath, m.cfg)
				lw := computeLeftWidth(m.width)
				m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(lw))
				m.statusMsg = "Zapisano ustawienia bloków"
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
				lw := computeLeftWidth(m.width)
				m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(lw))
			}
			return m, nil
		}

		switch key {
		case "ctrl+c", "q", "f10":
			saveConfig(m.cfgPath, m.cfg)
			return m, tea.Quit
		case "s":
			m.settingsMode = true
			m.statusMsg = "Ustawienia widżetu: [Spacja/Enter] przełącz blok, [s/Esc] powrót"
		case "pgup":
			if m.resultScroll > 0 {
				m.resultScroll -= 4
				if m.resultScroll < 0 {
					m.resultScroll = 0
				}
			}
		case "pgdown":
			m.resultScroll += 4
		case "tab", "right", "l":
			m.catIdx = (m.catIdx + 1) % len(m.categories)
			m.actIdx = 0
		case "shift+tab", "left", "h":
			m.catIdx = (m.catIdx - 1 + len(m.categories)) % len(m.categories)
			m.actIdx = 0
		case "up", "k":
			if m.actIdx > 0 {
				m.actIdx--
			}
		case "down", "j":
			acts := m.categories[m.catIdx].actions
			if m.actIdx < len(acts)-1 {
				m.actIdx++
			}
		case "enter":
			acts := m.categories[m.catIdx].actions
			if len(acts) > 0 && m.actIdx < len(acts) {
				chosen := acts[m.actIdx]
				if chosen.danger {
					cp := chosen
					m.pendingAction = &cp
					m.confirmDanger = true
					m.statusMsg = "Wymagane potwierdzenie [y/n]"
					return m, nil
				}
				m.statusMsg = "Wykonywanie: " + chosen.title + "..."
				return m, runActionAsync(chosen)
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	w := m.width
	if w < 60 {
		w = 80
	}
	h := m.height
	if h < 18 {
		h = 24
	}

	// 1. Górny pasek menu kategorii (zawsze 1 wiersz)
	var tabs []string
	for i, cat := range m.categories {
		lbl := fmt.Sprintf(" %s ", cat.label)
		if i == m.catIdx {
			tabs = append(tabs, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("6")).
				Render(lbl))
		} else {
			tabs = append(tabs, lipgloss.NewStyle().
				Foreground(lipgloss.Color("7")).
				Background(lipgloss.Color("8")).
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
		Render("ACTION MC  " + strings.Join(tabs, " ") + "  | " + m.statusMsg)

	// Łączna wysokość obszaru roboczego między topBar (1) a bottomBar (1)
	workH := h - 2
	if workH < 10 {
		workH = 10
	}

	leftW := computeLeftWidth(w)
	rightW := w - leftW - 3
	if rightW < 28 {
		rightW = 28
	}

	// Lewa kolumna składa się z 2 pionowych ramek: górna (menu/akcje) + dolna (widżet na żywo)
	// Każda ramka ma 2 wiersze obramowania -> łącznie 4 wiersze ramek
	leftAvailH := workH - 4
	if leftAvailH < 8 {
		leftAvailH = 8
	}
	liveBoxH := leftAvailH * 42 / 100
	if liveBoxH < 6 {
		liveBoxH = 6
	}
	menuBoxH := leftAvailH - liveBoxH
	if menuBoxH < 5 {
		menuBoxH = 5
	}

	// 2a. Lewa góra: akcje / potwierdzenie / ustawienia bloków
	var menuContent string
	if m.confirmDanger && m.pendingAction != nil {
		menuContent = fmt.Sprintf(
			"POTWIERDŹ AKCJĘ\n\nAkcja: %s\nOpis:  %s\n\n[y / Enter] wykonaj\n[n / Esc] anuluj",
			m.pendingAction.title,
			m.pendingAction.description,
		)
	} else if m.settingsMode {
		var rows []string
		rows = append(rows, "BLOKI WIDŻETU ([Spacja] przełącz)")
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
		menuContent = strings.Join(rows, "\n")
	} else {
		cat := m.categories[m.catIdx]
		var lines []string
		lines = append(lines, fmt.Sprintf("KATEGORIA: %s", strings.ToUpper(cat.label)))
		for i, act := range cat.actions {
			prefix := "  "
			tag := ""
			if act.danger {
				tag = " [!]"
			}
			line := fmt.Sprintf("%s%s%s", prefix, act.title, tag)
			if i == m.actIdx {
				line = lipgloss.NewStyle().
					Bold(true).
					Foreground(lipgloss.Color("0")).
					Background(lipgloss.Color("2")).
					Render("▸ " + act.title + tag)
			}
			lines = append(lines, line)
		}
		if len(cat.actions) > 0 && m.actIdx < len(cat.actions) {
			lines = append(lines, "Opis: "+cat.actions[m.actIdx].description)
		}
		menuContent = strings.Join(lines, "\n")
	}

	menuVisible := renderViewportWithScrollbar(menuContent, 0, menuBoxH, leftW-4)
	menuPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Width(leftW).
		MaxWidth(leftW).
		Height(menuBoxH).
		MaxHeight(menuBoxH+2).
		Padding(0, 1).
		Render(menuVisible)

	// 2b. Lewa dół: WIDŻET (NA ŻYWO) przeniesiony pod menu/akcje
	liveVisible := renderViewportWithScrollbar(m.liveWidgetText, 0, liveBoxH-1, leftW-4)
	livePanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("2")).
		Width(leftW).
		MaxWidth(leftW).
		Height(liveBoxH).
		MaxHeight(liveBoxH+2).
		Padding(0, 1).
		Render("WIDŻET (NA ŻYWO)\n" + liveVisible)

	leftColumn := lipgloss.JoinVertical(lipgloss.Left, menuPanel, livePanel)

	// 3. Prawa kolumna: duży panel WYNIK ze zablokowanym rozmiarem i bocznym paskiem przewijania
	resultBoxH := workH - 2
	if resultBoxH < 6 {
		resultBoxH = 6
	}
	// 1 wiersz na nagłówek "WYNIK: ..." + pozostałe wiersze na treść z paskiem przewijania po prawej
	resultRows := resultBoxH - 1
	if resultRows < 2 {
		resultRows = 2
	}
	// Szerokość wewnętrzna: rightW - 2 (padding) - 2 (spacja + znak paska przewijania)
	resultTextCols := rightW - 4
	if resultTextCols < 12 {
		resultTextCols = 12
	}

	resultViewport := renderViewportWithScrollbar(m.lastActionOut, m.resultScroll, resultRows, resultTextCols)
	resultPanel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("5")).
		Width(rightW).
		MaxWidth(rightW).
		Height(resultBoxH).
		MaxHeight(resultBoxH+2).
		Padding(0, 1).
		Render("WYNIK: " + m.lastActionTitle + "\n" + resultViewport)

	mainBody := lipgloss.JoinHorizontal(lipgloss.Top, leftColumn, " ", resultPanel)

	// 4. Dolny pasek skrótów (zawsze 1 wiersz)
	bottomBar := lipgloss.NewStyle().
		Background(lipgloss.Color("7")).
		Foreground(lipgloss.Color("0")).
		Width(w).
		MaxWidth(w).
		Height(1).
		MaxHeight(1).
		Padding(0, 1).
		Render(" Tab/←→: kategoria  ↑↓: akcja  Enter: uruchom  PgUp/PgDn: przewiń wynik  s: bloki  q/F10: wyjście ")

	return topBar + "\n" + mainBody + "\n" + bottomBar
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Błąd: %v\n", err)
		os.Exit(1)
	}
}

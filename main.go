package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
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
	QuotaGiB      float64          `json:"quota_gib"`
	CostPerGiB    float64          `json:"cost_per_gib"`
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
	nmInputNone         nmPopupInputKind = ""
	nmInputCloneName    nmPopupInputKind = "clone"
	nmInputExportPath   nmPopupInputKind = "export"
	nmInputWGPath       nmPopupInputKind = "wg_path"
	nmInputOVPNPath     nmPopupInputKind = "ovpn_path"
	nmInputEthSpec      nmPopupInputKind = "eth_spec"
	nmInputWiFiPriority nmPopupInputKind = "wifi_priority"
	nmInputWiFiBSSID    nmPopupInputKind = "wifi_bssid"
	nmInputWiFiDNS      nmPopupInputKind = "wifi_dns"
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

type cpuSample struct {
	total uint64
	idle  uint64
}

type cpuMetrics struct {
	all   float64
	cores []float64
}

type netByteSample struct {
	rx uint64
	tx uint64
}

type netTrafficState struct {
	prev         map[string]netByteSample
	sessionStart time.Time
	sessionBytes uint64
	dayKey       string
	dayRx        uint64
	dayTx        uint64
	monthKey     string
	monthRx      uint64
	monthTx      uint64
	rxRate       float64
	txRate       float64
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
	clamMenuOpen          bool
	clamMenuIdx           int
	clamFreshclamMenuOpen bool
	clamFreshclamMenuIdx  int
	clamInputKind         clamInputKind
	clamInputBuf          string
	clamPickerOpen        bool
	clamPickerIsDir       bool
	clamPickerDir         string
	clamPickerIdx         int
	clamPickerEntries     []clamPickerEntry
	nmProfilesCache []nmProfile
	editProfKind    profileActionKind
	editProfIdx     int
	cfg             tuiConfig
	cfgPath         string
	prevCPUSamples  map[string]cpuSample
	lastCPUMetrics  cpuMetrics
	netState        netTrafficState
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

func trafficStateFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "action-mc-traffic.json"
	}
	return filepath.Join(home, ".config", "action-mc", "traffic.json")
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
		QuotaGiB:    37.3,
		CostPerGiB:  1.07,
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
		if loaded.QuotaGiB > 0 {
			cfg.QuotaGiB = loaded.QuotaGiB
		}
		if loaded.CostPerGiB > 0 {
			cfg.CostPerGiB = loaded.CostPerGiB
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

type persistedTraffic struct {
	DayKey   string `json:"day_key"`
	DayRx    uint64 `json:"day_rx"`
	DayTx    uint64 `json:"day_tx"`
	MonthKey string `json:"month_key"`
	MonthRx  uint64 `json:"month_rx"`
	MonthTx  uint64 `json:"month_tx"`
}

func readProcNetDev() map[string]netByteSample {
	res := make(map[string]netByteSample)
	raw, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return res
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.Contains(line, ":") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		iface := strings.TrimSpace(parts[0])
		if iface == "" || iface == "lo" {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) < 10 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		res[iface] = netByteSample{rx: rx, tx: tx}
	}
	return res
}

func initNetTrafficState(now time.Time) netTrafficState {
	dayKey := now.Format("2006-01-02")
	monthKey := now.Format("2006-01")
	st := netTrafficState{
		prev:         readProcNetDev(),
		sessionStart: now,
		sessionBytes: 0,
		dayKey:       dayKey,
		monthKey:     monthKey,
	}
	pPath := trafficStateFilePath()
	if data, err := os.ReadFile(pPath); err == nil {
		var saved persistedTraffic
		if json.Unmarshal(data, &saved) == nil {
			if saved.DayKey == dayKey {
				st.dayRx = saved.DayRx
				st.dayTx = saved.DayTx
			}
			if saved.MonthKey == monthKey {
				st.monthRx = saved.MonthRx
				st.monthTx = saved.MonthTx
			}
		}
	}
	return st
}

func saveNetTrafficState(st netTrafficState) {
	pPath := trafficStateFilePath()
	_ = os.MkdirAll(filepath.Dir(pPath), 0o755)
	saved := persistedTraffic{
		DayKey:   st.dayKey,
		DayRx:    st.dayRx,
		DayTx:    st.dayTx,
		MonthKey: st.monthKey,
		MonthRx:  st.monthRx,
		MonthTx:  st.monthTx,
	}
	if data, err := json.MarshalIndent(saved, "", "  "); err == nil {
		_ = os.WriteFile(pPath, data, 0o644)
	}
}

func updateNetTrafficState(st netTrafficState, now time.Time, dtSec float64) netTrafficState {
	curr := readProcNetDev()
	dayKey := now.Format("2006-01-02")
	monthKey := now.Format("2006-01")

	if st.dayKey != dayKey {
		st.dayKey = dayKey
		st.dayRx = 0
		st.dayTx = 0
	}
	if st.monthKey != monthKey {
		st.monthKey = monthKey
		st.monthRx = 0
		st.monthTx = 0
	}

	var dRxTotal, dTxTotal uint64
	for iface, c := range curr {
		p, ok := st.prev[iface]
		if !ok {
			continue
		}
		var dRx, dTx uint64
		if c.rx >= p.rx {
			dRx = c.rx - p.rx
		} else {
			dRx = c.rx
		}
		if c.tx >= p.tx {
			dTx = c.tx - p.tx
		} else {
			dTx = c.tx
		}
		dRxTotal += dRx
		dTxTotal += dTx
	}

	if dtSec > 0 {
		st.rxRate = float64(dRxTotal) / dtSec
		st.txRate = float64(dTxTotal) / dtSec
	} else {
		st.rxRate = 0
		st.txRate = 0
	}

	st.sessionBytes += dRxTotal + dTxTotal
	st.dayRx += dRxTotal
	st.dayTx += dTxTotal
	st.monthRx += dRxTotal
	st.monthTx += dTxTotal
	st.prev = curr

	saveNetTrafficState(st)
	return st
}

func formatBytesRate(bps float64) string {
	if bps < 1024 {
		return fmt.Sprintf("%.0f B/s", bps)
	}
	if bps < 1024*1024 {
		return fmt.Sprintf("%.1f KB/s", bps/1024.0)
	}
	if bps < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB/s", bps/(1024.0*1024.0))
	}
	return fmt.Sprintf("%.2f GB/s", bps/(1024.0*1024.0*1024.0))
}

func formatBytesHuman(b uint64) string {
	f := float64(b)
	const gib = 1024.0 * 1024.0 * 1024.0
	const mib = 1024.0 * 1024.0
	const kib = 1024.0
	if f >= gib {
		return fmt.Sprintf("%.1f GiB", f/gib)
	}
	if f >= mib {
		return fmt.Sprintf("%.2f MB", f/mib)
	}
	if f >= kib {
		return fmt.Sprintf("%.1f KB", f/kib)
	}
	return fmt.Sprintf("%d B", b)
}

func readPyBridgeJSON(filename string) map[string]interface{} {
	res := map[string]interface{}{}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return res
	}
	p := filepath.Join(home, ".config", "vpn-country-indicator", filename)
	data, err := os.ReadFile(p)
	if err != nil {
		return res
	}
	var m map[string]interface{}
	if json.Unmarshal(data, &m) == nil && m != nil {
		return m
	}
	return res
}

func extractHotspotSSIDsFromPyConfig() []string {
	var ssids []string
	add := func(val string) {
		t := strings.TrimSpace(val)
		if t == "" {
			return
		}
		for _, existing := range ssids {
			if existing == t {
				return
			}
		}
		ssids = append(ssids, t)
	}
	for _, fname := range []string{"dashboard_net_cache.json", "config.json"} {
		doc := readPyBridgeJSON(fname)
		if rawList, ok := doc["hotspot_ssids"]; ok {
			switch v := rawList.(type) {
			case []interface{}:
				for _, item := range v {
					if s, ok2 := item.(string); ok2 {
						add(s)
					}
				}
			case string:
				for _, part := range strings.Split(v, ",") {
					add(part)
				}
			}
		}
		if single, ok := doc["hotspot_ssid"].(string); ok {
			add(single)
		}
	}
	return ssids
}

func detectActiveWiFiSSID() string {
	out, err := execShell("nmcli -t -f ACTIVE,SSID dev wifi 2>/dev/null", 2)
	if err == nil && strings.TrimSpace(out) != "" {
		for _, line := range strings.Split(out, "\n") {
			fields := nmSplitTerse(line)
			if len(fields) >= 2 {
				act := strings.ToLower(strings.TrimSpace(fields[0]))
				if (act == "yes" || act == "tak") && strings.TrimSpace(fields[1]) != "" {
					return strings.TrimSpace(fields[1])
				}
			}
		}
	}
	return ""
}

func detectHotspotName() string {
	ssids := extractHotspotSSIDsFromPyConfig()
	activeSSID := detectActiveWiFiSSID()
	if activeSSID != "" {
		for _, s := range ssids {
			if s == activeSSID {
				return fmt.Sprintf("%s (AKTYWNY)", activeSSID)
			}
		}
	}
	if len(ssids) > 0 {
		return strings.Join(ssids, ", ")
	}
	out, err := execShell("nmcli -t -f ACTIVE,SSID,MODE dev wifi 2>/dev/null | grep '^yes:' | head -n 1", 2)
	if err == nil && out != "" {
		fields := nmSplitTerse(out)
		if len(fields) >= 3 && strings.Contains(strings.ToLower(fields[2]), "ap") && fields[1] != "" {
			return fields[1]
		}
	}
	apOut, err2 := execShell("nmcli -t -f NAME,TYPE,DEVICE,STATE connection show --active 2>/dev/null | grep -i 'ap' | head -n 1", 2)
	if err2 == nil && apOut != "" {
		fields := nmSplitTerse(apOut)
		if len(fields) > 0 && fields[0] != "" {
			return fields[0]
		}
	}
	return "brak"
}

func isValidIPAddress(tok string) bool {
	cleaned := strings.Trim(tok, ",;()[]{}:")
	if cleaned == "" {
		return false
	}
	parts := strings.Split(cleaned, ".")
	if len(parts) == 4 {
		for _, p := range parts {
			if len(p) == 0 || len(p) > 3 {
				return false
			}
			v, err := strconv.Atoi(p)
			if err != nil || v < 0 || v > 255 {
				return false
			}
		}
		return true
	}
	if strings.Contains(cleaned, ":") && len(cleaned) >= 3 {
		return true
	}
	return false
}

func detectDNSInfo() string {
	var servers []string
	addServer := func(ip string) {
		t := strings.TrimSpace(strings.Trim(ip, ",;()[]{}:"))
		if !isValidIPAddress(t) {
			return
		}
		for _, s := range servers {
			if s == t {
				return
			}
		}
		servers = append(servers, t)
	}

	for _, pathStr := range []string{"/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"} {
		data, err := os.ReadFile(pathStr)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) >= 2 && fields[0] == "nameserver" {
				addServer(fields[1])
			}
		}
		if len(servers) > 0 {
			break
		}
	}

	if len(servers) == 0 {
		out, err := execShell("resolvectl dns 2>/dev/null | grep -v '^Global:'", 2)
		if err == nil && strings.TrimSpace(out) != "" {
			for _, line := range strings.Split(out, "\n") {
				idx := strings.Index(line, ":")
				if idx < 0 || idx+1 >= len(line) {
					continue
				}
				for _, tok := range strings.Fields(line[idx+1:]) {
					addServer(tok)
				}
			}
		}
	}

	var filtered []string
	for _, s := range servers {
		if s != "127.0.0.53" {
			filtered = append(filtered, s)
		}
	}
	if len(filtered) > 0 {
		servers = filtered
	}

	var profileName string
	for _, fname := range []string{"config.json", "dashboard_net_cache.json"} {
		doc := readPyBridgeJSON(fname)
		for _, k := range []string{"dns_profile", "dns"} {
			if v, ok := doc[k].(string); ok && strings.TrimSpace(v) != "" {
				profileName = strings.TrimSpace(v)
				break
			}
		}
		if profileName != "" {
			break
		}
	}

	srvStr := "brak"
	if len(servers) > 0 {
		limit := len(servers)
		if limit > 3 {
			limit = 3
		}
		srvStr = strings.Join(servers[:limit], ", ")
	}

	if profileName != "" && len(servers) > 0 {
		return fmt.Sprintf("%s (%s)", profileName, srvStr)
	}
	if profileName != "" {
		return profileName
	}
	vpnActive := detectActiveVPNName() != ""
	if vpnActive {
		return fmt.Sprintf("VPN (%s)", srvStr)
	}
	return srvStr
}

func detectUFWProfileAndState(cfg tuiConfig) string {
	enabled := false
	if data, err := os.ReadFile("/etc/ufw/ufw.conf"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			low := strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(low, "enabled=") {
				val := strings.TrimSpace(strings.TrimPrefix(low, "enabled="))
				enabled = (val == "yes" || val == "true" || val == "1")
				break
			}
		}
	}
	stateLbl := "OFF"
	if enabled {
		stateLbl = "ON"
	}

	var profName string
	for _, fname := range []string{"config.json", "dashboard_net_cache.json"} {
		doc := readPyBridgeJSON(fname)
		for _, k := range []string{"ufw_profile", "ufw", "firewall"} {
			if v, ok := doc[k].(string); ok && strings.TrimSpace(v) != "" {
				profName = strings.TrimSpace(v)
				break
			}
		}
		if profName != "" {
			break
		}
	}

	if profName == "" {
		inc := ""
		outp := ""
		verbose, err := execShell("LC_ALL=C ufw status verbose 2>/dev/null | grep -i '^Default:' | head -n 1", 2)
		if err == nil && verbose != "" {
			low := strings.ToLower(verbose)
			if strings.Contains(low, "deny (incoming)") {
				inc = "deny"
			} else if strings.Contains(low, "allow (incoming)") {
				inc = "allow"
			} else if strings.Contains(low, "reject (incoming)") {
				inc = "reject"
			}
			if strings.Contains(low, "allow (outgoing)") {
				outp = "allow"
			} else if strings.Contains(low, "deny (outgoing)") {
				outp = "deny"
			} else if strings.Contains(low, "reject (outgoing)") {
				outp = "reject"
			}
		}
		profName = "Domyślny"
		if inc != "" && outp != "" {
			for _, p := range cfg.UFWProfiles {
				if strings.EqualFold(p.Incoming, inc) && strings.EqualFold(p.Outgoing, outp) {
					profName = p.Name
					break
				}
			}
			if profName == "Domyślny" {
				profName = inc + "/" + outp
			}
		}
	}

	return fmt.Sprintf("%s (%s)", profName, stateLbl)
}

func detectActiveVPNName() string {
	out, err := execShell("nmcli -t -f NAME,TYPE connection show --active 2>/dev/null", 2)
	if err != nil || strings.TrimSpace(out) == "" {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		fields := nmSplitTerse(line)
		if len(fields) >= 2 && (fields[1] == "vpn" || fields[1] == "wireguard") && fields[0] != "" {
			return fields[0]
		}
	}
	return ""
}

func detectKillSwitchUFWState() string {
	for _, fname := range []string{"config.json", "dashboard_net_cache.json"} {
		doc := readPyBridgeJSON(fname)
		if rawVal, ok := doc["vpn_killswitch_enabled"]; ok {
			if b, isBool := rawVal.(bool); isBool {
				if b {
					return "ENABLED"
				}
				return "DISABLED"
			}
		}
	}
	out, err := execShell("LC_ALL=C ufw status 2>/dev/null", 2)
	if err != nil || strings.TrimSpace(out) == "" {
		return "DISABLED"
	}
	if strings.Contains(out, "wg-killswitch-tunnel") || strings.Contains(out, "wg-killswitch-endpoint") {
		return "ENABLED"
	}
	return "DISABLED"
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

func readAllCPUSamples() map[string]cpuSample {
	samples := make(map[string]cpuSample)
	raw, err := os.ReadFile("/proc/stat")
	if err != nil {
		return samples
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		name := fields[0] // "cpu", "cpu0", "cpu1", ...
		var total, idle uint64
		for i, f := range fields[1:] {
			v, _ := strconv.ParseUint(f, 10, 64)
			total += v
			if i == 3 || i == 4 { // idle + iowait
				idle += v
			}
		}
		samples[name] = cpuSample{total: total, idle: idle}
	}
	return samples
}

func computeCPUMetrics(prev, curr map[string]cpuSample) cpuMetrics {
	calcPct := func(p, c cpuSample) float64 {
		dt := float64(c.total - p.total)
		di := float64(c.idle - p.idle)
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

	var res cpuMetrics
	if cAll, ok := curr["cpu"]; ok {
		if pAll, ok2 := prev["cpu"]; ok2 {
			res.all = calcPct(pAll, cAll)
		}
	}

	for i := 0; ; i++ {
		key := fmt.Sprintf("cpu%d", i)
		cCore, ok := curr[key]
		if !ok {
			break
		}
		pct := 0.0
		if pCore, ok2 := prev[key]; ok2 {
			pct = calcPct(pCore, cCore)
		}
		res.cores = append(res.cores, pct)
	}
	return res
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
		Render(fmt.Sprintf("%5.1f%% ", pct))

	return pctText + "[" + barFilled + barEmpty + "]"
}

func colorizeLabel(text string, col lipgloss.Color, bold bool) string {
	st := lipgloss.NewStyle().Foreground(col)
	if bold {
		st = st.Bold(true)
	}
	return st.Render(text)
}

func buildLiveWidgetText(cfg tuiConfig, barWidth int, cpuM cpuMetrics, netSt netTrafficState, now time.Time) string {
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
			var cpuLines []string
			allLine := colorizeLabel("ALL    ", lipgloss.Color("3"), true) +
				renderASCIIBar(cpuM.all, barWidth)
			cpuLines = append(cpuLines, allLine)

			for i, corePct := range cpuM.cores {
				lbl := fmt.Sprintf("CPU%-4d", i)
				coreLine := colorizeLabel(lbl, lipgloss.Color("6"), true) +
					renderASCIIBar(corePct, barWidth)
				cpuLines = append(cpuLines, coreLine)
			}
			sections = append(sections, strings.Join(cpuLines, "\n"))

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
			const gib = 1024.0 * 1024.0 * 1024.0
			monthTotal := netSt.monthRx + netSt.monthTx
			monthGiB := float64(monthTotal) / gib
			quotaPct := 0.0
			if cfg.QuotaGiB > 0 {
				quotaPct = (monthGiB / cfg.QuotaGiB) * 100.0
			}
			hotspot := detectHotspotName()
			dnsInfo := detectDNSInfo()
			ufwInfo := detectUFWProfileAndState(cfg)
			vpnName := detectActiveVPNName()
			if vpnName == "" {
				vpnName = "brak"
			}
			ksState := detectKillSwitchUFWState()

			var netLines []string
			netLines = append(netLines, colorizeLabel("Network — Traffic & Usage", lipgloss.Color("3"), true))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Traffic: ↓ %s | ↑ %s", formatBytesRate(netSt.rxRate), formatBytesRate(netSt.txRate)), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Session: %s (%s)", formatBytesHuman(netSt.sessionBytes), netSt.sessionStart.Format("2006-01-02 15:04:05")), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Time: %s", now.Format("2006-01-02 15:04:05")), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Day: %s (↓%s ↑%s)", formatBytesHuman(netSt.dayRx+netSt.dayTx), formatBytesHuman(netSt.dayRx), formatBytesHuman(netSt.dayTx)), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Month: %.1f GiB (↓%.1f GiB ↑%.1f GiB)", monthGiB, float64(netSt.monthRx)/gib, float64(netSt.monthTx)/gib), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Monthly quota: %.1f GiB/%.1f GiB (%.0f%%)", monthGiB, cfg.QuotaGiB, quotaPct), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Hotspot: %s", hotspot), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("DNS: %s", dnsInfo), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("UFW: %s", ufwInfo), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("VPN: %s", vpnName), lipgloss.Color("4"), false))
			netLines = append(netLines, colorizeLabel(fmt.Sprintf("Kill switch (UFW): %s", ksState), lipgloss.Color("4"), false))

			sections = append(sections, strings.Join(netLines, "\n"))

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

func inspectActiveWiFiParams() (string, error) {
	devOut, err := execShell("nmcli -t -f DEVICE,TYPE,STATE device 2>/dev/null", 8)
	if err != nil && strings.TrimSpace(devOut) == "" {
		return "Nie znaleziono aktywnego połączenia Wi-Fi.", fmt.Errorf("brak połączenia Wi-Fi")
	}

	var iface string
	for _, line := range strings.Split(devOut, "\n") {
		parts := strings.Split(line, ":")
		if len(parts) >= 3 && strings.TrimSpace(parts[1]) == "wifi" && strings.Contains(parts[2], "connected") {
			iface = strings.TrimSpace(parts[0])
			break
		}
	}
	if iface == "" {
		return "Nie znaleziono aktywnego połączenia Wi-Fi.", fmt.Errorf("brak aktywnego interfejsu Wi-Fi")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Interfejs: %s\n", iface)

	profCmd := fmt.Sprintf("nmcli -g GENERAL.CONNECTION device show %s 2>/dev/null", iface)
	profOut, _ := execShell(profCmd, 8)
	profile := strings.TrimSpace(profOut)
	if profile != "" {
		fmt.Fprintf(&b, "Profil połączenia: %s\n", profile)
		secCmd := fmt.Sprintf("nmcli -g 802-11-wireless-security.key-mgmt connection show %q 2>/dev/null", profile)
		secOut, _ := execShell(secCmd, 8)
		secVal := strings.TrimSpace(secOut)
		if secVal == "" {
			secVal = "brak danych"
		}
		fmt.Fprintf(&b, "Zabezpieczenie profilu: %s\n", secVal)
	} else {
		b.WriteString("Profil połączenia: nie udało się odczytać\n")
	}

	linkCmd := fmt.Sprintf("iw dev %s link 2>/dev/null", iface)
	linkOut, linkErr := execShell(linkCmd, 8)
	if linkErr != nil && strings.TrimSpace(linkOut) == "" {
		b.WriteString("\nNie udało się odczytać danych z iw.\n")
		return strings.TrimSpace(b.String()), nil
	}

	b.WriteString("\nParametry Wi-Fi:\n")
	var freqVal int
	for _, line := range strings.Split(linkOut, "\n") {
		trimmed := strings.TrimSpace(line)
		low := strings.ToLower(trimmed)
		if strings.Contains(low, "ssid:") || strings.Contains(low, "freq:") || strings.Contains(low, "signal:") || strings.Contains(low, "tx bitrate:") {
			fmt.Fprintf(&b, "  %s\n", trimmed)
		}
		if strings.Contains(low, "freq:") {
			for _, tok := range strings.Fields(trimmed) {
				numStr := strings.TrimRight(tok, ".,")
				if v, pErr := strconv.Atoi(numStr); pErr == nil && v > 0 {
					freqVal = v
					break
				}
			}
		}
	}

	if freqVal > 0 {
		switch {
		case freqVal >= 2400 && freqVal < 2500:
			b.WriteString("  Pasmo: 2,4 GHz\n")
		case freqVal >= 5000 && freqVal < 5900:
			b.WriteString("  Pasmo: 5 GHz\n")
		default:
			b.WriteString("  Pasmo: inne lub nieustalone\n")
		}
	}

	return strings.TrimSpace(b.String()), nil
}

func readSysDMIVal(name string) string {
	p := filepath.Join("/sys/devices/virtual/dmi/id", name)
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func inspectMotherboardAndBIOS() (string, error) {
	var b strings.Builder
	fields := []struct {
		label string
		dmi   string
	}{
		{"Producent sprzętu", "sys_vendor"},
		{"Model / Produkt", "product_name"},
		{"Wersja produktu", "product_version"},
		{"Płyta główna (producent)", "board_vendor"},
		{"Płyta główna (model)", "board_name"},
		{"Płyta główna (wersja)", "board_version"},
		{"BIOS / Firmware (producent)", "bios_vendor"},
		{"BIOS / Firmware (wersja)", "bios_version"},
		{"BIOS / Firmware (data)", "bios_date"},
		{"Obudowa (typ)", "chassis_type"},
	}

	b.WriteString("=== Płyta główna i BIOS / UEFI ===\n")
	foundAny := false
	for _, f := range fields {
		v := readSysDMIVal(f.dmi)
		if v != "" {
			foundAny = true
			fmt.Fprintf(&b, "%-28s %s\n", f.label+":", v)
		}
	}
	if !foundAny {
		dmiOut, _ := execShell("pkexec dmidecode -t baseboard,bios 2>/dev/null || dmidecode -t baseboard,bios 2>/dev/null || true", 10)
		if strings.TrimSpace(dmiOut) != "" {
			b.WriteString(dmiOut + "\n")
		} else {
			b.WriteString("Brak odczytu danych DMI/SMBIOS w /sys oraz dmidecode.\n")
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func inspectSensorsAndThermals() (string, error) {
	var b strings.Builder
	b.WriteString("=== Czujniki i temperatury ===\n")

	if hasBin("sensors") {
		sOut, err := execShell("sensors 2>/dev/null", 6)
		if strings.TrimSpace(sOut) != "" {
			b.WriteString(sOut + "\n")
			if err == nil {
				return strings.TrimSpace(b.String()), nil
			}
		}
	}

	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	if len(zones) == 0 {
		return "Brak narzędzia 'sensors' oraz stref termicznych w /sys/class/thermal.", nil
	}
	for _, z := range zones {
		tTypeBytes, _ := os.ReadFile(filepath.Join(z, "type"))
		tempBytes, _ := os.ReadFile(filepath.Join(z, "temp"))
		tType := strings.TrimSpace(string(tTypeBytes))
		if tType == "" {
			tType = filepath.Base(z)
		}
		rawTemp := strings.TrimSpace(string(tempBytes))
		if milli, err := strconv.ParseFloat(rawTemp, 64); err == nil {
			fmt.Fprintf(&b, "%-24s %.1f °C\n", tType+":", milli/1000.0)
		} else if rawTemp != "" {
			fmt.Fprintf(&b, "%-24s %s\n", tType+":", rawTemp)
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func inspectPCIHardware() (string, error) {
	if hasBin("lspci") {
		out, err := execShell("lspci -nnk 2>/dev/null | grep -E '^[0-9a-fA-F]{2}:|Kernel driver in use:|Kernel modules:' | head -n 90", 8)
		if strings.TrimSpace(out) != "" {
			return "=== Urządzenia PCI / GPU / Sterowniki ===\n" + out, err
		}
	}
	return execShell("ls -la /sys/bus/pci/devices 2>/dev/null || echo 'Brak narzędzia lspci'", 5)
}

func inspectUSBHardware() (string, error) {
	if hasBin("lsusb") {
		out, err := execShell("lsusb -t 2>/dev/null; echo '---'; lsusb 2>/dev/null", 6)
		if strings.TrimSpace(out) != "" {
			return "=== Urządzenia USB ===\n" + out, err
		}
	}
	return execShell(`for d in /sys/bus/usb/devices/*; do [ -f "$d/product" ] && echo "$(basename "$d"): $(cat "$d/manufacturer" 2>/dev/null) $(cat "$d/product")"; done`, 5)
}

func inspectStorageAndPartitions() (string, error) {
	out, err := execShell("lsblk -o NAME,TYPE,SIZE,FSTYPE,MOUNTPOINT,MODEL 2>/dev/null || df -h", 6)
	if strings.TrimSpace(out) == "" {
		return "Brak danych o dyskach.", err
	}
	return "=== Dyski blokowe i partycje ===\n" + out, err
}

func generateHardwareReport() (string, error) {
	now := time.Now()
	cfgDir := filepath.Dir(configFilePath())
	_ = os.MkdirAll(cfgDir, 0o755)
	reportPath := filepath.Join(cfgDir, fmt.Sprintf("hw-report-%s.txt", now.Format("20060102-150405")))

	var rep strings.Builder
	fmt.Fprintf(&rep, "RAPORT SPRZĘTOWY (HARDINFO / ACTION-MC)\n")
	fmt.Fprintf(&rep, "Data wygenerowania: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&rep, "============================================================\n\n")

	sections := []struct {
		title string
		fn    func() (string, error)
	}{
		{"SYSTEM I JĄDRO", func() (string, error) {
			return execShell("hostnamectl 2>/dev/null || uname -a; echo '---'; uptime", 5)
		}},
		{"PŁYTA GŁÓWNA I BIOS", inspectMotherboardAndBIOS},
		{"PROCESOR (CPU)", func() (string, error) {
			return execShell(`lscpu | grep -E 'Model name|Architecture|CPU\(s\)|Thread|Core|Socket|MHz|cache' || head -n 30 /proc/cpuinfo`, 5)
		}},
		{"PAMIĘĆ RAM I SWAP", func() (string, error) {
			return execShell("free -h; echo '---'; cat /proc/swaps", 5)
		}},
		{"CZUJNIKI I TEMPERATURY", inspectSensorsAndThermals},
		{"SPRZĘT PCI / GPU", inspectPCIHardware},
		{"URZĄDZENIA USB", inspectUSBHardware},
		{"DYSKI I PARTYCJE", inspectStorageAndPartitions},
	}

	for _, s := range sections {
		out, err := s.fn()
		fmt.Fprintf(&rep, "[%s]\n", s.title)
		if strings.TrimSpace(out) != "" {
			rep.WriteString(out + "\n")
		}
		if err != nil {
			fmt.Fprintf(&rep, "(uwaga: %v)\n", err)
		}
		rep.WriteString("\n------------------------------------------------------------\n\n")
	}

	content := strings.TrimSpace(rep.String()) + "\n"
	if wErr := os.WriteFile(reportPath, []byte(content), 0o644); wErr != nil {
		return content, fmt.Errorf("nie udało się zapisać raportu %s: %w", reportPath, wErr)
	}

	return fmt.Sprintf("Zapisano raport sprzętowy do pliku:\n%s\n\n%s", reportPath, content), nil
}

func buildMenus(cfg tuiConfig) []menuCategory {
	var sysActions = []actionDef{
		{
			id: "hw_mb_bios", title: "Płyta główna i BIOS", description: "Producent, model płyty/sprzętu oraz wersja/data BIOS/UEFI",
			run: func(_ *model) (string, error) {
				return inspectMotherboardAndBIOS()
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
			id: "hw_storage", title: "Dyski i partycje", description: "Nośniki, rozmiary, systemy plików, montowania i modele (lsblk)",
			run: func(_ *model) (string, error) {
				return inspectStorageAndPartitions()
			},
		},
		{
			id: "hw_pci", title: "Sprzęt PCI / GPU", description: "Urządzenia PCI/GPU i przypisane sterowniki jądra (lspci)",
			run: func(_ *model) (string, error) {
				return inspectPCIHardware()
			},
		},
		{
			id: "hw_usb", title: "Urządzenia USB", description: "Drzewo i lista podłączonych urządzeń USB (lsusb)",
			run: func(_ *model) (string, error) {
				return inspectUSBHardware()
			},
		},
		{
			id: "hw_sensors", title: "Temperatury i czujniki", description: "Odczyt z sensors lub stref termicznych /sys/class/thermal",
			run: func(_ *model) (string, error) {
				return inspectSensorsAndThermals()
			},
		},
		{
			id: "hw_report", title: "Generuj raport hardware (.txt)", description: "Zapisuje pełny raport sprzętowy do pliku i pokazuje podgląd",
			run: func(_ *model) (string, error) {
				return generateHardwareReport()
			},
		},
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
			id: "top_procs", title: "Top procesy (CPU/RAM)", description: "Najbardziej obciążające procesy",
			run: func(_ *model) (string, error) {
				return execShell("ps -eo pid,ppid,pcpu,pmem,comm --sort=-pcpu | head -n 18", 5)
			},
		},
		{
			id: "flush_swap", title: "Zwolnij SWAP", description: "pkexec swapoff -a && swapon -a", danger: true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec sh -c 'swapoff -a && swapon -a'", 30)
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
			id: "wifi_params", title: "Parametry połączenia Wi-Fi", description: "Interfejs, profil NM, zabezpieczenia, pasmo (2,4/5 GHz) i link iw",
			run: func(_ *model) (string, error) {
				return inspectActiveWiFiParams()
			},
		},
		{
			id: "open_nm_profiles", title: "Profile połączeń ▸", description: "Lista profili NM w popup: aktywuj/wyłącz, autoconnect, backup, przywróć, skasuj",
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
			id: "check_updates", title: "Sprawdź dostępne aktualizacje", description: "Podsumowanie + oprogramowanie i biblioteki (APT, Snap, Flatpak)",
			run: func(_ *model) (string, error) {
				type pkgItem struct {
					src  string
					kind string
					name string
					ver  string
					upd  string
				}

				aptUp := map[string]string{}
				if hasBin("apt-get") {
					sim, _ := execShell("LC_ALL=C apt-get -s dist-upgrade 2>/dev/null || LC_ALL=C apt-get -s upgrade 2>/dev/null", 25)
					rePair := regexp.MustCompile(`\(([^\s)]+)\s+([^\s)]+)`)
					reBrack := regexp.MustCompile(`\[([^\]]+)\]`)
					for _, line := range strings.Split(sim, "\n") {
						if strings.HasPrefix(line, "Inst ") {
							parts := strings.Fields(line)
							if len(parts) >= 3 {
								pkg := parts[1]
								if m := rePair.FindStringSubmatch(line); m != nil {
									aptUp[pkg] = m[1] + " -> " + m[2]
								} else if vm := reBrack.FindStringSubmatch(line); vm != nil {
									aptUp[pkg] = vm[1]
								} else {
									aptUp[pkg] = "update"
								}
							}
						}
					}
				}

				var allItems []pkgItem

				if hasBin("dpkg-query") {
					dq, _ := execShell("dpkg-query -W -f=\x27${Package}\t${Version}\t${Section}\n\x27 2>/dev/null", 15)
					for _, line := range strings.Split(dq, "\n") {
						if strings.TrimSpace(line) == "" {
							continue
						}
						cols := strings.Split(line, "\t")
						if len(cols) >= 2 {
							name := strings.TrimSpace(cols[0])
							ver := strings.TrimSpace(cols[1])
							sec := ""
							if len(cols) >= 3 {
								sec = strings.TrimSpace(cols[2])
							}
							isLib := strings.HasPrefix(name, "lib") || strings.Contains(sec, "libs") || strings.Contains(sec, "devel")
							kind := "APP"
							if isLib {
								kind = "LIB"
							}
							allItems = append(allItems, pkgItem{
								src:  "APT",
								kind: kind,
								name: name,
								ver:  ver,
								upd:  aptUp[name],
							})
						}
					}
				}

				snapUp := map[string]string{}
				if hasBin("snap") {
					sRef, _ := execShell("LC_ALL=C snap refresh --list 2>/dev/null || true", 20)
					refLines := strings.Split(sRef, "\n")
					if len(refLines) > 1 {
						for _, line := range refLines[1:] {
							cols := strings.Fields(line)
							if len(cols) >= 2 {
								snapUp[cols[0]] = "-> " + cols[1]
							}
						}
					}
					sList, _ := execShell("LC_ALL=C snap list 2>/dev/null || true", 15)
					listLines := strings.Split(sList, "\n")
					if len(listLines) > 1 {
						libKeys := []string{"mesa", "ffmpeg", "gtk", "qt", "core", "gnome-", "kde-", "kf5", "kf6"}
						for _, line := range listLines[1:] {
							cols := strings.Fields(line)
							if len(cols) >= 2 {
								name, ver := cols[0], cols[1]
								low := strings.ToLower(name)
								isLib := false
								for _, k := range libKeys {
									if strings.Contains(low, k) {
										isLib = true
										break
									}
								}
								kind := "APP"
								if isLib {
									kind = "LIB"
								}
								allItems = append(allItems, pkgItem{
									src:  "SNAP",
									kind: kind,
									name: name,
									ver:  ver,
									upd:  snapUp[name],
								})
							}
						}
					}
				}

				fpUp := map[string]string{}
				if hasBin("flatpak") {
					fRef, _ := execShell("LC_ALL=C flatpak remote-ls --updates --columns=application,version 2>/dev/null || true", 20)
					for _, line := range strings.Split(fRef, "\n") {
						cols := strings.Split(line, "\t")
						if len(cols) > 0 && strings.TrimSpace(cols[0]) != "" {
							appID := strings.TrimSpace(cols[0])
							nver := "update"
							if len(cols) > 1 && strings.TrimSpace(cols[1]) != "" {
								nver = strings.TrimSpace(cols[1])
							}
							fpUp[appID] = "-> " + nver
						}
					}
					fList, _ := execShell("LC_ALL=C flatpak list --columns=name,application,version 2>/dev/null || true", 15)
					libKeys := []string{"platform", "sdk", "mesa", "ffmpeg", "codec", "gl", "vulkan", "freedesktop", "gnome", "kde"}
					for _, line := range strings.Split(fList, "\n") {
						if strings.TrimSpace(line) == "" {
							continue
						}
						cols := strings.Split(line, "\t")
						if len(cols) >= 2 {
							name := strings.TrimSpace(cols[0])
							appID := strings.TrimSpace(cols[1])
							ver := "-"
							if len(cols) >= 3 && strings.TrimSpace(cols[2]) != "" {
								ver = strings.TrimSpace(cols[2])
							}
							lowID := strings.ToLower(appID)
							isLib := false
							for _, k := range libKeys {
								if strings.Contains(lowID, k) {
									isLib = true
									break
								}
							}
							kind := "APP"
							if isLib {
								kind = "LIB"
							}
							upd := fpUp[appID]
							if upd == "" {
								upd = fpUp[name]
							}
							disp := name
							if appID != "" && appID != name {
								disp = name + " (" + appID + ")"
							}
							allItems = append(allItems, pkgItem{
								src:  "FLATPAK",
								kind: kind,
								name: disp,
								ver:  ver,
								upd:  upd,
							})
						}
					}
				}

				totAptUpd := len(aptUp)
				totSnapUpd := len(snapUp)
				totFpUpd := len(fpUp)
				totUpd := totAptUpd + totSnapUpd + totFpUpd
				libUpd := 0
				appUpd := 0
				for _, it := range allItems {
					if it.upd != "" {
						if it.kind == "LIB" {
							libUpd++
						} else {
							appUpd++
						}
					}
				}

				sort.SliceStable(allItems, func(i, j int) bool {
					iHas := allItems[i].upd != ""
					jHas := allItems[j].upd != ""
					if iHas != jHas {
						return iHas
					}
					ni := strings.ToLower(allItems[i].name)
					nj := strings.ToLower(allItems[j].name)
					if ni != nj {
						return ni < nj
					}
					return allItems[i].src < allItems[j].src
				})

				var sb strings.Builder
				fmt.Fprintf(&sb, "PODSUMOWANIE: Aktualizacje razem=%d (APT=%d, SNAP=%d, FLATPAK=%d) | Zainstalowane razem=%d (APP/LIB aktualizacje: APP=%d, LIB=%d)\n",
					totUpd, totAptUpd, totSnapUpd, totFpUpd, len(allItems), appUpd, libUpd)
				fmt.Fprintf(&sb, "%-7s | %-3s | %-36s | %-20s | %s\n", "ZRODLO", "TYP", "PAKIET", "WERSJA", "AKTUALIZACJA")
				sb.WriteString(strings.Repeat("-", 92) + "\n")
				for _, it := range allItems {
					updTxt := it.upd
					if updTxt == "" {
						updTxt = "-"
					}
					fmt.Fprintf(&sb, "%-7s | %-3s | %-36s | %-20s | %s\n", it.src, it.kind, it.name, it.ver, updTxt)
				}
				return sb.String(), nil
			},
		},
		{
			id: "listening_ports", title: "Lista otwartych portów", description: "ss -tuan / ss -tulnp",
			run: func(_ *model) (string, error) {
				return execShell("ss -tuan", 5)
			},
		},
		{
			id: "open_clamav_menu", title: "ClamAV ▸", description: "Podmenu: harmonogram, diagnostyka, logi, freshclam i skan /home/internet",
			run: func(m *model) (string, error) {
				m.clamMenuOpen = true
				m.clamMenuIdx = 0
				m.promptMsg = "ClamAV: [↑/↓] wybierz akcję, [Enter] uruchom, [Esc] zamknij"
				return "Otwarto podmenu ClamAV.", nil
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

	activeWiFiTarget := func() (string, error) {
		return nmActiveWiFiProfileName()
	}

	var wifiActions = []actionDef{
		{
			id: "wifi_params", title: "Parametry połączenia Wi-Fi", description: "Interfejs, profil NM, zabezpieczenia, pasmo (2,4/5 GHz) i link iw",
			run: func(_ *model) (string, error) {
				return inspectActiveWiFiParams()
			},
		},
		{
			id: "wifi_radio_on", title: "Radio Wi-Fi: włącz", description: "nmcli radio wifi on",
			run: func(_ *model) (string, error) {
				return nmSetWiFiRadio(true)
			},
		},
		{
			id: "wifi_radio_off", title: "Radio Wi-Fi: wyłącz", description: "nmcli radio wifi off", danger: true,
			run: func(_ *model) (string, error) {
				return nmSetWiFiRadio(false)
			},
		},
		{
			id: "wifi_radio_restart", title: "Radio Wi-Fi: restart", description: "Wyłącza i ponownie włącza radio Wi-Fi", danger: true,
			run: func(_ *model) (string, error) {
				return nmRestartWiFi()
			},
		},
		{
			id: "wifi_powersave_status", title: "Power Save: diagnostyka", description: "Konfiguracja NM, profile Wi-Fi oraz bieżący stan iw",
			run: func(_ *model) (string, error) {
				return nmInspectWiFiPowerSave()
			},
		},
		{
			id: "wifi_powersave_on", title: "Power Save: włącz (3)", description: "Ustawia wifi.powersave=3, restartuje NM i włącza power_save w iw", danger: true,
			run: func(_ *model) (string, error) {
				return nmSetWiFiPowerSave(true)
			},
		},
		{
			id: "wifi_powersave_off", title: "Power Save: wyłącz (2)", description: "Ustawia wifi.powersave=2, restartuje NM i wyłącza power_save w iw", danger: true,
			run: func(_ *model) (string, error) {
				return nmSetWiFiPowerSave(false)
			},
		},
		{
			id: "wifi_sec_wpa3", title: "Zabezpieczenia: przełącz na WPA3 (sae)", description: "Ustawia 802-11-wireless-security.key-mgmt=sae dla aktywnego profilu", danger: true,
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiSecurityMode(p, true)
			},
		},
		{
			id: "wifi_sec_wpa2", title: "Zabezpieczenia: przełącz na WPA2 (wpa-psk)", description: "Ustawia 802-11-wireless-security.key-mgmt=wpa-psk dla aktywnego profilu", danger: true,
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiSecurityMode(p, false)
			},
		},
		{
			id: "wifi_band_5", title: "Pasmo: wymuś 5 GHz (a)", description: "802-11-wireless.band = a dla aktywnego profilu Wi-Fi",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiBand(p, "a")
			},
		},
		{
			id: "wifi_band_24", title: "Pasmo: wymuś 2,4 GHz (bg)", description: "802-11-wireless.band = bg dla aktywnego profilu Wi-Fi",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiBand(p, "bg")
			},
		},
		{
			id: "wifi_band_auto", title: "Pasmo: Auto", description: "Czyści 802-11-wireless.band (wybór automatyczny)",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiBand(p, "")
			},
		},
		{
			id: "wifi_prio_prompt", title: "Priorytet autoconnect (liczba)...", description: "connection.autoconnect-priority (np. 10 = wyższy, 0 = domyślny)",
			run: func(m *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				m.nmInputKind = nmInputWiFiPriority
				m.nmInputBuf = "10"
				m.nmTargetName = p
				m.promptMsg = "Priorytet autoconnect dla " + p + " (Enter = zapisz, Esc = anuluj)"
				return "Wpisz priorytet w dolnym pasku.", nil
			},
		},
		{
			id: "wifi_mac_perm", title: "MAC: permanent (stały sprzętowy)", description: "802-11-wireless.cloned-mac-address = permanent",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiClonedMAC(p, "permanent")
			},
		},
		{
			id: "wifi_mac_random", title: "MAC: random (losowy przy każdym poł.)", description: "802-11-wireless.cloned-mac-address = random",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiClonedMAC(p, "random")
			},
		},
		{
			id: "wifi_mac_stable", title: "MAC: stable (stały per sieć)", description: "802-11-wireless.cloned-mac-address = stable",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiClonedMAC(p, "stable")
			},
		},
		{
			id: "wifi_metered_yes", title: "Limitowanie (metered): yes", description: "Oznacza sieć jako limitowaną (np. hotspot)",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiMetered(p, "yes")
			},
		},
		{
			id: "wifi_metered_no", title: "Limitowanie (metered): no", description: "Oznacza sieć jako nielimitowaną",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiMetered(p, "no")
			},
		},
		{
			id: "wifi_metered_unknown", title: "Limitowanie (metered): unknown", description: "Ustawia connection.metered = unknown",
			run: func(_ *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				return nmSetWiFiMetered(p, "unknown")
			},
		},
		{
			id: "wifi_bssid_prompt", title: "Przypięcie do BSSID (AP)...", description: "802-11-wireless.bssid (puste = usuń przypięcie)",
			run: func(m *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				m.nmInputKind = nmInputWiFiBSSID
				m.nmInputBuf = ""
				m.nmTargetName = p
				m.promptMsg = "BSSID dla " + p + " (np. AA:BB:CC:DD:EE:FF, Enter = usuń): "
				return "Wpisz BSSID w dolnym pasku.", nil
			},
		},
		{
			id: "wifi_dns_prompt", title: "Ręczny DNS per profil...", description: "ipv4.dns + ipv4.ignore-auto-dns=yes (puste = Auto)",
			run: func(m *model) (string, error) {
				p, err := activeWiFiTarget()
				if err != nil {
					return "", err
				}
				m.nmInputKind = nmInputWiFiDNS
				m.nmInputBuf = ""
				m.nmTargetName = p
				m.promptMsg = "DNS dla " + p + " (np. 1.1.1.1 1.0.0.1, Enter = Auto): "
				return "Wpisz DNS w dolnym pasku.", nil
			},
		},
	}

	return []menuCategory{
		{id: "system", label: "System", actions: sysActions},
		{id: "net", label: "Sieć", actions: netActions},
		{id: "wifi", label: "Wi-Fi", actions: wifiActions},
		{id: "security", label: "Bezpieczeństwo", actions: secActions},
		{id: "options", label: "Opcje", actions: optActions},
	}
}

const fixedBarWidth = 14

func computeBarWidth(paneWidth int) int {
	_ = paneWidth
	return fixedBarWidth
}

func initialModel() model {
	cfgPath := configFilePath()
	cfg := loadConfig(cfgPath)
	saveConfig(cfgPath, cfg)
	menus := buildMenus(cfg)
	paneW := 56

	now := time.Now()
	netSt := initNetTrafficState(now)

	prevCPU := readAllCPUSamples()
	time.Sleep(80 * time.Millisecond)
	currCPU := readAllCPUSamples()
	cpuM := computeCPUMetrics(prevCPU, currCPU)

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
		prevCPUSamples:  currCPU,
		lastCPUMetrics:  cpuM,
		netState:        netSt,
		liveWidgetText:  buildLiveWidgetText(cfg, computeBarWidth(paneW), cpuM, netSt, now),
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

type ansiToken struct {
	seq  string
	rune rune
	isES bool
}

func tokenizeANSI(s string) []ansiToken {
	var tokens []ansiToken
	inESC := false
	var escBuf strings.Builder
	for i := 0; i < len(s); {
		if inESC {
			b := s[i]
			escBuf.WriteByte(b)
			i++
			if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
				tokens = append(tokens, ansiToken{seq: escBuf.String(), isES: true})
				escBuf.Reset()
				inESC = false
			}
			continue
		}
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			inESC = true
			escBuf.Reset()
			escBuf.WriteString("\x1b[")
			i += 2
			continue
		}
		runes := []rune(s[i:])
		if len(runes) == 0 {
			break
		}
		r := runes[0]
		tokens = append(tokens, ansiToken{rune: r, isES: false})
		i += len(string(r))
	}
	if inESC && escBuf.Len() > 0 {
		tokens = append(tokens, ansiToken{seq: escBuf.String(), isES: true})
	}
	return tokens
}

func renderTokensSlice(tokens []ansiToken, startVis int, maxVis int) (string, int) {
	var out strings.Builder
	visIdx := 0
	emittedVis := 0
	activeSeqs := ""
	for _, tok := range tokens {
		if tok.isES {
			if visIdx < startVis {
				if tok.seq == "\x1b[0m" || tok.seq == "\x1b[m" {
					activeSeqs = ""
				} else {
					activeSeqs += tok.seq
				}
			} else if emittedVis < maxVis {
				out.WriteString(tok.seq)
			}
			continue
		}
		if visIdx >= startVis && emittedVis < maxVis {
			if emittedVis == 0 && activeSeqs != "" {
				out.WriteString(activeSeqs)
			}
			out.WriteRune(tok.rune)
			emittedVis++
		}
		visIdx++
	}
	if emittedVis > 0 && strings.Contains(out.String(), "\x1b[") {
		out.WriteString("\x1b[0m")
	}
	return out.String(), emittedVis
}

func visualWidthANSI(s string) int {
	w := 0
	for _, tok := range tokenizeANSI(s) {
		if !tok.isES {
			w++
		}
	}
	return w
}

func wrapAndFlattenLines(text string, maxCols int) []string {
	if maxCols < 8 {
		maxCols = 8
	}
	rawLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	for _, rl := range rawLines {
		tokens := tokenizeANSI(rl)
		visLen := 0
		for _, t := range tokens {
			if !t.isES {
				visLen++
			}
		}
		if visLen == 0 {
			var escOnly strings.Builder
			for _, t := range tokens {
				if t.isES {
					escOnly.WriteString(t.seq)
				}
			}
			out = append(out, escOnly.String())
			continue
		}
		pos := 0
		for pos < visLen {
			chunk, n := renderTokensSlice(tokens, pos, maxCols)
			out = append(out, chunk)
			if n <= 0 {
				break
			}
			pos += n
		}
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
		clipped, visW := renderTokensSlice(tokenizeANSI(lineText), 0, textCols)
		padded := clipped
		if visW < textCols {
			padded += strings.Repeat(" ", textCols-visW)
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
		case nmInputWiFiPriority:
			prio, pErr := strconv.Atoi(val)
			if pErr != nil {
				m.actionRunning = false
				m.promptMsg = "Błąd: priorytet musi być liczbą całkowitą (np. 10, 0, -10)"
				return m, nil
			}
			m.promptMsg = "Ustawianie priorytetu Wi-Fi..."
			act := actionDef{
				id: "wifi_prio", title: "Wi-Fi priorytet: " + name,
				run: func(_ *model) (string, error) { return nmSetWiFiAutoconnectPriority(name, prio) },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputWiFiBSSID:
			m.promptMsg = "Ustawianie BSSID dla Wi-Fi..."
			act := actionDef{
				id: "wifi_bssid", title: "Wi-Fi BSSID: " + name,
				run: func(_ *model) (string, error) { return nmSetWiFiBSSID(name, val) },
			}
			return m, tea.Batch(runActionAsync(act, m), spinTickCmd())
		case nmInputWiFiDNS:
			m.promptMsg = "Ustawianie DNS dla profilu Wi-Fi..."
			act := actionDef{
				id: "wifi_dns", title: "Wi-Fi DNS: " + name,
				run: func(_ *model) (string, error) { return nmSetWiFiDNS(name, val) },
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

func (m *model) refreshLiveWidget(now time.Time) {
	leftW := m.width / 2
	if m.zoomMode == 1 {
		leftW = m.width - 2
	}
	m.liveWidgetText = buildLiveWidgetText(m.cfg, computeBarWidth(leftW), m.lastCPUMetrics, m.netState, now)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.refreshLiveWidget(time.Now())

	case spinTickMsg:
		if m.actionRunning {
			m.spinnerIdx = (m.spinnerIdx + 1) % len(spinnerFrames)
			return m, spinTickCmd()
		}
		return m, nil

	case tickMsg:
		now := time.Time(msg)
		m.cursorBlink = !m.cursorBlink
		currCPU := readAllCPUSamples()
		m.lastCPUMetrics = computeCPUMetrics(m.prevCPUSamples, currCPU)
		m.prevCPUSamples = currCPU
		m.netState = updateNetTrafficState(m.netState, now, 1.0)
		m.refreshLiveWidget(now)
		return m, tickCmd()

	case actionDoneMsg:
		m.actionRunning = false
		now := time.Now()
		ts := now.Format("15:04:05")
		m.lastActionTitle = fmt.Sprintf("[%s] %s", ts, msg.title)
		m.lastActionOut = msg.output
		m.rightScroll = 0
		if msg.err != nil {
			m.promptMsg = fmt.Sprintf("Błąd: %v", msg.err)
		} else {
			m.promptMsg = "Gotowe: " + msg.title
		}
		m.refreshLiveWidget(now)

	case clamActionDoneMsg:
		m.actionRunning = false
		now := time.Now()
		ts := now.Format("15:04:05")
		m.lastActionTitle = fmt.Sprintf("[%s] %s", ts, msg.title)
		m.lastActionOut = msg.output
		m.rightScroll = 0
		if msg.err != nil {
			m.promptMsg = fmt.Sprintf("Błąd: %v", msg.err)
		} else {
			m.promptMsg = "Gotowe: " + msg.title
		}
		m.refreshLiveWidget(now)

	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+o" {
			m.hiddenToShell = !m.hiddenToShell
			if m.hiddenToShell {
				m.promptMsg = "Ukryto do powłoki (Ctrl+O wraca do action-mc)"
				return m, tea.ExitAltScreen
			} else {
				m.refreshLiveWidget(time.Now())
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

		if m.clamPickerOpen {
			return m.handleClamPickerKey(key)
		}

		if m.clamInputKind != clamInputNone {
			switch key {
			case "esc", "ctrl+c":
				m.clamInputKind = clamInputNone
				m.clamInputBuf = ""
				m.promptMsg = "Anulowano freshclam"
				return m, nil
			case "backspace":
				runes := []rune(m.clamInputBuf)
				if len(runes) > 0 {
					m.clamInputBuf = string(runes[:len(runes)-1])
				}
				return m, nil
			case "space":
				m.clamInputBuf += " "
				return m, nil
			case "enter":
				val := strings.TrimSpace(m.clamInputBuf)
				kind := m.clamInputKind
				m.clamInputKind = clamInputNone
				m.clamInputBuf = ""
				if val == "" {
					m.promptMsg = "Błąd: ścieżka nie może być pusta"
					return m, nil
				}
				isDir := (kind == clamInputDir)
				title := "freshclam [katalog]: " + val
				if !isDir {
					title = "freshclam [plik]: " + val
				}
				act := actionDef{
					id:          "clam_fc_custom",
					title:       title,
					description: val,
					danger:      true,
					run: func(_ *model) (string, error) {
						return clamRunFreshclamTarget(val, isDir)
					},
				}
				m.pendingAction = &act
				m.confirmDanger = true
				m.promptMsg = "Potwierdź freshclam [y/n]: " + title
				return m, nil
			default:
				if len([]rune(key)) == 1 {
					m.clamInputBuf += key
				}
				return m, nil
			}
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

		if m.clamMenuOpen {
			if m.clamFreshclamMenuOpen {
				subItems := clamTargetSubmenuEntries()
				switch key {
				case "esc":
					m.clamFreshclamMenuOpen = false
					m.clamFreshclamMenuIdx = 0
					m.promptMsg = "ClamAV: [↑/↓] wybierz akcję, [Enter] uruchom, [Esc] zamknij"
				case "up", "k":
					if m.clamFreshclamMenuIdx > 0 {
						m.clamFreshclamMenuIdx--
					}
				case "down", "j":
					if m.clamFreshclamMenuIdx < len(subItems)-1 {
						m.clamFreshclamMenuIdx++
					}
				case "enter":
					if m.clamFreshclamMenuIdx >= 0 && m.clamFreshclamMenuIdx < len(subItems) {
						chosen := subItems[m.clamFreshclamMenuIdx]
						m.clamFreshclamMenuOpen = false
						m.clamFreshclamMenuIdx = 0
						if chosen.id == "clam_fc_pick_dir" || chosen.id == "clam_fc_pick_file" {
							m.clamMenuOpen = false
							m.clamMenuIdx = 0
							m.clamFreshclamMenuOpen = false
							m.clamFreshclamMenuIdx = 0
							isDir := (chosen.id == "clam_fc_pick_dir")
							var mMut = m
							mMut.openClamPicker(isDir, "")
							return mMut, nil
						}
						m.clamMenuOpen = false
						m.clamMenuIdx = 0
						if chosen.danger {
							act := actionDef{
								id:          chosen.id,
								title:       chosen.title,
								description: chosen.description,
								danger:      true,
								run:         chosen.run,
							}
							m.pendingAction = &act
							m.confirmDanger = true
							m.promptMsg = "Wymagane potwierdzenie [y/n]: " + chosen.title
							return m, nil
						}
						m.actionRunning = true
						m.spinnerIdx = 0
						m.promptMsg = "Wykonywanie: " + chosen.title + "..."
						return m, tea.Batch(runClamEntryAsync(chosen, m), spinTickCmd())
					}
				}
				return m, nil
			}

			items := clamMenuEntries()
			switch key {
			case "esc":
				m.clamMenuOpen = false
				m.clamMenuIdx = 0
				m.promptMsg = "Zamknięto podmenu ClamAV"
			case "up", "k":
				if m.clamMenuIdx > 0 {
					m.clamMenuIdx--
				}
			case "down", "j":
				if m.clamMenuIdx < len(items)-1 {
					m.clamMenuIdx++
				}
			case "enter":
				if m.clamMenuIdx >= 0 && m.clamMenuIdx < len(items) {
					chosen := items[m.clamMenuIdx]
					if chosen.id == "clam_freshclam_sub" {
						var mMut = m
						_, _ = chosen.run(&mMut)
						return mMut, nil
					}
					m.clamMenuOpen = false
					m.clamMenuIdx = 0
					if chosen.danger {
						act := actionDef{
							id:          chosen.id,
							title:       chosen.title,
							description: chosen.description,
							danger:      true,
							run:         chosen.run,
						}
						m.pendingAction = &act
						m.confirmDanger = true
						m.promptMsg = "Wymagane potwierdzenie [y/n]: " + chosen.title
						return m, nil
					}
					m.actionRunning = true
					m.spinnerIdx = 0
					m.promptMsg = "Wykonywanie: " + chosen.title + "..."
					return m, tea.Batch(runClamEntryAsync(chosen, m), spinTickCmd())
				}
			}
			return m, nil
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
				m.refreshLiveWidget(time.Now())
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
				m.refreshLiveWidget(time.Now())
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
					if chosen.id == "open_dns_profiles" || chosen.id == "open_ufw_profiles" || chosen.id == "open_nm_profiles" || chosen.id == "open_clamav_menu" ||
						chosen.id == "add_dns_profile" || chosen.id == "add_ufw_profile" || chosen.id == "toggle_blocks" ||
						chosen.id == "wifi_prio_prompt" || chosen.id == "wifi_bssid_prompt" || chosen.id == "wifi_dns_prompt" {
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
			saveNetTrafficState(m.netState)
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
			m.refreshLiveWidget(time.Now())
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
	if m.formKind == formNone && m.clamPickerOpen {
		fp := renderClamPickerPopup(m, leftW, paneBoxH)
		mainBody = overlayAt(2, 0, fp, mainBody)
	} else if m.formKind == formNone && m.clamMenuOpen {
		cp := renderClamSubmenuPopup(m, leftW)
		mainBody = overlayAt(2, 0, cp, mainBody)
	} else if m.formKind == formNone && m.menuOpen {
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
	} else if m.clamInputKind != clamInputNone {
		promptDisplay = m.promptMsg + " [" + m.clamInputBuf + "]"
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

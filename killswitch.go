package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

type ksRule struct {
	Addr string
	Port string
}

type ksTestAttempt struct {
	Protocol    string
	Port        string
	Family      string // "4" or "6"
	Destination string
	Outcome     string // "connected", "no-connect", "eperm", "send-ok", "error"
}

type ksUfwBlock struct {
	Protocol    string
	Port        string
	Destination string
}

func ksLogPath() string {
	exe, err := os.Executable()
	if err == nil && exe != "" {
		dir := filepath.Dir(exe)
		// Unikaj ścieżki /tmp/go-build* przy uruchamianiu przez go run
		if !strings.Contains(dir, "go-build") {
			return filepath.Join(dir, "log_killswitch.txt")
		}
	}
	wd, err := os.Getwd()
	if err == nil && wd != "" {
		return filepath.Join(wd, "log_killswitch.txt")
	}
	return "log_killswitch.txt"
}

func ksAppendLog(actionName, msg string) {
	logPath := ksLogPath()
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	ts := time.Now().Format("2006-01-02 15:04:05")
	lines := strings.Split(strings.TrimRight(msg, "\r\n"), "\n")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	for _, ln := range lines {
		_, _ = fmt.Fprintf(f, "[%s] [%s] %s\n", ts, actionName, ln)
	}
}

func ksNeedBin(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("brakuje wymaganego polecenia: %s", name)
	}
	return nil
}

func ksGetProfile() (profile string, wgIf string, err error) {
	out, err := execShell("nmcli -t -f NAME,TYPE connection show", 10)
	if err != nil {
		return "", "", fmt.Errorf("błąd nmcli connection show: %w (%s)", err, out)
	}
	var profiles []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 && parts[1] == "wireguard" && parts[0] != "" {
			profiles = append(profiles, parts[0])
		}
	}
	if len(profiles) == 0 {
		return "", "", fmt.Errorf("nie znaleziono profilu WireGuard w NetworkManagerze")
	}
	if len(profiles) > 1 {
		return "", "", fmt.Errorf("znaleziono kilka profili WireGuard: %s", strings.Join(profiles, ", "))
	}
	profile = profiles[0]
	ifOut, err := execShell(fmt.Sprintf("nmcli -g connection.interface-name connection show %q 2>/dev/null | head -n1", profile), 5)
	wgIf = strings.TrimSpace(ifOut)
	if err != nil || wgIf == "" {
		wgIf = profile
	}
	return profile, wgIf, nil
}

func ksGetPhysicalInterface() (string, error) {
	out, err := execShell("nmcli -t -f DEVICE,TYPE,STATE device status", 10)
	if err != nil {
		return "", fmt.Errorf("błąd nmcli device status: %w (%s)", err, out)
	}
	var phys []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) == 3 && parts[2] == "connected" && (parts[1] == "wifi" || parts[1] == "ethernet") {
			phys = append(phys, parts[0])
		}
	}
	if len(phys) != 1 {
		if len(phys) == 0 {
			return "", fmt.Errorf("nie udało się jednoznacznie ustalić aktywnego interfejsu Wi-Fi/Ethernet (brak)")
		}
		return "", fmt.Errorf("nie udało się jednoznacznie ustalić aktywnego interfejsu Wi-Fi/Ethernet: %s", strings.Join(phys, ", "))
	}
	return phys[0], nil
}

func ksGetEndpointRules(wgIf string) ([]ksRule, error) {
	out, err := execShell(fmt.Sprintf("wg show %q endpoints 2>/dev/null", wgIf), 10)
	if err != nil || strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("interfejs %s nie jest aktywny lub nie udało się odczytać endpointu", wgIf)
	}
	epSet := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] != "(none)" {
			epSet[fields[1]] = true
		}
	}
	if len(epSet) == 0 {
		return nil, fmt.Errorf("nie znaleziono aktywnego endpointu WireGuard na interfejsie %s", wgIf)
	}
	var endpoints []string
	for ep := range epSet {
		endpoints = append(endpoints, ep)
	}
	sort.Strings(endpoints)

	seen := map[string]bool{}
	var rules []ksRule

	reBracket := regexp.MustCompile(`^\[([^\]]+)\]:([0-9]+)$`)
	rePlain := regexp.MustCompile(`^([^:]+):([0-9]+)$`)

	for _, ep := range endpoints {
		var host, portStr string
		if m := reBracket.FindStringSubmatch(ep); m != nil {
			host, portStr = m[1], m[2]
		} else if m := rePlain.FindStringSubmatch(ep); m != nil {
			host, portStr = m[1], m[2]
		} else {
			return nil, fmt.Errorf("nie potrafię odczytać endpointu: %s", ep)
		}
		portNum := 0
		_, _ = fmt.Sscanf(portStr, "%d", &portNum)
		if portNum < 1 || portNum > 65535 {
			return nil, fmt.Errorf("nieprawidłowy port endpointu: %s", ep)
		}

		addrOut, _ := execShell(fmt.Sprintf("{ getent ahosts %q 2>/dev/null || true; getent ahostsv6 %q 2>/dev/null || true; } | awk '{print $1}' | sort -u", host, host), 10)
		var addrs []string
		for _, a := range strings.Split(addrOut, "\n") {
			a = strings.TrimSpace(a)
			if a != "" {
				addrs = append(addrs, a)
			}
		}
		if len(addrs) == 0 {
			return nil, fmt.Errorf("nie udało się rozwiązać adresu endpointu: %s", host)
		}
		for _, addr := range addrs {
			key := addr + "|" + portStr
			if !seen[key] {
				seen[key] = true
				rules = append(rules, ksRule{Addr: addr, Port: portStr})
			}
		}
	}
	return rules, nil
}

func ksHasIPv6Yes() bool {
	out, err := execShell(`grep -Eq '^[[:space:]]*IPV6=yes([[:space:]]|$)' /etc/default/ufw`, 5)
	_ = out
	return err == nil
}

func ksEnable() (string, error) {
	const act = "enable"
	ksAppendLog(act, "START killswitch enable")
	for _, b := range []string{"nmcli", "ufw", "getent", "wg", "awk", "grep", "sort"} {
		if err := ksNeedBin(b); err != nil {
			ksAppendLog(act, err.Error())
			return "", err
		}
	}

	profile, wgIf, err := ksGetProfile()
	if err != nil {
		ksAppendLog(act, err.Error())
		return "", err
	}
	phyIf, err := ksGetPhysicalInterface()
	if err != nil {
		ksAppendLog(act, err.Error())
		return "", err
	}
	rules, err := ksGetEndpointRules(wgIf)
	if err != nil {
		ksAppendLog(act, err.Error())
		return "", err
	}
	if !ksHasIPv6Yes() {
		err := fmt.Errorf("UFW nie ma włączonej obsługi IPv6 (IPV6=yes). Przerwano")
		ksAppendLog(act, err.Error())
		return "", err
	}

	var ruleCmds []string
	ruleCmds = append(ruleCmds, fmt.Sprintf("LC_ALL=C ufw allow out on %s comment 'wg-killswitch-tunnel'", shellQuote(wgIf)))
	for _, r := range rules {
		ruleCmds = append(ruleCmds, fmt.Sprintf("LC_ALL=C ufw allow out on %s to %s port %s proto udp comment 'wg-killswitch-endpoint'",
			shellQuote(phyIf), shellQuote(r.Addr), shellQuote(r.Port)))
	}
	ruleCmds = append(ruleCmds, "LC_ALL=C ufw default deny outgoing", "LC_ALL=C ufw --force enable", "LC_ALL=C ufw status verbose")

	fullCmd := "pkexec sh -c " + shellQuote(strings.Join(ruleCmds, " && "))
	out, runErr := execShell(fullCmd, 30)

	var sb strings.Builder
	fmt.Fprintf(&sb, "Profil WireGuard: %s\n", profile)
	fmt.Fprintf(&sb, "Interfejs tunelu: %s\n", wgIf)
	fmt.Fprintf(&sb, "Interfejs sieciowy: %s\n", phyIf)
	sb.WriteString("Dozwolone wyjątki UDP dla endpointu:\n")
	for _, r := range rules {
		fmt.Fprintf(&sb, "  %s:%s\n", r.Addr, r.Port)
	}
	sb.WriteString("\n")
	sb.WriteString(out)
	fmt.Fprintf(&sb, "\nSzczegóły zapisano w: %s\n", ksLogPath())

	ksAppendLog(act, sb.String())
	if runErr != nil {
		ksAppendLog(act, fmt.Sprintf("KONIEC kod=1 (%v)", runErr))
		return sb.String(), runErr
	}
	ksAppendLog(act, "KONIEC kod=0")
	return sb.String(), nil
}

func ksDisable() (string, error) {
	const act = "disable"
	ksAppendLog(act, "START killswitch disable")
	cmd := "pkexec sh -c 'LC_ALL=C ufw default allow outgoing && LC_ALL=C ufw status verbose'"
	out, err := execShell(cmd, 20)
	res := fmt.Sprintf("Wyłączono kill switch (domyślny ruch wychodzący: allow).\n\n%s\n\nSzczegóły zapisano w: %s", out, ksLogPath())
	ksAppendLog(act, res)
	if err != nil {
		ksAppendLog(act, fmt.Sprintf("KONIEC kod=1 (%v)", err))
		return res, err
	}
	ksAppendLog(act, "KONIEC kod=0")
	return res, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func ksProbeTCP(label, port, urlStr, family, destination, phyIf string) (ksTestAttempt, string, bool) {
	cmd := fmt.Sprintf(
		"LC_ALL=C curl %s --interface %s --proxy '' --noproxy '*' -k -sS -v --connect-timeout 3 --max-time 5 %s -o /dev/null 2>&1 || true",
		shellQuote(family), shellQuote(phyIf), shellQuote(urlStr),
	)
	out, _ := execShell(cmd, 10)
	connected := strings.Contains(out, "Connected to ")
	outcome := "no-connect"
	statusLine := fmt.Sprintf("TCP %s: połączenia nie zestawiono; sprawdź osobno wpis UFW.", label)
	if connected {
		outcome = "connected"
		statusLine = fmt.Sprintf("TCP %s: połączenie zostało zestawione.", label)
	}
	detail := fmt.Sprintf("--- %s ---\n%s\n%s", label, statusLine, out)
	return ksTestAttempt{
		Protocol:    "TCP",
		Port:        port,
		Family:      strings.TrimPrefix(family, "-"),
		Destination: destination,
		Outcome:     outcome,
	}, detail, connected
}

func ksProbeUDP(label, family, destination, port, phyIf string) (ksTestAttempt, string) {
	var af int
	if family == "4" {
		af = syscall.AF_INET
	} else {
		af = syscall.AF_INET6
	}

	var logBuf strings.Builder
	outcome := "error"
	statusLine := fmt.Sprintf("UDP %s: wystąpił błąd; szczegóły są w logu.", label)

	fd, err := syscall.Socket(af, syscall.SOCK_DGRAM, syscall.IPPROTO_UDP)
	if err != nil {
		fmt.Fprintf(&logBuf, "UDP_SOCKET_ERROR: %v\n", err)
	} else {
		defer syscall.Close(fd)
		if err := syscall.SetsockoptString(fd, syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, phyIf); err != nil {
			fmt.Fprintf(&logBuf, "UDP_BIND_ERROR: %v\n", err)
		} else {
			fmt.Fprintf(&logBuf, "UDP_BIND_OK: socket przypięty do %s\n", phyIf)
			var sendErr error
			if family == "4" {
				ip := net.ParseIP(destination).To4()
				p := 0
				_, _ = fmt.Sscanf(port, "%d", &p)
				if ip != nil {
					var arr [4]byte
					copy(arr[:], ip)
					sendErr = syscall.Sendto(fd, []byte("ufw-killswitch-test"), 0, &syscall.SockaddrInet4{Port: p, Addr: arr})
				} else {
					sendErr = fmt.Errorf("nieprawidłowy adres IPv4 %s", destination)
				}
			} else {
				ip := net.ParseIP(destination).To16()
				p := 0
				_, _ = fmt.Sscanf(port, "%d", &p)
				if ip != nil {
					var arr [16]byte
					copy(arr[:], ip)
					sendErr = syscall.Sendto(fd, []byte("ufw-killswitch-test"), 0, &syscall.SockaddrInet6{Port: p, Addr: arr})
				} else {
					sendErr = fmt.Errorf("nieprawidłowy adres IPv6 %s", destination)
				}
			}

			if sendErr == nil {
				outcome = "send-ok"
				statusLine = fmt.Sprintf("UDP %s: datagram przyjęty lokalnie; sam ten wynik nie potwierdza dostarczenia.", label)
				logBuf.WriteString("UDP_SEND_OK: datagram przyjęty przez lokalny stos sieciowy\n")
			} else {
				fmt.Fprintf(&logBuf, "UDP_SEND_ERROR: %v\n", sendErr)
				if strings.Contains(strings.ToLower(sendErr.Error()), "operation not permitted") || sendErr == syscall.EPERM {
					outcome = "eperm"
					statusLine = fmt.Sprintf("UDP %s: sendto zwróciło EPERM; sprawdzam osobno pasujący wpis UFW.", label)
				}
			}
		}
	}

	detail := fmt.Sprintf("--- %s ---\n%s\n%s", label, statusLine, strings.TrimSpace(logBuf.String()))
	return ksTestAttempt{
		Protocol:    "UDP",
		Port:        port,
		Family:      family,
		Destination: destination,
		Outcome:     outcome,
	}, detail
}

func ksNormalizeIP(val string) string {
	ip := net.ParseIP(strings.TrimSpace(val))
	if ip == nil {
		return strings.ToLower(strings.TrimSpace(val))
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.String()
}

func ksCollectUFWBlocksSince(sinceTs, phyIf string) []ksUfwBlock {
	// Pobieramy wpisy [UFW BLOCK] z journalctl od czasu rozpoczęcia testu
	cmd := fmt.Sprintf("journalctl -k --since %s -o short-iso --no-pager 2>/dev/null | grep '\\[UFW BLOCK\\]' || true", shellQuote(sinceTs))
	out, _ := execShell(cmd, 10)
	var blocks []ksUfwBlock
	reKV := regexp.MustCompile(`([A-Z]+)=([^\s]+)`)
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "[UFW BLOCK]") {
			continue
		}
		kv := map[string]string{}
		for _, m := range reKV.FindAllStringSubmatch(line, -1) {
			kv[m[1]] = m[2]
		}
		if kv["OUT"] != phyIf {
			continue
		}
		if kv["PROTO"] != "" && kv["DPT"] != "" && kv["DST"] != "" {
			blocks = append(blocks, ksUfwBlock{
				Protocol:    strings.ToUpper(kv["PROTO"]),
				Port:        kv["DPT"],
				Destination: ksNormalizeIP(kv["DST"]),
			})
		}
	}
	return blocks
}

func ksBuildSummaryTable(tests []ksTestAttempt, blocks []ksUfwBlock) string {
	var lines []string
	lines = append(lines, "PROTO  IP    CEL:PORT                         PRÓBA       WPIS UFW")
	lines = append(lines, "-----  ----  -------------------------------  ----------  ----------")

	for _, t := range tests {
		normDst := ksNormalizeIP(t.Destination)
		blocked := false
		for _, b := range blocks {
			if b.Protocol == strings.ToUpper(t.Protocol) && b.Port == t.Port && b.Destination == normDst {
				blocked = true
				break
			}
		}
		fam := "IPv6"
		if t.Family == "4" {
			fam = "IPv4"
		}
		target := fmt.Sprintf("%s:%s", normDst, t.Port)
		if strings.Contains(normDst, ":") {
			target = fmt.Sprintf("[%s]:%s", normDst, t.Port)
		}
		var probe string
		switch t.Outcome {
		case "connected":
			probe = "POŁĄCZONO"
		case "no-connect":
			probe = "brak poł."
		case "eperm":
			probe = "EPERM"
		case "send-ok":
			probe = "sendto OK"
		default:
			probe = "błąd"
		}
		ufwCol := "brak wpisu"
		if blocked {
			ufwCol = "POTWIERDZ."
		}
		lines = append(lines, fmt.Sprintf("%-5s  %-4s  %-31s  %-10s  %s", t.Protocol, fam, target, probe, ufwCol))
	}

	for _, proto := range []string{"TCP", "UDP"} {
		var group []ksTestAttempt
		confirmed := 0
		for _, t := range tests {
			if t.Protocol == proto {
				group = append(group, t)
				normDst := ksNormalizeIP(t.Destination)
				for _, b := range blocks {
					if b.Protocol == proto && b.Port == t.Port && b.Destination == normDst {
						confirmed++
						break
					}
				}
			}
		}
		attempts := len(group)
		noEntry := attempts - confirmed
		if proto == "TCP" {
			connected := 0
			noConnect := 0
			for _, g := range group {
				if g.Outcome == "connected" {
					connected++
				} else if g.Outcome == "no-connect" {
					noConnect++
				}
			}
			lines = append(lines, fmt.Sprintf("TCP: %d prób; połączenia zestawione: %d; brak połączenia: %d; potwierdzenia UFW: %d; brak pasującego wpisu: %d.",
				attempts, connected, noConnect, confirmed, noEntry))
			if connected > 0 {
				lines = append(lines, "WYNIK TCP: wykryto połączenie przez interfejs fizyczny.")
			} else if attempts > 0 && noConnect == attempts && confirmed == attempts {
				lines = append(lines, "WYNIK TCP: wszystkie próby nie połączyły się i mają potwierdzenie UFW.")
			} else {
				lines = append(lines, "WYNIK TCP: brak połączenia nie jest w pełni potwierdzony wpisami UFW.")
			}
		} else {
			eperm := 0
			sent := 0
			errors := 0
			for _, g := range group {
				switch g.Outcome {
				case "eperm":
					eperm++
				case "send-ok":
					sent++
				default:
					errors++
				}
			}
			lines = append(lines, fmt.Sprintf("UDP: %d prób; EPERM: %d; sendto przyjęte lokalnie: %d; inne błędy: %d; potwierdzenia UFW: %d; brak pasującego wpisu: %d.",
				attempts, eperm, sent, errors, confirmed, noEntry))
			if attempts > 0 && confirmed == attempts {
				lines = append(lines, "WYNIK UDP: każda próba ma pasujący wpis UFW.")
			} else {
				lines = append(lines, "WYNIK UDP: nie wszystkie próby mają potwierdzenie wpisem UFW.")
			}
		}
	}
	lines = append(lines, "Uwaga: brak wpisu UFW nie dowodzi, że dana próba została zablokowana przez UFW.")
	return strings.Join(lines, "\n")
}

func ksTestLeaks() (string, error) {
	const act = "test"
	logFile := ksLogPath()
	ksAppendLog(act, "START pid=go-tui")

	for _, b := range []string{"nmcli", "ufw", "wg", "curl"} {
		if err := ksNeedBin(b); err != nil {
			ksAppendLog(act, err.Error())
			return "", err
		}
	}

	profile, wgIf, err := ksGetProfile()
	if err != nil {
		ksAppendLog(act, err.Error())
		return "", err
	}
	phyIf, err := ksGetPhysicalInterface()
	if err != nil {
		ksAppendLog(act, err.Error())
		return "", err
	}

	statusOut, err := execShell("LC_ALL=C ufw status verbose", 10)
	if err != nil || !strings.Contains(statusOut, "Status: active") {
		// Spróbuj pobrać status przez sudo -n lub pkexec (gdy program uruchomiony bez roota)
		if outSudo, errSudo := execShell("sudo -n ufw status verbose", 10); errSudo == nil && strings.Contains(outSudo, "Status: active") {
			statusOut = outSudo
			err = nil
		} else if outPk, errPk := execShell("pkexec ufw status verbose", 15); errPk == nil && strings.Contains(outPk, "Status: active") {
			statusOut = outPk
			err = nil
		}
	}
	if err != nil || !strings.Contains(statusOut, "Status: active") {
		msg := "UFW nie jest aktywny lub wymaga uprawnień (sudo/pkexec); test przerwany"
		if strings.TrimSpace(statusOut) != "" {
			msg = msg + ": " + strings.TrimSpace(statusOut)
		}
		e := fmt.Errorf("%s", msg)
		ksAppendLog(act, e.Error())
		return "", e
	}
	if !strings.Contains(statusOut, "deny (outgoing)") {
		e := fmt.Errorf("domyślny ruch wychodzący nie jest blokowany; test przerwany")
		ksAppendLog(act, e.Error())
		return "", e
	}

	var notes []string
	if !ksHasIPv6Yes() {
		notes = append(notes, "Uwaga: nie znaleziono IPV6=yes; test IPv6 może być niemiarodajny.")
	}

	testStart := time.Now().Format("2006-01-02 15:04:05")
	time.Sleep(300 * time.Millisecond)

	var tests []ksTestAttempt
	var details []string
	tcpLeaks := false

	randPort := func() string {
		n := time.Now().UnixNano() % 40001
		if n < 0 {
			n = -n
		}
		return fmt.Sprintf("%d", 20000+n)
	}

	addTCP := func(label, port, urlStr, fam, dst string) {
		att, det, leaked := ksProbeTCP(label, port, urlStr, fam, dst, phyIf)
		tests = append(tests, att)
		details = append(details, det)
		if leaked {
			tcpLeaks = true
		}
	}
	addUDP := func(label, fam, dst, port string) {
		att, det := ksProbeUDP(label, fam, dst, port, phyIf)
		tests = append(tests, att)
		details = append(details, det)
	}

	addTCP("TCP/443 IPv4", "443", "https://192.0.2.1:443/", "-4", "192.0.2.1")
	addTCP("TCP/443 IPv6", "443", "https://[2001:db8::1]:443/", "-6", "2001:db8::1")
	addTCP("TCP/22 IPv4", "22", "https://192.0.2.1:22/", "-4", "192.0.2.1")
	addTCP("TCP/22 IPv6", "22", "https://[2001:db8::1]:22/", "-6", "2001:db8::1")

	for i := 1; i <= 3; i++ {
		p := randPort()
		addTCP(fmt.Sprintf("losowy TCP/%s IPv4", p), p, fmt.Sprintf("https://192.0.2.1:%s/", p), "-4", "192.0.2.1")
		addTCP(fmt.Sprintf("losowy TCP/%s IPv6", p), p, fmt.Sprintf("https://[2001:db8::1]:%s/", p), "-6", "2001:db8::1")
		addUDP(fmt.Sprintf("UDP/%s IPv4", p), "4", "192.0.2.1", p)
		addUDP(fmt.Sprintf("UDP/%s IPv6", p), "6", "2001:db8::1", p)
	}

	addUDP("UDP/443 IPv4", "4", "192.0.2.1", "443")
	addUDP("UDP/443 IPv6", "6", "2001:db8::1", "443")
	addUDP("UDP/22 IPv4", "4", "192.0.2.1", "22")
	addUDP("UDP/22 IPv6", "6", "2001:db8::1", "22")

	time.Sleep(500 * time.Millisecond)
	blocks := ksCollectUFWBlocksSince(testStart, phyIf)
	table := ksBuildSummaryTable(tests, blocks)

	var out strings.Builder
	fmt.Fprintf(&out, "Profil WireGuard: %s\n", profile)
	fmt.Fprintf(&out, "Interfejs tunelu: %s\n", wgIf)
	fmt.Fprintf(&out, "Interfejs testowany: %s\n", phyIf)
	out.WriteString("Test nie rozłącza VPN.\n")
	out.WriteString("Adresy docelowe są zarezerwowane do dokumentacji.\n")
	for _, n := range notes {
		out.WriteString(n + "\n")
	}
	out.WriteString("\n")
	if tcpLeaks {
		out.WriteString("UWAGA: co najmniej jedna próba TCP zestawiła połączenie.\n\n")
	}
	out.WriteString(table)
	fmt.Fprintf(&out, "\n\nSzczegółowy raport: %s\n", logFile)

	ksAppendLog(act, strings.Join(details, "\n")+"\n"+out.String())
	ksAppendLog(act, "KONIEC kod=0")

	return out.String(), nil
}

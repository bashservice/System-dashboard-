package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const nmSystemConnectionsDir = "/etc/NetworkManager/system-connections"

type nmProfile struct {
	Name   string
	UUID   string
	Type   string
	Device string
	Status string
}

var nmCliReader = bufio.NewReader(os.Stdin)

func nmPrompt(label string) string {
	fmt.Print(label)
	text, _ := nmCliReader.ReadString('\n')
	return strings.TrimSpace(text)
}

func nmRun(args ...string) (string, error) {
	out, err := exec.Command("nmcli", args...).CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		if trimmed == "" {
			trimmed = err.Error()
		}
		return trimmed, fmt.Errorf("%s", trimmed)
	}
	return trimmed, nil
}

func nmRunPrivileged(args ...string) (string, error) {
	fullArgs := append([]string{"nmcli"}, args...)
	out, err := exec.Command("pkexec", fullArgs...).CombinedOutput()
	trimmed := strings.TrimSpace(string(out))
	if err != nil {
		if trimmed == "" {
			trimmed = err.Error()
		}
		return trimmed, fmt.Errorf("%s", trimmed)
	}
	return trimmed, nil
}

func nmRunPrivilegedInteractive(args ...string) error {
	fullArgs := append([]string{"nmcli"}, args...)
	cmd := exec.Command("pkexec", fullArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func nmSplitTerse(line string) []string {
	var fields []string
	var field strings.Builder
	escaped := false

	for _, ch := range line {
		switch {
		case escaped:
			field.WriteRune(ch)
			escaped = false
		case ch == '\\':
			escaped = true
		case ch == ':':
			fields = append(fields, field.String())
			field.Reset()
		default:
			field.WriteRune(ch)
		}
	}

	if escaped {
		field.WriteRune('\\')
	}
	fields = append(fields, field.String())
	return fields
}

func nmGetProfiles() ([]nmProfile, error) {
	output, err := nmRun("-t", "-f", "NAME,UUID,TYPE,DEVICE", "connection", "show")
	if err != nil {
		return nil, err
	}

	activeOutput, err := nmRun("-t", "-f", "UUID", "connection", "show", "--active")
	if err != nil {
		return nil, err
	}

	activeUUIDs := make(map[string]bool)
	for _, uuid := range strings.Split(activeOutput, "\n") {
		if u := strings.TrimSpace(uuid); u != "" {
			activeUUIDs[u] = true
		}
	}

	var profiles []nmProfile
	for _, line := range strings.Split(output, "\n") {
		fields := nmSplitTerse(line)
		if len(fields) < 4 {
			continue
		}
		device := fields[3]
		if device == "" {
			device = "—"
		}
		status := "Nieaktywne"
		if activeUUIDs[fields[1]] {
			status = "Aktywne"
		}
		profiles = append(profiles, nmProfile{
			Name:   fields[0],
			UUID:   fields[1],
			Type:   fields[2],
			Device: device,
			Status: status,
		})
	}
	return profiles, nil
}

// nmListReport zwraca sformatowaną tabelę profili NetworkManager do prawego okna w action-mc.
func nmListReport(sortMode string) (string, error) {
	profiles, err := nmGetProfiles()
	if err != nil {
		return "", err
	}
	if len(profiles) == 0 {
		return "Brak profili NetworkManager.", nil
	}

	switch sortMode {
	case "type":
		sort.Slice(profiles, func(i, j int) bool {
			return strings.ToLower(profiles[i].Type) < strings.ToLower(profiles[j].Type)
		})
	case "status":
		sort.Slice(profiles, func(i, j int) bool {
			return profiles[i].Status < profiles[j].Status
		})
	default:
		sort.Slice(profiles, func(i, j int) bool {
			return strings.ToLower(profiles[i].Name) < strings.ToLower(profiles[j].Name)
		})
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%-3s %-22s %-36s %-10s %-12s %s\n", "Nr", "Nazwa", "UUID", "Typ", "Urządzenie", "Status")
	sb.WriteString(strings.Repeat("-", 112) + "\n")
	for i, p := range profiles {
		fmt.Fprintf(&sb, "%-3d %-22s %-36s %-10s %-12s %s\n", i+1, p.Name, p.UUID, p.Type, p.Device, p.Status)
	}
	return sb.String(), nil
}

// nmBackupDefault tworzy kopię zapasową /etc/NetworkManager/system-connections w katalogu domowym.
func nmBackupDefault() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	ts := time.Now().Format("20060102-150405")
	dest := filepath.Join(home, fmt.Sprintf("nm-profiles-%s.tar.gz", ts))

	script := fmt.Sprintf("tar -czf %s -C %s .", shellQuote(dest), shellQuote(nmSystemConnectionsDir))
	cmd := exec.Command("pkexec", "sh", "-c", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("tworzenie kopii nie powiodło się: %s", msg)
	}
	if info, statErr := os.Stat(dest); statErr == nil {
		return fmt.Sprintf("Zapisano kopię profili NetworkManager:\n%s\nRozmiar: %d bajtów", dest, info.Size()), nil
	}
	return fmt.Sprintf("Zapisano kopię profili NetworkManager:\n%s", dest), nil
}

// nmRestoreLatest przywraca najnowsze archiwum nm-profiles-*.tar.gz z katalogu domowego.
func nmRestoreLatest() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	matches, err := filepath.Glob(filepath.Join(home, "nm-profiles-*.tar.gz"))
	if err != nil || len(matches) == 0 {
		return "", fmt.Errorf("nie znaleziono pliku nm-profiles-*.tar.gz w %s", home)
	}
	sort.Strings(matches)
	latest := matches[len(matches)-1]

	file, err := os.Open(latest)
	if err != nil {
		return "", err
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return "", fmt.Errorf("błąd gzip: %w", err)
	}
	defer gzReader.Close()

	tempDir, err := os.MkdirTemp("", "nm-profiles-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempDir)

	tarReader := tar.NewReader(gzReader)
	loaded := 0
	for {
		hdr, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		clean := strings.TrimPrefix(path.Clean(hdr.Name), "./")
		if clean == "." || path.Base(clean) != clean || !strings.HasSuffix(clean, ".nmconnection") {
			continue
		}
		target := filepath.Join(tempDir, fmt.Sprintf("profile-%d.nmconnection", loaded))
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return "", err
		}
		_, copyErr := io.Copy(out, tarReader)
		closeErr := out.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
		if _, err := nmRunPrivileged("connection", "load", target); err != nil {
			return "", err
		}
		loaded++
	}

	if loaded == 0 {
		return "", fmt.Errorf("brak plików .nmconnection w archiwum %s", latest)
	}
	return fmt.Sprintf("Przywrócono z %s\nZaładowano profili: %d", latest, loaded), nil
}

func nmImportWireGuardFile(confPath string, conName string) (string, error) {
	confPath = strings.TrimSpace(confPath)
	if confPath == "" {
		return "", fmt.Errorf("ścieżka do pliku .conf nie może być pusta")
	}
	info, err := os.Stat(confPath)
	if err != nil {
		return "", fmt.Errorf("nie można odczytać pliku %s: %w", confPath, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s jest katalogiem, podaj plik .conf", confPath)
	}

	raw, err := os.ReadFile(confPath)
	if err != nil {
		return "", err
	}

	baseStem := strings.TrimSuffix(filepath.Base(confPath), filepath.Ext(confPath))
	if strings.TrimSpace(conName) == "" {
		conName = baseStem
	}
	conName = strings.TrimSpace(conName)

	var ifaceBuf strings.Builder
	for _, r := range conName {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			ifaceBuf.WriteRune(r)
		}
	}
	ifaceName := ifaceBuf.String()
	if ifaceName == "" {
		ifaceName = "wg0"
	}
	if len(ifaceName) > 15 {
		ifaceName = ifaceName[:15]
	}

	tmpDir, err := os.MkdirTemp("", "wg-import-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	stagedFile := filepath.Join(tmpDir, ifaceName+".conf")
	if err := os.WriteFile(stagedFile, raw, 0o600); err != nil {
		return "", err
	}

	if _, err := nmRunPrivileged("connection", "import", "type", "wireguard", "file", stagedFile); err != nil {
		return "", err
	}

	if conName != ifaceName {
		if _, err := nmRunPrivileged("connection", "modify", ifaceName, "connection.id", conName); err != nil {
			return "", err
		}
	}

	_, _ = nmRunPrivileged("connection", "modify", conName, "connection.autoconnect", "no")
	return fmt.Sprintf("Zaimportowano profil WireGuard: %s (plik: %s)", conName, confPath), nil
}

func nmImportOpenVPNFile(ovpnPath string, conName string, vpnUser string, vpnPass string) (string, error) {
	ovpnPath = strings.TrimSpace(ovpnPath)
	if ovpnPath == "" {
		return "", fmt.Errorf("ścieżka do pliku .ovpn / .conf nie może być pusta")
	}
	info, err := os.Stat(ovpnPath)
	if err != nil {
		return "", fmt.Errorf("nie można odczytać pliku %s: %w", ovpnPath, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s jest katalogiem, podaj plik .ovpn lub .conf", ovpnPath)
	}

	origStem := strings.TrimSuffix(filepath.Base(ovpnPath), filepath.Ext(ovpnPath))
	if strings.TrimSpace(conName) == "" {
		conName = origStem
	}
	conName = strings.TrimSpace(conName)

	if _, err := nmRunPrivileged("connection", "import", "type", "openvpn", "file", ovpnPath); err != nil {
		return "", err
	}

	if conName != origStem {
		if _, err := nmRunPrivileged("connection", "modify", origStem, "connection.id", conName); err != nil {
			return "", err
		}
	}

	_, _ = nmRunPrivileged("connection", "modify", conName, "connection.autoconnect", "no")

	modArgs := []string{"connection", "modify", conName}
	hasMod := false
	if strings.TrimSpace(vpnUser) != "" {
		modArgs = append(modArgs, "+vpn.data", "username="+strings.TrimSpace(vpnUser))
		hasMod = true
	}
	if vpnPass != "" {
		modArgs = append(modArgs, "+vpn.secrets", "password="+vpnPass, "+vpn.data", "password-flags=0")
		hasMod = true
	}
	if hasMod {
		if _, err := nmRunPrivileged(modArgs...); err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("Zaimportowano profil OpenVPN: %s (plik: %s)", conName, ovpnPath), nil
}

func nmAddEthernetProfile(conName string, ifname string, ipCIDR string, gw string, dns string) (string, error) {
	conName = strings.TrimSpace(conName)
	if conName == "" {
		conName = "Wired-profil"
	}
	ifname = strings.TrimSpace(ifname)
	if ifname == "" {
		ifname = "*"
	}

	args := []string{"connection", "add", "type", "ethernet", "ifname", ifname, "con-name", conName}
	ipCIDR = strings.TrimSpace(ipCIDR)
	if ipCIDR != "" {
		args = append(args, "ipv4.method", "manual", "ipv4.addresses", ipCIDR)
		if strings.TrimSpace(gw) != "" {
			args = append(args, "ipv4.gateway", strings.TrimSpace(gw))
		}
		if strings.TrimSpace(dns) != "" {
			args = append(args, "ipv4.dns", strings.TrimSpace(dns))
		}
	}

	if _, err := nmRunPrivileged(args...); err != nil {
		return "", err
	}
	return fmt.Sprintf("Dodano profil Ethernet: %s (interfejs: %s)", conName, ifname), nil
}

func nmCloneProfile(uuid string, cloneName string) (string, error) {
	cloneName = strings.TrimSpace(cloneName)
	if cloneName == "" {
		return "", fmt.Errorf("nazwa sklonowanego profilu nie może być pusta")
	}
	if _, err := nmRunPrivileged("connection", "clone", "uuid", uuid, cloneName); err != nil {
		return "", err
	}
	return fmt.Sprintf("Utworzono kopię profilu: %s", cloneName), nil
}

func nmExportProfile(uuid string, destPath string) (string, error) {
	destPath = strings.TrimSpace(destPath)
	if destPath == "" {
		return "", fmt.Errorf("ścieżka eksportu nie może być pusta")
	}
	connType, err := nmRun("-g", "connection.type", "connection", "show", "uuid", uuid)
	if err != nil {
		return "", err
	}
	var payload string
	if strings.TrimSpace(connType) == "vpn" {
		payload, err = nmRun("connection", "export", "uuid", uuid)
	} else {
		payload, err = nmRunPrivileged("--show-secrets", "connection", "show", "uuid", uuid)
	}
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(destPath, []byte(payload+"\n"), 0o600); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wyeksportowano profil do:\n%s", destPath), nil
}

func nmToggleAutoconnect(uuid string) (string, error) {
	cur, err := nmRun("-g", "connection.autoconnect", "connection", "show", "uuid", uuid)
	if err != nil {
		return "", err
	}
	nextVal := "yes"
	label := "Tak"
	switch strings.ToLower(strings.TrimSpace(cur)) {
	case "yes", "true", "1":
		nextVal = "no"
		label = "Nie"
	}
	if _, err := nmRunPrivileged("connection", "modify", "uuid", uuid, "connection.autoconnect", nextVal); err != nil {
		return "", err
	}
	return fmt.Sprintf("Zmieniono autoconnect na: %s", label), nil
}

func nmInspectProfile(uuid string) (string, error) {
	return nmRun("connection", "show", "uuid", uuid)
}

// RunNetworkManagerCLI udostępnia pełne interaktywne menu CLI (dodawanie, edycja, aktywacja, usuwanie, backup, odczyt).
func RunNetworkManagerCLI() {
	for {
		fmt.Println("\n=== NetworkManager (CLI) ===")
		fmt.Println("1. Pokaż profile (sortowanie: nazwa/typ/status)")
		fmt.Println("2. Dodaj Wi-Fi")
		fmt.Println("3. Edytuj nazwę/autoconnect")
		fmt.Println("4. Aktywuj profil")
		fmt.Println("5. Wyłącz profil")
		fmt.Println("6. Usuń profil")
		fmt.Println("7. Zapisz backup")
		fmt.Println("8. Przywróć backup")
		fmt.Println("9. Utwórz WireGuard z pliku (.conf)")
		fmt.Println("10. Utwórz OpenVPN z pliku (.ovpn / .conf)")
		fmt.Println("11. Dodaj profil Ethernet (DHCP / Static IP)")
		fmt.Println("12. Duplikuj profil")
		fmt.Println("13. Eksportuj profil do pliku")
		fmt.Println("14. Podgląd szczegółów profilu (nmcli show)")
		fmt.Println("0. Powrót")

		switch nmPrompt("Wybierz: ") {
		case "1":
			mode := nmPrompt("Sortuj [nazwa / typ / status]: ")
			out, err := nmListReport(strings.ToLower(mode))
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println("\n" + out)
			}
		case "2":
			ssid := nmPrompt("SSID: ")
			if ssid == "" {
				fmt.Println("Błąd: SSID nie może być pusty")
				continue
			}
			name := nmPrompt("Nazwa profilu [domyślnie SSID]: ")
			if name == "" {
				name = ssid
			}
			if err := nmRunPrivilegedInteractive("--ask", "connection", "add", "type", "wifi", "ifname", "*", "con-name", name, "ssid", ssid, "wifi-sec.key-mgmt", "wpa-psk"); err != nil {
				fmt.Printf("Błąd: %v\n", err)
			}
		case "3":
			p, err := nmSelectProfileCLI()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
				continue
			}
			newName := nmPrompt("Nowa nazwa [" + p.Name + "]: ")
			if newName == "" {
				newName = p.Name
			}
			auto := strings.ToLower(nmPrompt("Autoconnect? [t/n]: "))
			autoVal := "no"
			if auto == "t" {
				autoVal = "yes"
			}
			if _, err := nmRunPrivileged("connection", "modify", "uuid", p.UUID, "connection.id", newName, "connection.autoconnect", autoVal); err != nil {
				fmt.Printf("Błąd: %v\n", err)
			}
		case "4":
			if p, err := nmSelectProfileCLI(); err == nil {
				if _, err := nmRunPrivileged("connection", "up", "uuid", p.UUID); err != nil {
					fmt.Printf("Błąd: %v\n", err)
				}
			}
		case "5":
			if p, err := nmSelectProfileCLI(); err == nil {
				if _, err := nmRunPrivileged("connection", "down", "uuid", p.UUID); err != nil {
					fmt.Printf("Błąd: %v\n", err)
				}
			}
		case "6":
			if p, err := nmSelectProfileCLI(); err == nil {
				if strings.ToLower(nmPrompt(fmt.Sprintf("Usunąć %q? [tak/nie]: ", p.Name))) == "tak" {
					if _, err := nmRunPrivileged("connection", "delete", "uuid", p.UUID); err != nil {
						fmt.Printf("Błąd: %v\n", err)
					}
				}
			}
		case "7":
			out, err := nmBackupDefault()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "8":
			out, err := nmRestoreLatest()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "9":
			confPath := nmPrompt("Ścieżka do pliku WireGuard (.conf): ")
			conName := nmPrompt("Nazwa profilu [domyślnie nazwa pliku]: ")
			out, err := nmImportWireGuardFile(confPath, conName)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "10":
			ovpnPath := nmPrompt("Ścieżka do pliku OpenVPN (.ovpn / .conf): ")
			conName := nmPrompt("Nazwa profilu [domyślnie nazwa pliku]: ")
			vpnUser := nmPrompt("Login VPN (opcjonalnie, Enter = brak): ")
			vpnPass := ""
			if strings.ToLower(nmPrompt("Zapisać hasło VPN? [t/n]: ")) == "t" {
				vpnPass = nmPrompt("Hasło VPN: ")
			}
			out, err := nmImportOpenVPNFile(ovpnPath, conName, vpnUser, vpnPass)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "11":
			conName := nmPrompt("Nazwa profilu [Wired-profil]: ")
			if conName == "" {
				conName = "Wired-profil"
			}
			ifname := nmPrompt("Interfejs [*, eth0, enp3s0]: ")
			if ifname == "" {
				ifname = "*"
			}
			ipCIDR := nmPrompt("Statyczny IPv4/maska (np. 192.168.1.100/24) [Enter = DHCP]: ")
			gw := ""
			dns := ""
			if strings.TrimSpace(ipCIDR) != "" {
				gw = nmPrompt("Brama IPv4 (opcjonalnie): ")
				dns = nmPrompt("Serwery DNS [1.1.1.1]: ")
				if strings.TrimSpace(dns) == "" {
					dns = "1.1.1.1"
				}
			}
			out, err := nmAddEthernetProfile(conName, ifname, ipCIDR, gw, dns)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "12":
			p, err := nmSelectProfileCLI()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
				continue
			}
			cloneName := nmPrompt("Nazwa kopii [" + p.Name + "-kopia]: ")
			if strings.TrimSpace(cloneName) == "" {
				cloneName = p.Name + "-kopia"
			}
			out, err := nmCloneProfile(p.UUID, cloneName)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "13":
			p, err := nmSelectProfileCLI()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
				continue
			}
			defExt := ".nmconnection"
			if p.Type == "vpn" {
				defExt = ".ovpn"
			}
			dest := nmPrompt("Ścieżka zapisu [" + p.Name + defExt + "]: ")
			if strings.TrimSpace(dest) == "" {
				dest = p.Name + defExt
			}
			out, err := nmExportProfile(p.UUID, dest)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println(out)
			}
		case "14":
			p, err := nmSelectProfileCLI()
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
				continue
			}
			out, err := nmInspectProfile(p.UUID)
			if err != nil {
				fmt.Printf("Błąd: %v\n", err)
			} else {
				fmt.Println("\n" + out)
			}
		case "0":
			return
		default:
			fmt.Println("Nieznana opcja.")
		}
	}
}

func nmSelectProfileCLI() (nmProfile, error) {
	profiles, err := nmGetProfiles()
	if err != nil {
		return nmProfile{}, err
	}
	if len(profiles) == 0 {
		return nmProfile{}, fmt.Errorf("brak profili")
	}
	sort.Slice(profiles, func(i, j int) bool {
		return strings.ToLower(profiles[i].Name) < strings.ToLower(profiles[j].Name)
	})
	for i, p := range profiles {
		fmt.Printf("%d. %s — %s — %s\n", i+1, p.Name, p.Type, p.Status)
	}
	idx, err := strconv.Atoi(nmPrompt("Numer profilu: "))
	if err != nil || idx < 1 || idx > len(profiles) {
		return nmProfile{}, fmt.Errorf("nieprawidłowy numer profilu")
	}
	return profiles[idx-1], nil
}
func nmWiFiPowerSaveValueText(raw string) string {
	switch strings.TrimSpace(raw) {
	case "0", "default":
		return "domyślne (dziedziczy z globalnego)"
	case "1":
		return "ignorowane"
	case "2":
		return "wyłączone"
	case "3":
		return "włączone"
	case "":
		return "brak danych"
	default:
		return "nieznane"
	}
}

func nmWiFiDevices() ([]string, error) {
	out, err := nmRun("-t", "-f", "DEVICE,TYPE", "device")
	if err != nil {
		return nil, err
	}
	var devs []string
	for _, line := range strings.Split(out, "\n") {
		fields := nmSplitTerse(line)
		if len(fields) >= 2 && strings.TrimSpace(fields[1]) == "wifi" && strings.TrimSpace(fields[0]) != "" {
			devs = append(devs, strings.TrimSpace(fields[0]))
		}
	}
	return devs, nil
}

func nmInspectWiFiPowerSave() (string, error) {
	var sb strings.Builder
	sb.WriteString("=== 1. Ustawienia globalne (NetworkManager) ===\n")

	confFiles := []string{"/etc/NetworkManager/NetworkManager.conf"}
	if extra, err := filepath.Glob("/etc/NetworkManager/conf.d/*.conf"); err == nil {
		sort.Strings(extra)
		confFiles = append(confFiles, extra...)
	}

	foundGlobal := false
	for _, filePath := range confFiles {
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}
		section := ""
		for idx, rawLine := range strings.Split(string(data), "\n") {
			line := strings.TrimSpace(rawLine)
			if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
				continue
			}
			if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
				section = strings.TrimSpace(line[1 : len(line)-1])
				continue
			}
			if section == "connection" && strings.HasPrefix(line, "wifi.powersave") {
				eqParts := strings.SplitN(line, "=", 2)
				if len(eqParts) == 2 && strings.TrimSpace(eqParts[0]) == "wifi.powersave" {
					val := strings.Fields(strings.TrimSpace(eqParts[1]))
					vStr := ""
					if len(val) > 0 {
						vStr = val[0]
					}
					fmt.Fprintf(&sb, "  %s:%d -> wifi.powersave = %s (%s)\n",
						filePath, idx+1, vStr, nmWiFiPowerSaveValueText(vStr))
					foundGlobal = true
				}
			}
		}
	}
	if !foundGlobal {
		sb.WriteString("  Brak wpisu wifi.powersave (używana wartość domyślna).\n")
	}

	sb.WriteString("\n=== 2. Profile połączeń Wi-Fi ===\n")
	out, err := nmRun("-t", "-f", "NAME,TYPE", "connection", "show")
	foundProfiles := false
	if err == nil {
		for _, line := range strings.Split(out, "\n") {
			fields := nmSplitTerse(line)
			if len(fields) >= 2 && fields[1] == "802-11-wireless" {
				pName := fields[0]
				pVal, _ := nmRun("-g", "802-11-wireless.powersave", "connection", "show", pName)
				pVal = strings.TrimSpace(pVal)
				fmt.Fprintf(&sb, "  %s: 802-11-wireless.powersave = %s (%s)\n",
					pName, pVal, nmWiFiPowerSaveValueText(pVal))
				foundProfiles = true
			}
		}
	}
	if !foundProfiles {
		sb.WriteString("  Brak zapisanych profili Wi-Fi.\n")
	}

	sb.WriteString("\n=== 3. Stan karty w tej chwili (iw) ===\n")
	devs, devErr := nmWiFiDevices()
	if devErr != nil || len(devs) == 0 {
		sb.WriteString("  Nie znaleziono interfejsów Wi-Fi.\n")
	} else {
		for _, d := range devs {
			iwOut, iwErr := execShell(fmt.Sprintf("iw dev %s get power_save 2>/dev/null", shellQuote(d)), 5)
			state := strings.TrimSpace(strings.TrimPrefix(iwOut, "Power save:"))
			if iwErr != nil || state == "" {
				state = "brak danych (sprawdź pakiet iw)"
			}
			fmt.Fprintf(&sb, "  %s: %s\n", d, state)
		}
	}

	sb.WriteString("\nUwaga: interfejsy przewodowe (Ethernet) nie obsługują oszczędzania energii Wi-Fi.\n")
	return strings.TrimSpace(sb.String()), nil
}

func nmSetWiFiPowerSave(enable bool) (string, error) {
	val := "2"
	iwState := "off"
	modeLabel := "wyłączone"
	if enable {
		val = "3"
		iwState = "on"
		modeLabel = "włączone"
	}

	confPath := "/etc/NetworkManager/conf.d/wifi-powersave.conf"
	content := fmt.Sprintf("[connection]\nwifi.powersave = %s\n", val)

	innerScript := fmt.Sprintf(
		"mkdir -p /etc/NetworkManager/conf.d && printf %s > %s && systemctl restart NetworkManager && for d in $(nmcli -t -f DEVICE,TYPE device | awk -F: '$2==\"wifi\" {print $1}'); do iw dev \"$d\" set power_save %s 2>/dev/null || true; done",
		shellQuote(content), shellQuote(confPath), shellQuote(iwState),
	)
	out, err := execShell("pkexec sh -c "+shellQuote(innerScript), 25)

	afterReport, _ := nmInspectWiFiPowerSave()
	var sb strings.Builder
	fmt.Fprintf(&sb, "Ustawiono oszczędzanie energii Wi-Fi: %s (wifi.powersave = %s)\n", modeLabel, val)
	if strings.TrimSpace(out) != "" {
		sb.WriteString(out + "\n")
	}
	if afterReport != "" {
		sb.WriteString("\n" + afterReport)
	}
	return strings.TrimSpace(sb.String()), err
}

// nmListWiFiProfileNames zwraca nazwy zapisanych profili Wi-Fi (802-11-wireless).
func nmListWiFiProfileNames() ([]string, error) {
	out, err := nmRun("-t", "-f", "NAME,TYPE", "connection", "show")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		fields := nmSplitTerse(line)
		if len(fields) >= 2 && strings.TrimSpace(fields[1]) == "802-11-wireless" && strings.TrimSpace(fields[0]) != "" {
			names = append(names, strings.TrimSpace(fields[0]))
		}
	}
	return names, nil
}

// nmActiveWiFiProfileName zwraca nazwę aktualnie aktywnego profilu Wi-Fi.
func nmActiveWiFiProfileName() (string, error) {
	out, err := nmRun("-t", "-f", "NAME,TYPE", "connection", "show", "--active")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		fields := nmSplitTerse(line)
		if len(fields) >= 2 && strings.TrimSpace(fields[1]) == "802-11-wireless" && strings.TrimSpace(fields[0]) != "" {
			return strings.TrimSpace(fields[0]), nil
		}
	}
	return "", fmt.Errorf("brak aktywnego połączenia Wi-Fi")
}

// nmReapplyWiFiProfile przeładowuje profil Wi-Fi, aby zmiany weszły w życie.
func nmReapplyWiFiProfile(profile string) (string, error) {
	return nmRunPrivileged("connection", "up", profile)
}

// nmSetWiFiRadio włącza lub wyłącza radio Wi-Fi.
func nmSetWiFiRadio(on bool) (string, error) {
	state := "off"
	if on {
		state = "on"
	}
	out, err := nmRun("radio", "wifi", state)
	if err != nil {
		return nmRunPrivileged("radio", "wifi", state)
	}
	return out, nil
}

// nmRestartWiFi wyłącza i ponownie włącza radio Wi-Fi.
func nmRestartWiFi() (string, error) {
	if _, err := nmSetWiFiRadio(false); err != nil {
		return "", err
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := nmSetWiFiRadio(true); err != nil {
		return "", err
	}
	return "Zrestartowano radio Wi-Fi (off -> on).", nil
}

// nmSetWiFiSecurityMode przełącza profil między WPA2 (wpa-psk) a WPA3 (sae).
func nmSetWiFiSecurityMode(profile string, wpa3 bool) (string, error) {
	keyMgmt := "wpa-psk"
	label := "WPA2 (wpa-psk)"
	if wpa3 {
		keyMgmt = "sae"
		label = "WPA3 (sae)"
	}
	if _, err := nmRunPrivileged("connection", "modify", profile, "802-11-wireless-security.key-mgmt", keyMgmt); err != nil {
		return "", err
	}
	_, upErr := nmReapplyWiFiProfile(profile)
	if upErr != nil {
		return fmt.Sprintf("Ustawiono zabezpieczenia %s dla %q, ale reaktywacja nie powiodła się: %v", label, profile, upErr), upErr
	}
	return fmt.Sprintf("Ustawiono zabezpieczenia %s dla profilu %q i przeładowano połączenie.", label, profile), nil
}

// nmSetWiFiBand ustawia pasmo: "a" (5 GHz), "bg" (2.4 GHz) lub "" (auto).
func nmSetWiFiBand(profile, band string) (string, error) {
	band = strings.TrimSpace(strings.ToLower(band))
	if band != "a" && band != "bg" && band != "" {
		return "", fmt.Errorf("nieprawidłowe pasmo: %q (użyj 'a' dla 5 GHz, 'bg' dla 2,4 GHz lub puste dla Auto)", band)
	}
	if _, err := nmRunPrivileged("connection", "modify", profile, "802-11-wireless.band", band); err != nil {
		return "", err
	}
	label := "Auto"
	if band == "a" {
		label = "5 GHz (a)"
	} else if band == "bg" {
		label = "2,4 GHz (bg)"
	}
	_, upErr := nmReapplyWiFiProfile(profile)
	if upErr != nil {
		return fmt.Sprintf("Ustawiono pasmo %s dla %q, ale reaktywacja nie powiodła się: %v", label, profile, upErr), upErr
	}
	return fmt.Sprintf("Ustawiono pasmo %s dla profilu %q i przeładowano połączenie.", label, profile), nil
}

// nmSetWiFiAutoconnectPriority ustawia priorytet automatycznego łączenia.
func nmSetWiFiAutoconnectPriority(profile string, priority int) (string, error) {
	if _, err := nmRunPrivileged("connection", "modify", profile, "connection.autoconnect-priority", strconv.Itoa(priority)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Ustawiono autoconnect-priority = %d dla profilu %q.", priority, profile), nil
}

// nmSetWiFiClonedMAC ustawia randomizację MAC: "permanent", "random" lub "stable".
func nmSetWiFiClonedMAC(profile, mode string) (string, error) {
	mode = strings.TrimSpace(strings.ToLower(mode))
	if mode != "permanent" && mode != "random" && mode != "stable" {
		return "", fmt.Errorf("nieprawidłowy tryb MAC: %q (użyj permanent, random lub stable)", mode)
	}
	if _, err := nmRunPrivileged("connection", "modify", profile, "802-11-wireless.cloned-mac-address", mode); err != nil {
		return "", err
	}
	_, upErr := nmReapplyWiFiProfile(profile)
	if upErr != nil {
		return fmt.Sprintf("Ustawiono cloned-mac-address=%s dla %q, ale reaktywacja nie powiodła się: %v", mode, profile, upErr), upErr
	}
	return fmt.Sprintf("Ustawiono cloned-mac-address=%s dla profilu %q i przeładowano połączenie.", mode, profile), nil
}

// nmSetWiFiMetered oznacza połączenie jako limitowane: "yes", "no" lub "unknown".
func nmSetWiFiMetered(profile, mode string) (string, error) {
	mode = strings.TrimSpace(strings.ToLower(mode))
	if mode != "yes" && mode != "no" && mode != "unknown" {
		return "", fmt.Errorf("nieprawidłowy tryb metered: %q (użyj yes, no lub unknown)", mode)
	}
	if _, err := nmRunPrivileged("connection", "modify", profile, "connection.metered", mode); err != nil {
		return "", err
	}
	return fmt.Sprintf("Ustawiono connection.metered=%s dla profilu %q.", mode, profile), nil
}

// nmSetWiFiBSSID przypina profil do konkretnego punktu dostępowego (pusty string = usuwa przypięcie).
func nmSetWiFiBSSID(profile, bssid string) (string, error) {
	bssid = strings.ToUpper(strings.TrimSpace(bssid))
	if _, err := nmRunPrivileged("connection", "modify", profile, "802-11-wireless.bssid", bssid); err != nil {
		return "", err
	}
	label := bssid
	if label == "" {
		label = "brak (usunięto przypięcie)"
	}
	_, upErr := nmReapplyWiFiProfile(profile)
	if upErr != nil {
		return fmt.Sprintf("Ustawiono BSSID=%s dla %q, ale reaktywacja nie powiodła się: %v", label, profile, upErr), upErr
	}
	return fmt.Sprintf("Ustawiono BSSID=%s dla profilu %q i przeładowano połączenie.", label, profile), nil
}

// nmSetWiFiDNS ustawia ręczny DNS (np. "1.1.1.1 1.0.0.1") lub przywraca automatyczny (pusty string).
func nmSetWiFiDNS(profile, dns string) (string, error) {
	dns = strings.TrimSpace(dns)
	var err error
	var label string
	if dns == "" {
		_, err = nmRunPrivileged("connection", "modify", profile, "ipv4.dns", "", "ipv4.ignore-auto-dns", "no")
		label = "automatyczny (DHCP)"
	} else {
		_, err = nmRunPrivileged("connection", "modify", profile, "ipv4.dns", dns, "ipv4.ignore-auto-dns", "yes")
		label = dns + " (ignore-auto-dns=yes)"
	}
	if err != nil {
		return "", err
	}
	_, upErr := nmReapplyWiFiProfile(profile)
	if upErr != nil {
		return fmt.Sprintf("Ustawiono DNS (%s) dla %q, ale reaktywacja nie powiodła się: %v", label, profile, upErr), upErr
	}
	return fmt.Sprintf("Ustawiono DNS (%s) dla profilu %q i przeładowano połączenie.", label, profile), nil
}

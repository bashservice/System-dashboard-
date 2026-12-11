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

	cmd := exec.Command("pkexec", "tar", "-czf", "-", "-C", nmSystemConnectionsDir, ".")
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("tworzenie kopii nie powiodło się: %w", err)
	}
	if err := os.WriteFile(dest, data, 0o600); err != nil {
		return "", err
	}
	return fmt.Sprintf("Zapisano kopię profili NetworkManager:\n%s\nRozmiar: %d bajtów", dest, len(data)), nil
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

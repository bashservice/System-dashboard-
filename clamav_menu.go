package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type clamMenuEntry struct {
	id          string
	title       string
	description string
	danger      bool
	run         func(*model) (string, error)
}

type clamActionDoneMsg struct {
	title  string
	output string
	err    error
}

func clamMenuEntries() []clamMenuEntry {
	return []clamMenuEntry{
		{
			id:          "clam_diag",
			title:       "Diagnostyka ClamAV i logów",
			description: "Sprawdza clamscan, freshclam, użytkownika clamav, logi i usługę",
			run: func(_ *model) (string, error) {
				return clamInspectSetup()
			},
		},
		{
			id:          "clam_install",
			title:       "Zainstaluj clamav i clamav-freshclam",
			description: "pkexec apt-get update && apt-get install -y clamav clamav-freshclam",
			danger:      true,
			run: func(_ *model) (string, error) {
				if !hasBin("apt-get") {
					return "", fmt.Errorf("nie wykryto apt-get (wymagany system Debian/Ubuntu)")
				}
				return execShell("pkexec sh -c 'LC_ALL=C DEBIAN_FRONTEND=noninteractive apt-get update && LC_ALL=C DEBIAN_FRONTEND=noninteractive apt-get install -y clamav clamav-freshclam'", 180)
			},
		},
		{
			id:          "clam_fix_freshclam",
			title:       "Napraw logi i uruchom freshclam",
			description: "Ustawia clamav:clamav na /var/log/clamav/freshclam.log i uruchamia freshclam",
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamFixLogAndRunFreshclam()
			},
		},
		{
			id:          "clam_enable_svc",
			title:       "Włącz usługę clamav-freshclam",
			description: "pkexec systemctl enable --now clamav-freshclam",
			danger:      true,
			run: func(_ *model) (string, error) {
				return execShell("pkexec sh -c 'systemctl enable --now clamav-freshclam && systemctl status clamav-freshclam --no-pager'", 30)
			},
		},
		{
			id:          "clam_timer_check",
			title:       "Harmonogram: sprawdź timery i cron",
			description: "Listuje timery systemd, wpisy cron oraz stan clamav-home-scan.timer",
			run: func(_ *model) (string, error) {
				return clamInspectSchedule()
			},
		},
		{
			id:          "clam_timer_1700",
			title:       "Harmonogram: ustaw skan /home (17:00)",
			description: "Tworzy clamav-home-scan.service i .timer na 17:00 codziennie",
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamSetupDailyHomeScan("17", "00")
			},
		},
		{
			id:          "clam_timer_0200",
			title:       "Harmonogram: ustaw skan /home (02:00)",
			description: "Tworzy clamav-home-scan.service i .timer na 02:00 codziennie",
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamSetupDailyHomeScan("02", "00")
			},
		},
		{
			id:          "clam_scan_home_internet",
			title:       "Skan /home/internet (baza + clamscan)",
			description: "Aktualizuje ~/.clamtk/db i skanuje /home/internet z zapisem logu",
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamRunHomeInternetScan()
			},
		},
		{
			id:          "clam_last_logs",
			title:       "Ostatnie logi ClamAV",
			description: "Podgląd ostatnich linii z /var/log/clamav/*.log",
			run: func(_ *model) (string, error) {
				return execShell("tail -n 35 /var/log/clamav/*.log 2>/dev/null || echo 'Brak plików logów w /var/log/clamav'", 5)
			},
		},
	}
}

func runClamEntryAsync(entry clamMenuEntry, mCopy model) tea.Cmd {
	return func() tea.Msg {
		out, err := entry.run(&mCopy)
		return clamActionDoneMsg{
			title:  entry.title,
			output: out,
			err:    err,
		}
	}
}

func clamInspectSetup() (string, error) {
	var sb strings.Builder
	sb.WriteString("=== Narzędzia ClamAV ===\n")
	for _, bin := range []string{"clamscan", "freshclam", "sigtool"} {
		if path, err := exec.LookPath(bin); err == nil {
			fmt.Fprintf(&sb, "  OK: %s (%s)\n", bin, path)
		} else {
			fmt.Fprintf(&sb, "  BRAK: %s\n", bin)
		}
	}

	if _, err := execShell("id clamav >/dev/null 2>&1", 3); err == nil {
		sb.WriteString("  OK: użytkownik systemowy clamav istnieje\n")
	} else {
		sb.WriteString("  UWAGA: użytkownik clamav nie istnieje\n")
	}

	sb.WriteString("\n=== Katalog i plik logu freshclam ===\n")
	logDir := "/var/log/clamav"
	logFile := filepath.Join(logDir, "freshclam.log")
	if info, err := os.Stat(logDir); err == nil && info.IsDir() {
		sb.WriteString("  OK: katalog /var/log/clamav istnieje\n")
	} else {
		sb.WriteString("  BRAK: katalog /var/log/clamav\n")
	}
	if _, err := os.Stat(logFile); err == nil {
		owner, _ := execShell(fmt.Sprintf("stat -c '%%U:%%G (%%a)' %s 2>/dev/null", shellQuote(logFile)), 3)
		fmt.Fprintf(&sb, "  OK: %s — %s\n", logFile, owner)
	} else {
		sb.WriteString("  BRAK: /var/log/clamav/freshclam.log\n")
	}

	sb.WriteString("\n=== Usługa clamav-freshclam ===\n")
	if hasBin("systemctl") {
		if _, err := execShell("systemctl is-active --quiet clamav-freshclam", 4); err == nil {
			sb.WriteString("  OK: usługa clamav-freshclam działa\n")
		} else {
			sb.WriteString("  INFO: usługa clamav-freshclam nie działa\n")
		}
	}

	if hasBin("clamscan") {
		ver, _ := execShell("clamscan --version", 4)
		if ver != "" {
			fmt.Fprintf(&sb, "\n=== Wersja skanera ===\n  %s\n", ver)
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

func clamFixLogAndRunFreshclam() (string, error) {
	if !hasBin("freshclam") {
		return "", fmt.Errorf("nie znaleziono polecenia freshclam")
	}
	script := "id clamav >/dev/null 2>&1 || { echo 'Brak użytkownika clamav'; exit 1; }; " +
		"mkdir -p /var/log/clamav && touch /var/log/clamav/freshclam.log && " +
		"chown clamav:clamav /var/log/clamav /var/log/clamav/freshclam.log && " +
		"chmod 755 /var/log/clamav && chmod 640 /var/log/clamav/freshclam.log && " +
		"freshclam"
	return execShell("pkexec sh -c "+shellQuote(script), 120)
}

func clamInspectSchedule() (string, error) {
	var sb strings.Builder
	sb.WriteString("=== Timery systemd (clam / scan) ===\n")
	if hasBin("systemctl") {
		tOut, _ := execShell("systemctl list-timers --all --no-pager 2>/dev/null | grep -Ei 'clam|scan' || echo 'Brak timerów clam/scan'", 6)
		sb.WriteString(tOut + "\n")
	} else {
		sb.WriteString("Brak systemctl.\n")
	}

	sb.WriteString("\n=== Wpisy cron (clamscan / clamdscan) ===\n")
	cOut, _ := execShell("grep -RniE 'clamscan|clamdscan' /etc/crontab /etc/cron.d /etc/cron.hourly /etc/cron.daily /etc/cron.weekly /etc/cron.monthly /var/spool/cron/crontabs 2>/dev/null || echo 'Brak wpisów cron'", 6)
	sb.WriteString(cOut + "\n")

	sb.WriteString("\n=== Stan clamav-home-scan.timer ===\n")
	if hasBin("systemctl") {
		if _, err := execShell("systemctl list-unit-files --type=timer --no-legend 2>/dev/null | grep -q '^clamav-home-scan.timer'", 5); err == nil {
			stOut, _ := execShell("systemctl status clamav-home-scan.timer --no-pager 2>&1 || true", 5)
			sb.WriteString(stOut + "\n")
		} else {
			sb.WriteString("Timer clamav-home-scan.timer nie jest zainstalowany.\n")
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

func clamSetupDailyHomeScan(hour, minute string) (string, error) {
	if !hasBin("clamscan") {
		return "", fmt.Errorf("nie znaleziono clamscan; zainstaluj ClamAV przed ustawieniem harmonogramu")
	}
	if info, err := os.Stat("/home"); err != nil || !info.IsDir() {
		return "", fmt.Errorf("nie znaleziono katalogu /home")
	}
	if _, err := os.Stat("/etc/systemd/system/clamav-home-scan.service"); err == nil {
		return "", fmt.Errorf("plik /etc/systemd/system/clamav-home-scan.service już istnieje (nie nadpisuję)")
	}
	if _, err := os.Stat("/etc/systemd/system/clamav-home-scan.timer"); err == nil {
		return "", fmt.Errorf("plik /etc/systemd/system/clamav-home-scan.timer już istnieje (nie nadpisuję)")
	}

	serviceBody := "[Unit]\nDescription=ClamAV scan of /home\n\n[Service]\nType=oneshot\nExecStart=/usr/bin/clamscan --recursive --infected --log=/var/log/clamav/home-scan.log /home\n"
	timerBody := fmt.Sprintf("[Unit]\nDescription=Daily ClamAV scan of /home\n\n[Timer]\nOnCalendar=*-*-* %s:%s:00\nPersistent=true\nUnit=clamav-home-scan.service\n\n[Install]\nWantedBy=timers.target\n", hour, minute)

	cmdStr := fmt.Sprintf(
		"printf %%s %s > /etc/systemd/system/clamav-home-scan.service && "+
			"printf %%s %s > /etc/systemd/system/clamav-home-scan.timer && "+
			"mkdir -p /var/log/clamav && touch /var/log/clamav/home-scan.log && "+
			"chmod 755 /var/log/clamav && chmod 640 /var/log/clamav/home-scan.log && "+
			"systemctl daemon-reload && systemctl enable --now clamav-home-scan.timer && "+
			"systemctl list-timers clamav-home-scan.timer --no-pager",
		shellQuote(serviceBody), shellQuote(timerBody),
	)
	out, err := execShell("pkexec sh -c "+shellQuote(cmdStr), 30)
	if err != nil {
		return out, err
	}
	return fmt.Sprintf("Ustawiono codzienny skan /home o %s:%s.\nLog skanu: /var/log/clamav/home-scan.log\n\n%s", hour, minute, out), nil
}

func clamNewestDBModTime(dbDir string) int64 {
	var newest int64
	_ = filepath.Walk(dbDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		switch filepath.Ext(info.Name()) {
		case ".cld", ".cvd", ".cud":
			if mt := info.ModTime().Unix(); mt > newest {
				newest = mt
			}
		}
		return nil
	})
	return newest
}

func clamLatestInfectedScanTime(historyDir string) int64 {
	var latest int64
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		full := filepath.Join(historyDir, e.Name())
		data, rErr := os.ReadFile(full)
		if rErr != nil {
			continue
		}
		if strings.Contains(string(data), "Infected files:") {
			if info, sErr := os.Stat(full); sErr == nil {
				if mt := info.ModTime().Unix(); mt > latest {
					latest = mt
				}
			}
		}
	}
	return latest
}

func clamRunHomeInternetScan() (string, error) {
	const homeDir = "/home/internet"
	dbDir := filepath.Join(homeDir, ".clamtk", "db")
	historyDir := filepath.Join(homeDir, ".clamtk", "history")
	checkLog := filepath.Join(historyDir, "startup-check.log")
	lockPath := filepath.Join(homeDir, ".clamtk", "startup-check.lock")

	_ = os.MkdirAll(historyDir, 0o755)
	appendCheckLog := func(msg string) {
		line := fmt.Sprintf("[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
		if f, err := os.OpenFile(checkLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			_, _ = f.WriteString(line)
			_ = f.Close()
		}
	}

	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return "", fmt.Errorf("nie można otworzyć pliku blokady %s: %w", lockPath, err)
	}
	defer lockFile.Close()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "Inna instancja skanu /home/internet już działa (blokada flock); pominięto.", nil
	}
	defer func() {
		_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
	}()

	var report strings.Builder
	logNote := func(msg string) {
		appendCheckLog(msg)
		report.WriteString(msg + "\n")
	}

	for i := 0; i < 30; i++ {
		if _, err := execShell("pgrep -x freshclam >/dev/null 2>&1", 2); err != nil {
			break
		}
		time.Sleep(2 * time.Second)
	}

	if _, err := execShell("pgrep -x freshclam >/dev/null 2>&1", 2); err == nil {
		logNote("freshclam nadal działa; pomijam aktualizację.")
	} else if hasBin("freshclam") {
		logNote("Sprawdzam aktualizacje sygnatur dla /home/internet/.clamtk/db...")
		fcOut, fcErr := execShell(fmt.Sprintf("/usr/bin/freshclam --datadir=%s --log=%s",
			shellQuote(dbDir), shellQuote(filepath.Join(dbDir, "freshclam.log"))), 90)
		if fcErr != nil {
			logNote("freshclam zgłosił uwagę/błąd; użyję dostępnej bazy.")
		}
		if strings.TrimSpace(fcOut) != "" {
			report.WriteString(fcOut + "\n")
		}
	}

	dbTime := clamNewestDBModTime(dbDir)
	if dbTime == 0 {
		msg := fmt.Sprintf("Nie znaleziono plików bazy sygnatur w %s; przerywam.", dbDir)
		logNote(msg)
		return report.String(), fmt.Errorf("%s", msg)
	}

	lastScanTime := clamLatestInfectedScanTime(historyDir)
	if lastScanTime > dbTime {
		logNote("Istnieje ukończony skan nowszy niż baza sygnatur; pomijam skanowanie.")
		return strings.TrimSpace(report.String()), nil
	}

	if _, err := execShell("pgrep -x clamscan >/dev/null 2>&1", 2); err == nil {
		logNote("clamscan już działa; pomijam dublowanie skanu.")
		return strings.TrimSpace(report.String()), nil
	}

	scanLog := filepath.Join(historyDir, time.Now().Format("Jan-02-2006")+".log")
	logNote("Brak skanu nowszego niż baza; uruchamiam skan /home/internet...")

	scanCmd := fmt.Sprintf(
		"/usr/bin/clamscan "+
			"--exclude-dir=/home/internet/.clamtk/viruses "+
			"--exclude-dir=smb4k "+
			"--exclude-dir=/run/user/internet/gvfs "+
			"--exclude-dir=/home/internet/.gvfs "+
			"--exclude-dir=.thunderbird "+
			"--exclude-dir=.mozilla-thunderbird "+
			"--exclude-dir=.evolution "+
			"--exclude-dir=Mail "+
			"--exclude-dir=kmail "+
			"--database=%s -i --detect-pua -r %s --log=%s",
		shellQuote(dbDir), shellQuote(homeDir), shellQuote(scanLog),
	)
	scanOut, scanErr := execShell(scanCmd, 300)
	if strings.TrimSpace(scanOut) != "" {
		report.WriteString(scanOut + "\n")
	}

	if data, rErr := os.ReadFile(scanLog); rErr == nil && strings.Contains(string(data), "Infected files:") {
		logNote(fmt.Sprintf("Skan zakończony (kod %v). Log: %s", scanErr, scanLog))
	} else {
		logNote(fmt.Sprintf("Nie znaleziono podsumowania skanu; sprawdź log: %s", scanLog))
	}

	return strings.TrimSpace(report.String()), scanErr
}

func renderClamSubmenuPopup(m model, paneW int) string {
	items := clamMenuEntries()
	boxW := paneW - 4
	if boxW < 38 {
		boxW = 38
	}
	if boxW > 66 {
		boxW = 66
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Width(boxW).
		Render(" CLAMAV (PODMENU) "))

	for i, it := range items {
		tag := ""
		if it.danger {
			tag = " [!]"
		}
		txt := " " + it.title + tag
		runes := []rune(txt)
		if len(runes) > boxW {
			txt = string(runes[:boxW-1]) + "…"
		} else {
			txt += strings.Repeat(" ", boxW-len(runes))
		}
		if i == m.clamMenuIdx {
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
	if m.clamMenuIdx >= 0 && m.clamMenuIdx < len(items) {
		desc = " " + items[m.clamMenuIdx].description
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

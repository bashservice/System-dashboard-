package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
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

type clamInputKind string

const (
	clamInputNone clamInputKind = ""
	clamInputDir  clamInputKind = "dir"
	clamInputFile clamInputKind = "file"
)

func clamDefaultProfileDBDir() string {
	const internetDB = "/home/internet/.clamtk/db"
	if info, err := os.Stat(internetDB); err == nil && info.IsDir() {
		return internetDB
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".clamtk", "db")
	}
	return internetDB
}

func clamFreshclamSubmenuEntries() []clamMenuEntry {
	return clamTargetSubmenuEntries()
}

func clamTargetSubmenuEntries() []clamMenuEntry {
	defDB := clamDefaultProfileDBDir()
	return []clamMenuEntry{
		{
			id:          "clam_scan_home_internet",
			title:       "Domyślnie: /home/internet (baza + skan)",
			description: "Aktualizuje ~/.clamtk/db i skanuje /home/internet z zapisem logu",
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamRunHomeInternetScan()
			},
		},
		{
			id:          "clam_fc_pick_dir",
			title:       "Katalog (wybierz ścieżkę)",
			description: "Wpisz ścieżkę katalogu dla freshclam --datadir lub skanu clamscan -r",
			danger:      true,
			run: func(m *model) (string, error) {
				m.clamInputKind = clamInputDir
				m.clamInputBuf = defDB
				m.promptMsg = "ClamAV [KATALOG]: wpisz ścieżkę i naciśnij [Enter] ([Esc] anuluj)"
				return "Wpisz ścieżkę katalogu w dolnym pasku.", nil
			},
		},
		{
			id:          "clam_fc_pick_file",
			title:       "Jeden plik (wybierz ścieżkę)",
			description: "Wpisz ścieżkę pliku (.cvd/.cld dla freshclam lub plik do clamscan)",
			danger:      true,
			run: func(m *model) (string, error) {
				m.clamInputKind = clamInputFile
				m.clamInputBuf = filepath.Join(defDB, "main.cvd")
				m.promptMsg = "ClamAV [JEDEN PLIK]: wpisz ścieżkę pliku i naciśnij [Enter] ([Esc] anuluj)"
				return "Wpisz ścieżkę pliku w dolnym pasku.", nil
			},
		},
	}
}

func clamMenuEntries() []clamMenuEntry {
	defDB := clamDefaultProfileDBDir()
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
			id:          "clam_scan_logs_report",
			title:       "Raport skanowań z logów",
			description: "Podsumowanie wykonanych skanów, celów, plików i wykryć z logów ClamAV/ClamTk",
			run: func(_ *model) (string, error) {
				return clamScanLogsReport()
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
			id:          "clam_freshclam_sub",
			title:       "Skan / katalog / plik ▸",
			description: "Domyślnie /home/internet (baza: " + defDB + "); wybór: katalog lub jeden plik",
			run: func(m *model) (string, error) {
				m.clamFreshclamMenuOpen = true
				m.clamFreshclamMenuIdx = 0
				m.promptMsg = "Skan / cel: [↑/↓] wybierz (/home/internet / katalog / jeden plik), [Enter] uruchom, [Esc] wstecz"
				return "Otwarto podmenu skanu i celów.", nil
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

func clamRunFreshclamProfileDir() (string, error) {
	if !hasBin("freshclam") {
		return "", fmt.Errorf("nie znaleziono polecenia freshclam")
	}
	dbDir := clamDefaultProfileDBDir()
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return "", fmt.Errorf("nie można utworzyć katalogu profilowego %s: %w", dbDir, err)
	}
	logPath := filepath.Join(dbDir, "freshclam.log")
	cmd := fmt.Sprintf("/usr/bin/freshclam --datadir=%s --log=%s", clamShellQuote(dbDir), clamShellQuote(logPath))
	out, err := execShell(cmd, 120)
	if out == "" {
		out = fmt.Sprintf("Katalog profilowy: %s\nLog: %s", dbDir, logPath)
	} else {
		out = fmt.Sprintf("Katalog profilowy: %s\nLog: %s\n\n%s", dbDir, logPath, out)
	}
	return out, err
}

func clamScanTarget(targetPath string, isDir bool) (string, error) {
	if !hasBin("clamscan") {
		return "", fmt.Errorf("nie znaleziono polecenia clamscan")
	}
	trimmed := strings.TrimSpace(targetPath)
	if trimmed == "" {
		return "", fmt.Errorf("nie podano ścieżki")
	}
	if _, err := os.Stat(trimmed); err != nil {
		return "", fmt.Errorf("ścieżka nie istnieje (%s): %w", trimmed, err)
	}

	dbDir := clamDefaultProfileDBDir()
	var args []string
	args = append(args, "/usr/bin/clamscan")
	if info, err := os.Stat(dbDir); err == nil && info.IsDir() {
		args = append(args, "--database="+clamShellQuote(dbDir))
	}
	args = append(args, "-i", "--detect-pua")
	if isDir {
		args = append(args, "-r")
	}
	args = append(args, clamShellQuote(trimmed))

	cmd := strings.Join(args, " ")
	out, err := execShell(cmd, 300)
	modeLbl := "jeden plik"
	if isDir {
		modeLbl = "katalog (-r)"
	}
	header := fmt.Sprintf("Tryb skanowania: %s\nCel: %s\nBaza sygnatur: %s", modeLbl, trimmed, dbDir)
	if strings.TrimSpace(out) == "" {
		return header, err
	}
	return header + "\n\n" + out, err
}

func clamRunFreshclamTarget(targetPath string, isDir bool) (string, error) {
	return clamScanTarget(targetPath, isDir)
}

type scanLogSummary struct {
	logPath       string
	modTime       time.Time
	scannedTarget string
	scannedFiles  string
	infectedFiles string
	summaryLines  []string
	scannedItems  []string
}

func parseScanLogFile(path string) (scanLogSummary, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return scanLogSummary{}, false
	}
	data, rErr := os.ReadFile(path)
	if rErr != nil {
		return scanLogSummary{}, false
	}
	text := string(data)
	if !strings.Contains(text, "SCAN SUMMARY") &&
		!strings.Contains(text, "Scanned files:") &&
		!strings.Contains(text, "Infected files:") &&
		!strings.Contains(text, "Scanning ") {
		return scanLogSummary{}, false
	}

	sum := scanLogSummary{
		logPath: path,
		modTime: info.ModTime(),
	}

	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for _, ln := range lines {
		tr := strings.TrimSpace(ln)
		if tr == "" {
			continue
		}
		if strings.Contains(tr, "Scanning ") {
			idx := strings.Index(tr, "Scanning ")
			target := strings.TrimSpace(tr[idx+len("Scanning "):])
			if target != "" {
				if sum.scannedTarget == "" {
					sum.scannedTarget = target
				}
				if len(sum.scannedItems) < 12 {
					sum.scannedItems = append(sum.scannedItems, target)
				}
			}
		}
		if strings.HasPrefix(tr, "Scanned files:") {
			sum.scannedFiles = strings.TrimSpace(strings.TrimPrefix(tr, "Scanned files:"))
			sum.summaryLines = append(sum.summaryLines, tr)
		} else if strings.HasPrefix(tr, "Infected files:") {
			sum.infectedFiles = strings.TrimSpace(strings.TrimPrefix(tr, "Infected files:"))
			sum.summaryLines = append(sum.summaryLines, tr)
		} else if strings.HasPrefix(tr, "Data scanned:") ||
			strings.HasPrefix(tr, "Data read:") ||
			strings.HasPrefix(tr, "Time:") ||
			strings.HasPrefix(tr, "Start Date:") ||
			strings.HasPrefix(tr, "End Date:") ||
			strings.HasPrefix(tr, "Engine version:") {
			sum.summaryLines = append(sum.summaryLines, tr)
		}
	}
	return sum, true
}

func clamScanLogsReport() (string, error) {
	var patterns []string
	patterns = append(patterns, "/var/log/clamav/*.log")
	patterns = append(patterns, "/home/internet/.clamtk/history/*.log")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		patterns = append(patterns, filepath.Join(home, ".clamtk", "history", "*.log"))
	}

	seen := map[string]bool{}
	var logs []scanLogSummary
	for _, pat := range patterns {
		matches, _ := filepath.Glob(pat)
		for _, mPath := range matches {
			if seen[mPath] {
				continue
			}
			seen[mPath] = true
			if parsed, ok := parseScanLogFile(mPath); ok {
				logs = append(logs, parsed)
			}
		}
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].modTime.After(logs[j].modTime)
	})

	var sb strings.Builder
	sb.WriteString("=== RAPORT SKANOWAŃ Z LOGÓW ===\n")
	if len(logs) == 0 {
		sb.WriteString("Nie znaleziono wpisów skanowań w logach (/var/log/clamav/*.log, ~/.clamtk/history/*.log).\n")
	} else {
		fmt.Fprintf(&sb, "Znaleziono logów skanowań: %d\n\n", len(logs))
		for idx, it := range logs {
			if idx >= 15 {
				fmt.Fprintf(&sb, "... oraz %d starszych logów.\n", len(logs)-15)
				break
			}
			fmt.Fprintf(&sb, "[%d] Plik logu: %s\n", idx+1, it.logPath)
			fmt.Fprintf(&sb, "    Data modyfikacji: %s\n", it.modTime.Format("2006-01-02 15:04:05"))
			if it.scannedTarget != "" {
				fmt.Fprintf(&sb, "    Skanowany cel: %s\n", it.scannedTarget)
			}
			if len(it.scannedItems) > 0 {
				fmt.Fprintf(&sb, "    Skanowane pozycje (%d): %s\n", len(it.scannedItems), strings.Join(it.scannedItems, ", "))
			}
			if it.scannedFiles != "" {
				fmt.Fprintf(&sb, "    Zeskanowane pliki: %s\n", it.scannedFiles)
			}
			if it.infectedFiles != "" {
				fmt.Fprintf(&sb, "    Zainfekowane: %s\n", it.infectedFiles)
			}
			for _, sl := range it.summaryLines {
				if strings.HasPrefix(sl, "Scanned files:") || strings.HasPrefix(sl, "Infected files:") {
					continue
				}
				fmt.Fprintf(&sb, "    %s\n", sl)
			}
			sb.WriteString("\n")
		}
	}

	if hasBin("journalctl") {
		jOut, jErr := execShell("journalctl -u '*clam*' -n 20 --no-pager 2>/dev/null || true", 5)
		if jErr == nil && strings.TrimSpace(jOut) != "" && !strings.Contains(jOut, "-- No entries --") {
			sb.WriteString("=== Ostatnie wpisy journalctl (*clam*) ===\n")
			sb.WriteString(jOut + "\n")
		}
	}

	return strings.TrimSpace(sb.String()), nil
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

	sb.WriteString("\n=== Katalog profilowy bazy ===\n")
	fmt.Fprintf(&sb, "  Domyślny katalog profilowy: %s\n", clamDefaultProfileDBDir())

	sb.WriteString("\n=== Katalog i plik logu freshclam ===\n")
	logDir := "/var/log/clamav"
	logFile := filepath.Join(logDir, "freshclam.log")
	if info, err := os.Stat(logDir); err == nil && info.IsDir() {
		sb.WriteString("  OK: katalog /var/log/clamav istnieje\n")
	} else {
		sb.WriteString("  BRAK: katalog /var/log/clamav\n")
	}
	if _, err := os.Stat(logFile); err == nil {
		owner, _ := execShell(fmt.Sprintf("stat -c '%%U:%%G (%%a)' %s 2>/dev/null", clamShellQuote(logFile)), 3)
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
	return execShell("pkexec sh -c "+clamShellQuote(script), 120)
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
		clamShellQuote(serviceBody), clamShellQuote(timerBody),
	)
	out, err := execShell("pkexec sh -c "+clamShellQuote(cmdStr), 30)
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
			clamShellQuote(dbDir), clamShellQuote(filepath.Join(dbDir, "freshclam.log"))), 90)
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
		clamShellQuote(dbDir), clamShellQuote(homeDir), clamShellQuote(scanLog),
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

func renderClamPopupList(header string, items []clamMenuEntry, selectedIdx int, paneW int) string {
	boxW := paneW - 4
	if boxW < 38 {
		boxW = 38
	}
	if boxW > 68 {
		boxW = 68
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Width(boxW).
		Render(header))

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
		if i == selectedIdx {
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
	if selectedIdx >= 0 && selectedIdx < len(items) {
		desc = " " + items[selectedIdx].description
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

func renderClamSubmenuPopup(m model, paneW int) string {
	if m.clamFreshclamMenuOpen {
		return renderClamPopupList(" SKAN / KATALOG / PLIK ", clamTargetSubmenuEntries(), m.clamFreshclamMenuIdx, paneW)
	}
	return renderClamPopupList(" CLAMAV (PODMENU) ", clamMenuEntries(), m.clamMenuIdx, paneW)
}

func clamShellQuote(s string) string {
	return strconv.Quote(s)
}


type clamPickerEntry struct {
	name     string
	fullPath string
	isDir    bool
	isParent bool
}

func clamPickerStartDir(startDir string) string {
	t := strings.TrimSpace(startDir)
	if t != "" {
		if info, err := os.Stat(t); err == nil {
			if info.IsDir() {
				return t
			}
			return filepath.Dir(t)
		}
	}
	const internetHome = "/home/internet"
	if info, err := os.Stat(internetHome); err == nil && info.IsDir() {
		return internetHome
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return "/"
}

func loadClamPickerEntries(dir string, dirsOnly bool) ([]clamPickerEntry, string) {
	cleanDir := filepath.Clean(dir)
	var list []clamPickerEntry

	parent := filepath.Dir(cleanDir)
	if parent != cleanDir {
		list = append(list, clamPickerEntry{
			name:     "..",
			fullPath: parent,
			isDir:    true,
			isParent: true,
		})
	}

	rawEntries, err := os.ReadDir(cleanDir)
	if err != nil {
		return list, fmt.Sprintf("Błąd odczytu katalogu: %v", err)
	}

	var dirs []clamPickerEntry
	var files []clamPickerEntry
	for _, e := range rawEntries {
		name := e.Name()
		full := filepath.Join(cleanDir, name)
		isDir := e.IsDir()
		if !isDir && (e.Type()&os.ModeSymlink != 0) {
			if st, sErr := os.Stat(full); sErr == nil && st.IsDir() {
				isDir = true
			}
		}
		if isDir {
			dirs = append(dirs, clamPickerEntry{
				name:     name,
				fullPath: full,
				isDir:    true,
			})
		} else if !dirsOnly {
			files = append(files, clamPickerEntry{
				name:     name,
				fullPath: full,
				isDir:    false,
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].name) < strings.ToLower(files[j].name)
	})

	list = append(list, dirs...)
	list = append(list, files...)
	return list, ""
}

func (m *model) openClamPicker(isDir bool, startDir string) {
	dir := clamPickerStartDir(startDir)
	entries, errMsg := loadClamPickerEntries(dir, isDir)
	m.clamPickerOpen = true
	m.clamPickerIsDir = isDir
	m.clamPickerDir = dir
	m.clamPickerEntries = entries
	m.clamPickerIdx = 0
	if errMsg != "" {
		m.promptMsg = errMsg + " ([Esc] anuluj)"
		return
	}
	if isDir {
		m.promptMsg = "Wybór KATALOGU: [↑/↓] ruch, [Enter] wejdź, [Space/s] skanuj ten katalog, [Esc] anuluj"
	} else {
		m.promptMsg = "Wybór PLIKU: [↑/↓] ruch, [Enter] wejdź w katalog / skanuj plik, [Esc] anuluj"
	}
}

func (m model) handleClamPickerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "ctrl+c":
		m.clamPickerOpen = false
		m.clamPickerEntries = nil
		m.clamPickerIdx = 0
		m.promptMsg = "Anulowano wybór ścieżki"
		return m, nil
	case "up", "k":
		if m.clamPickerIdx > 0 {
			m.clamPickerIdx--
		}
		return m, nil
	case "down", "j":
		if m.clamPickerIdx < len(m.clamPickerEntries)-1 {
			m.clamPickerIdx++
		}
		return m, nil
	case " ", "s":
		if m.clamPickerIsDir {
			target := m.clamPickerDir
			if m.clamPickerIdx >= 0 && m.clamPickerIdx < len(m.clamPickerEntries) {
				sel := m.clamPickerEntries[m.clamPickerIdx]
				if !sel.isParent && sel.isDir {
					target = sel.fullPath
				}
			}
			m.clamPickerOpen = false
			m.clamPickerEntries = nil
			m.clamPickerIdx = 0
			act := actionDef{
				id:          "clam_scan_dir_picked",
				title:       "Skan katalogu: " + target,
				description: target,
				danger:      true,
				run: func(_ *model) (string, error) {
					return clamScanTarget(target, true)
				},
			}
			m.pendingAction = &act
			m.confirmDanger = true
			m.promptMsg = "Potwierdź skan katalogu [y/n]: " + target
			return m, nil
		}
		return m, nil
	case "enter":
		if len(m.clamPickerEntries) == 0 || m.clamPickerIdx < 0 || m.clamPickerIdx >= len(m.clamPickerEntries) {
			return m, nil
		}
		sel := m.clamPickerEntries[m.clamPickerIdx]
		if sel.isDir {
			entries, errMsg := loadClamPickerEntries(sel.fullPath, m.clamPickerIsDir)
			m.clamPickerDir = filepath.Clean(sel.fullPath)
			m.clamPickerEntries = entries
			m.clamPickerIdx = 0
			if errMsg != "" {
				m.promptMsg = errMsg
			} else if m.clamPickerIsDir {
				m.promptMsg = "Katalog: " + m.clamPickerDir + " | [Enter] wejdź, [Space] skanuj katalog, [Esc] anuluj"
			} else {
				m.promptMsg = "Katalog: " + m.clamPickerDir + " | [↑/↓] wybierz plik, [Enter] wejdź/skanuj, [Esc] anuluj"
			}
			return m, nil
		}

		target := sel.fullPath
		m.clamPickerOpen = false
		m.clamPickerEntries = nil
		m.clamPickerIdx = 0
		act := actionDef{
			id:          "clam_scan_file_picked",
			title:       "Skan pliku: " + target,
			description: target,
			danger:      true,
			run: func(_ *model) (string, error) {
				return clamScanTarget(target, false)
			},
		}
		m.pendingAction = &act
		m.confirmDanger = true
		m.promptMsg = "Potwierdź skan pliku [y/n]: " + target
		return m, nil
	}
	return m, nil
}

func renderClamPickerPopup(m model, paneW int, paneBoxH int) string {
	boxW := paneW - 4
	if boxW < 42 {
		boxW = 42
	}
	if boxW > 74 {
		boxW = 74
	}

	maxRows := paneBoxH - 4
	if maxRows < 6 {
		maxRows = 6
	}
	if maxRows > 18 {
		maxRows = 18
	}

	modeTitle := " WYBÓR PLIKU DO SKANOWANIA "
	if m.clamPickerIsDir {
		modeTitle = " WYBÓR KATALOGU DO SKANOWANIA "
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("6")).
		Width(boxW).
		Render(modeTitle))

	dirLine := " " + m.clamPickerDir
	dRunes := []rune(dirLine)
	if len(dRunes) > boxW {
		dirLine = " …" + string(dRunes[len(dRunes)-(boxW-2):])
	} else {
		dirLine += strings.Repeat(" ", boxW-len(dRunes))
	}
	rows = append(rows, lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("3")).
		Background(lipgloss.Color("0")).
		Render(dirLine))

	total := len(m.clamPickerEntries)
	start := 0
	if m.clamPickerIdx >= maxRows {
		start = m.clamPickerIdx - maxRows + 1
	}
	if start+maxRows > total {
		start = total - maxRows
	}
	if start < 0 {
		start = 0
	}
	end := start + maxRows
	if end > total {
		end = total
	}

	for i := start; i < end; i++ {
		it := m.clamPickerEntries[i]
		prefix := "  "
		if it.isParent {
			prefix = " [..] "
		} else if it.isDir {
			prefix = " [DIR] "
		} else {
			prefix = " [FILE] "
		}
		txt := prefix + it.name
		runes := []rune(txt)
		if len(runes) > boxW {
			txt = string(runes[:boxW-1]) + "…"
		} else {
			txt += strings.Repeat(" ", boxW-len(runes))
		}
		if i == m.clamPickerIdx {
			rows = append(rows, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("0")).
				Background(lipgloss.Color("2")).
				Render(txt))
		} else if it.isDir {
			rows = append(rows, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("14")).
				Background(lipgloss.Color("4")).
				Render(txt))
		} else {
			rows = append(rows, lipgloss.NewStyle().
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("4")).
				Render(txt))
		}
	}

	helpTxt := " [↑/↓] ruch  [Enter] wejdź/skanuj plik  [Esc] anuluj "
	if m.clamPickerIsDir {
		helpTxt = " [↑/↓] ruch  [Enter] wejdź  [Space] skanuj katalog  [Esc] anuluj "
	}
	hRunes := []rune(helpTxt)
	if len(hRunes) > boxW {
		helpTxt = string(hRunes[:boxW-1]) + "…"
	} else {
		helpTxt += strings.Repeat(" ", boxW-len(hRunes))
	}
	rows = append(rows, lipgloss.NewStyle().
		Foreground(lipgloss.Color("3")).
		Background(lipgloss.Color("0")).
		Render(helpTxt))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("6")).
		Padding(0, 1).
		Render(strings.Join(rows, "\n"))
}

#ver63
import datetime
import getpass
import glob
import html
import json
import locale
import math
import os
import platform
import re
import shutil
import socket
import subprocess
import tarfile
import tempfile
import time
from pathlib import Path

SYSTEM_CONNECTIONS_DIR = "/etc/NetworkManager/system-connections"

import gi
gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk, GLib, Pango


APP_NAME = "System Dashboard"
APP_VERSION = "v62"

# 0.25 krycia oznacza 75% przezroczystości tła.
BACKGROUND_ALPHA = 0.25
ALERT_THRESHOLD_PERCENT = 90.0
ALERT_COLOR = "#ff4d4d"

# Skala 5 kolorów co 20%: 0-20 niebieski, 20-40 zielony, 40-60 żółty, 60-80 pomarańczowy, 80-100 czerwony.
TIER_COLORS = [
    "#4dd2ff",
    "#51e0ad",
    "#ffd166",
    "#ff9f43",
    "#ff4d4d",
]

PROCESS_REFRESH_SECONDS = 4
DISK_REFRESH_SECONDS = 15
JSON_REFRESH_SECONDS = 5
VPN_REFRESH_SECONDS = 1
SECURITY_REFRESH_SECONDS = 86400  # automatycznie raz dziennie (24h)

APP_CONFIG_DIR = Path.home() / ".config" / "vpn-country-indicator"
CONFIG_FILE = APP_CONFIG_DIR / "config.json"
NET_STATE_FILE = APP_CONFIG_DIR / "net_usage.json"
NET_LOG_FILE = APP_CONFIG_DIR / "net_usage.log"
VPN_WIZARD_LOG_FILE = APP_CONFIG_DIR / "vpn_wizard.log"
LAYOUT_FILE = APP_CONFIG_DIR / "dashboard_layout.json"
WIDGET_NET_CACHE_FILE = APP_CONFIG_DIR / "dashboard_net_cache.json"

DEFAULT_BLOCK_ORDER = [
    "banner_block",
    "cpu_block",
    "ram_block",
    "top_cpu_block",
    "top_ram_block",
    "disk_block",
    "net_block",
    "security_block",
]

ALL_MENU_BLOCKS = [
    "banner_block",
    "cpu_block",
    "ram_block",
    "top_cpu_block",
    "top_ram_block",
    "disk_block",
    "net_block",
    "security_block",
]

BLOCK_TITLE_KEYS = {
    "banner_block": "title_banner",
    "cpu_block": "title_cpu",
    "ram_block": "title_ram",
    "top_cpu_block": "title_top_cpu",
    "top_ram_block": "title_top_ram",
    "disk_block": "title_disk",
    "net_block": "title_net",
    "security_block": "title_security",
}

FONT_COLORS = {
    "Jasny": "#e1f5ed",
    "Miętowy": "#51e0ad",
    "Niebieski": "#4da6ff",
    "Biały": "#ffffff",
    "Cyjan": "#4dd2ff",
    "Żółty": "#ffd166",
}

FONT_SIZES = [8.0, 8.5, 9.5, 11.0, 12.0, 14.0]

SPARK_CHARS = " ▁▂▃▄▅▆▇█"

TRANSLATIONS = {
    "pl": {
        "title_banner": "Informacje o systemie",
        "title_cpu": "CPU",
        "title_ram": "RAM / SWAP",
        "title_top_cpu": "Top 5 CPU",
        "title_top_ram": "Top 5 RAM",
        "title_disk": "Dyski / pamięć",
        "title_net": "Sieć — ruch i zużycie",
        "title_security": "Bezpieczeństwo",
        "menu_properties": "Właściwości",
        "menu_resize": "zmien rozmiar",
        "menu_always_on_top": "wyświetlaj nad oknami aplikacji",
        "menu_font_color": "czcionka - kolor",
        "menu_headers": "nagłówki",
        "menu_body": "treść",
        "menu_font_size": "czcionka - wielkosc",
        "menu_font_family": "czcionka - krój",
        "menu_system_font": "Domyślna systemowa",
        "menu_language": "język",
        "menu_lang_auto": "Auto (system)",
        "menu_lang_pl": "Polski (pl)",
        "menu_lang_en": "English (en)",
        "menu_end": "koniec",
        "act_refresh_sys": "Odśwież informacje o systemie",
        "act_refresh_cpu": "Odśwież CPU teraz",
        "act_refresh_ram": "Odśwież RAM / SWAP",
        "act_refresh_procs": "Odśwież listę procesów",
        "act_refresh_disks": "Odśwież dyski",
        "act_flush_swap": "Zwolnij SWAP (swapoff / swapon)",
        "act_scan_cleanup": "Skanuj czyszczenie (podgląd)",
        "act_ufw_profile": "Profil UFW: {profile}",
        "act_ufw_reload": "Restartuj UFW (reload)",
        "act_dns_profile": "Profil DNS: {profile}",
        "act_dns_vpn_auto": "Profil DNS: VPN (auto / revert)",
        "act_restart_dns": "Restartuj DNS (systemd-resolved)",
        "act_restart_nm": "Restartuj NetworkManager",
        "act_reconnect_wifi": "Połącz ponownie Wi-Fi",
        "act_vpn_down": "VPN: wyłącz ({profile})",
        "act_vpn_up": "VPN: włącz ({profile})",
        "act_vpn_none_saved": "VPN: brak zapisanych profili",
        "act_nm_add_wifi": "NM: dodaj profil Wi-Fi...",
        "act_nm_edit_profile": "NM: edytuj nazwę / autoconnect...",
        "act_nm_activate_profile": "NM: aktywuj profil...",
        "act_nm_deactivate_profile": "NM: wyłącz profil...",
        "act_nm_delete_profile": "NM: usuń profil...",
        "act_nm_backup_profiles": "NM: backup profili (.tar.gz)...",
        "act_nm_restore_profiles": "NM: przywróć kopię profili...",
        "act_vpn_wizard": "Kreator połączenia VPN (Wizard)...",
        "act_vpn_properties": "VPN: właściwości...",
        "act_killswitch_on": "Kill switch (UFW): włącz",
        "act_killswitch_off": "Kill switch (UFW): wyłącz",
        "act_mark_hotspot": "Oznacz bieżące Wi-Fi jako hotspot",
        "act_set_quota_rate": "Ustaw kwotę i stawkę kosztu...",
        "act_report_months": "Raport miesięczny zużycia i kosztów",
        "act_report_year": "Raport / skala roczna",
        "act_open_updates_settings": "Aktualizacje - ustawienia",
        "act_open_updates_software": "Aktualizacje - oprogramowanie",
        "act_run_lynis_html": "Uruchom audyt Lynis (raport HTML)",
        "act_show_sec_details": "Pokaż szczegóły",
        "act_repeat_audit": "Powtórz audyt (Sprawdź teraz)",
        "act_set_allowed_ports": "Dozwolone porty...",
        "act_block_unexpected_ports": "Blokuj niedozwolone porty (UFW)",
        "btn_check_now": "Sprawdź teraz",
        "sys_hostname": "Nazwa komputera",
        "sys_user": "Użytkownik",
        "sys_platform": "Platforma",
        "sys_distro": "Dystrybucja",
        "sys_kernel": "Wersja jądra",
        "sys_cpu_model": "Model CPU",
        "sys_cores": "Rdzenie CPU",
        "sys_speed": "Taktowanie CPU",
        "proc_name_col": "NAZWA",
        "net_traffic": "Ruch",
        "net_session": "Sesja",
        "net_time": "Czas",
        "net_day": "Dzień",
        "net_month": "Mies.",
        "net_quota": "Kwota mies.",
        "net_cost": "Koszt szac.",
        "net_hotspot": "Hotspot",
        "net_quota_none": "brak",
        "net_vpn_none": "brak",
        "net_vpn_active": "aktywny",
        "sec_updates": "Aktualizacje",
        "sec_ufw": "Firewall UFW",
        "sec_reboot": "Restart wymagany",
        "sec_services": "Usługi sieciowe",
        "sec_lynis": "Lynis",
        "sec_clamav": "ClamAV",
        "act_update_clamav": "Update ClamAV signatures (freshclam)",
        "act_open_clamtk": "Open ClamTk",
        "act_show_clamav_report": "Show ClamAV report",
        "sec_checked_at": "Sprawdzono",
        "sec_manual": "wymaga ręcznego sprawdzenia",
        "sec_yes": "TAK",
        "sec_no": "NIE",
        "sec_on": "WŁĄCZONY",
        "sec_off": "WYŁĄCZONY",
        "cleanup_apt": "Pamięć podręczna pakietów (APT)",
        "cleanup_crash": "Raporty awarii",
        "cleanup_logs": "Logi aplikacji (użytkownika)",
        "cleanup_caches": "Pamięć podręczna aplikacji i przeglądarek",
        "cleanup_trash": "Kosz",
        "cleanup_total": "\nŁącznie do odzyskania (podgląd): {total}",
        "cleanup_preview_note": "Tryb podglądu — nic nie zostało usunięte.",
        "menu_about": "O programie",
        "about_title": "O programie — {name} ({version})",
        "about_desc": "Lekki panel monitorowania zasobów systemowych (CPU, RAM/SWAP, procesy, dyski, sieć, bezpieczeństwo) w GTK 3.",
        "about_license_header": "Licencja i biblioteki:",
        "about_license_body": (
            "Skrypt: licencja MIT.\n"
            "Biblioteki używane w skrypcie:\n"
            "• Biblioteka standardowa Pythona — PSF License (kompatybilna z MIT).\n"
            "• PyGObject (gi) — LGPL-2.1+ (autorzy projektu GNOME / PyGObject).\n"
            "• GTK 3, GDK, GLib, Pango (przez GObject Introspection) — LGPL-2.1+ (autorzy projektu GNOME / GTK)."
        ),
    },
    "en": {
        "title_banner": "System Information",
        "title_cpu": "CPU",
        "title_ram": "RAM / SWAP",
        "title_top_cpu": "Top 5 CPU",
        "title_top_ram": "Top 5 RAM",
        "title_disk": "Disks / Storage",
        "title_net": "Network — Traffic & Usage",
        "title_security": "Security",
        "menu_properties": "Properties",
        "menu_resize": "resize",
        "menu_always_on_top": "display above application windows",
        "menu_font_color": "font - color",
        "menu_headers": "headers",
        "menu_body": "body",
        "menu_font_size": "font - size",
        "menu_font_family": "font - family",
        "menu_system_font": "System default",
        "menu_language": "language",
        "menu_lang_auto": "Auto (system)",
        "menu_lang_pl": "Polski (pl)",
        "menu_lang_en": "English (en)",
        "menu_end": "exit",
        "act_refresh_sys": "Refresh system info",
        "act_refresh_cpu": "Refresh CPU now",
        "act_refresh_ram": "Refresh RAM / SWAP",
        "act_refresh_procs": "Refresh process list",
        "act_refresh_disks": "Refresh disks",
        "act_flush_swap": "Flush SWAP (swapoff / swapon)",
        "act_scan_cleanup": "Scan cleanup (preview)",
        "act_ufw_profile": "UFW profile: {profile}",
        "act_ufw_reload": "Reload UFW (reload)",
        "act_dns_profile": "DNS profile: {profile}",
        "act_dns_vpn_auto": "DNS profile: VPN (auto / revert)",
        "act_restart_dns": "Restart DNS (systemd-resolved)",
        "act_restart_nm": "Restart NetworkManager",
        "act_reconnect_wifi": "Reconnect Wi-Fi",
        "act_vpn_down": "VPN: disable ({profile})",
        "act_vpn_up": "VPN: enable ({profile})",
        "act_vpn_none_saved": "VPN: no saved profiles",
        "act_nm_add_wifi": "NM: add Wi-Fi profile...",
        "act_nm_edit_profile": "NM: edit name / autoconnect...",
        "act_nm_activate_profile": "NM: activate profile...",
        "act_nm_deactivate_profile": "NM: deactivate profile...",
        "act_nm_delete_profile": "NM: delete profile...",
        "act_nm_backup_profiles": "NM: backup profiles (.tar.gz)...",
        "act_nm_restore_profiles": "NM: restore profiles backup...",
        "act_vpn_wizard": "VPN Connection Wizard...",
        "act_vpn_properties": "VPN: properties...",
        "act_killswitch_on": "Kill switch (UFW): enable",
        "act_killswitch_off": "Kill switch (UFW): disable",
        "act_mark_hotspot": "Mark current Wi-Fi as hotspot",
        "act_set_quota_rate": "Set quota & cost rate...",
        "act_report_months": "Monthly usage & cost report",
        "act_report_year": "Yearly scale report",
        "act_open_updates_settings": "Updates - settings",
        "act_open_updates_software": "Updates - software",
        "act_run_lynis_html": "Run Lynis audit (HTML report)",
        "act_show_sec_details": "Show details",
        "act_repeat_audit": "Repeat audit (Check now)",
        "act_set_allowed_ports": "Allowed ports...",
        "act_block_unexpected_ports": "Block unexpected ports (UFW)",
        "btn_check_now": "Check now",
        "sys_hostname": "Hostname",
        "sys_user": "User",
        "sys_platform": "Platform",
        "sys_distro": "Distribution",
        "sys_kernel": "Kernel version",
        "sys_cpu_model": "CPU model",
        "sys_cores": "CPU cores",
        "sys_speed": "CPU frequency",
        "proc_name_col": "NAME",
        "net_traffic": "Traffic",
        "net_session": "Session",
        "net_time": "Time",
        "net_day": "Day",
        "net_month": "Month",
        "net_quota": "Monthly quota",
        "net_cost": "Est. cost",
        "net_hotspot": "Hotspot",
        "net_quota_none": "none",
        "net_vpn_none": "none",
        "net_vpn_active": "active",
        "sec_updates": "Updates",
        "sec_ufw": "UFW Firewall",
        "sec_reboot": "Reboot required",
        "sec_services": "Network services",
        "sec_lynis": "Lynis",
        "sec_checked_at": "Checked at",
        "sec_manual": "requires manual check",
        "sec_yes": "YES",
        "sec_no": "NO",
        "sec_on": "ENABLED",
        "sec_off": "DISABLED",
        "cleanup_apt": "Package Caches (APT)",
        "cleanup_crash": "Crash Reports",
        "cleanup_logs": "User Application Logs",
        "cleanup_caches": "Application & Browser Caches",
        "cleanup_trash": "Trash",
        "cleanup_total": "\nTotal reclaimable (preview): {total}",
        "cleanup_preview_note": "Preview mode — nothing was deleted.",
        "menu_about": "About",
        "about_title": "About — {name} ({version})",
        "about_desc": "Lightweight GTK 3 system resource monitor (CPU, RAM/SWAP, processes, disks, network, security).",
        "about_license_header": "License & libraries:",
        "about_license_body": (
            "Script: MIT License.\n"
            "Libraries used in the script:\n"
            "• Python Standard Library — PSF License (MIT-compatible).\n"
            "• PyGObject (gi) — LGPL-2.1+ (PyGObject / GNOME authors).\n"
            "• GTK 3, GDK, GLib, Pango (via GObject Introspection) — LGPL-2.1+ (GNOME / GTK authors)."
        ),
    },
}

COUNTRY_ALIASES = {
    "UK": "GB",
    "EN": "GB",
    "POLAND": "PL",
    "NETHERLANDS": "NL",
    "HOLLAND": "NL",
    "GERMANY": "DE",
    "SWITZERLAND": "CH",
    "USA": "US",
    "UNITED STATES": "US",
    "JAPAN": "JP",
    "FRANCE": "FR",
    "SWEDEN": "SE",
    "NORWAY": "NO",
    "FINLAND": "FI",
    "SPAIN": "ES",
    "ITALY": "IT",
    "CANADA": "CA",
    "CZECHIA": "CZ",
    "CZECH": "CZ",
    "AUSTRIA": "AT",
    "ROMANIA": "RO",
    "ICELAND": "IS",
}

WEEKDAYS_PL = [
    "poniedziałek",
    "wtorek",
    "środa",
    "czwartek",
    "piątek",
    "sobota",
    "niedziela",
]

WEEKDAYS_EN = [
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
    "Sunday",
]


def parse_float_loose(value, default=0.0):
    if value is None:
        return float(default)
    if isinstance(value, (int, float)):
        v = float(value)
        return float(default) if (math.isnan(v) or math.isinf(v)) else v
    s = str(value).strip().replace("\xa0", "").replace(" ", "").replace(",", ".")
    m = re.search(r"[-+]?\d+(?:\.\d+)?", s)
    if not m:
        return float(default)
    try:
        v = float(m.group(0))
        return float(default) if (math.isnan(v) or math.isinf(v)) else v
    except ValueError:
        return float(default)


def format_gb_decimal(bytes_val, decimals=2):
    gb = max(0.0, float(bytes_val)) / (1000 ** 3)
    return f"{gb:.{decimals}f} GB"


def detect_active_wifi_ssid():
    if shutil.which("nmcli"):
        try:
            res = subprocess.run(
                ["nmcli", "-t", "-f", "ACTIVE,SSID", "dev", "wifi"],
                capture_output=True,
                text=True,
                timeout=1.5,
            )
            if res.returncode == 0:
                for line in res.stdout.splitlines():
                    parts = line.split(":", 1)
                    if len(parts) == 2 and parts[0].strip().lower() in ("yes", "tak"):
                        ssid = parts[1].strip()
                        if ssid:
                            return ssid
        except (OSError, subprocess.SubprocessError):
            pass

    if shutil.which("iwgetid"):
        try:
            res = subprocess.run(
                ["iwgetid", "-r"],
                capture_output=True,
                text=True,
                timeout=1.5,
            )
            if res.returncode == 0 and res.stdout.strip():
                return res.stdout.strip()
        except (OSError, subprocess.SubprocessError):
            pass
    return ""


def detect_system_language():
    candidates = []
    for env_key in ("LC_ALL", "LC_MESSAGES", "LANG"):
        val = os.environ.get(env_key, "").strip()
        if val:
            candidates.append(val)
    try:
        loc = locale.getlocale()[0]
        if loc:
            candidates.append(loc)
    except Exception:
        pass

    for item in candidates:
        low = item.lower().replace("-", "_")
        if low.startswith("en"):
            return "en"
        if low.startswith("pl"):
            return "pl"
    return "pl"


def detect_system_dark_theme():
    try:
        settings = Gtk.Settings.get_default()
        if settings is not None:
            pref_dark = settings.get_property("gtk-application-prefer-dark-theme")
            if pref_dark:
                return True
            theme_name = (settings.get_property("gtk-theme-name") or "").lower()
            if any(tok in theme_name for tok in ("dark", "noir", "breeze-dark", "adwaita-dark", "dracula", "nord")):
                return True
    except Exception:
        pass

    if shutil.which("gsettings"):
        try:
            res = subprocess.run(
                ["gsettings", "get", "org.gnome.desktop.interface", "color-scheme"],
                capture_output=True,
                text=True,
                timeout=1.0,
            )
            if res.returncode == 0:
                val = res.stdout.strip().strip("'").strip('"').lower()
                if "dark" in val:
                    return True
                if "light" in val or "default" in val:
                    return False
        except (OSError, subprocess.SubprocessError):
            pass

    return True


def percent_to_tier_color(percent):
    pct = max(0.0, min(100.0, float(percent)))
    if pct >= 80.0:
        idx = 4
    else:
        idx = min(3, int(pct // 20.0))
    return TIER_COLORS[idx]


def distro_unicode_icon(distro_text):
    low = (distro_text or "").lower()
    if "fedora" in low or "red hat" in low or "rhel" in low or "centos" in low:
        return "🎩"
    if "suse" in low:
        return "🦎"
    if "arch" in low or "manjaro" in low or "endeavour" in low:
        return "🏹"
    return "🐧"


def country_code_to_flag(code):
    if not code:
        return ""
    clean = str(code).strip().upper()
    clean = COUNTRY_ALIASES.get(clean, clean)
    if len(clean) == 2 and clean.isalpha():
        return "".join(chr(0x1F1E6 + ord(ch) - ord("A")) for ch in clean)
    return ""


def extract_country_flag_from_text(text):
    if not text:
        return ""
    upper = str(text).upper()

    match = re.search(r"(?:^|[\s\-_(\[]+)([A-Z]{2})(?:[\-#\d\s)\]]|$)", upper)
    if match:
        candidate = match.group(1)
        if candidate not in ("VP", "WG", "IP", "ON", "ID", "OS"):
            return country_code_to_flag(candidate)

    for name, iso in COUNTRY_ALIASES.items():
        if len(name) > 2 and name in upper:
            return country_code_to_flag(iso)
    return ""


def read_cpu_stats():
    result = {}
    try:
        with open("/proc/stat", encoding="utf-8") as file:
            for line in file:
                if not line.startswith("cpu"):
                    break
                parts = line.split()
                if len(parts) < 5:
                    continue
                values = [int(value) for value in parts[1:]]
                total = sum(values)
                idle = values[3] + (values[4] if len(values) > 4 else 0)
                result[parts[0]] = (total, idle)
    except (OSError, ValueError):
        pass
    return result


def percent_delta(old, new):
    if not old or not new:
        return 0.0
    total_delta = new[0] - old[0]
    idle_delta = new[1] - old[1]
    if total_delta <= 0:
        return 0.0
    return max(0.0, 100.0 * (total_delta - idle_delta) / total_delta)


def read_memory():
    values = {}
    try:
        with open("/proc/meminfo", encoding="utf-8") as file:
            for line in file:
                key, _, value = line.partition(":")
                if value:
                    values[key] = int(value.strip().split()[0]) * 1024
    except (OSError, ValueError):
        pass

    ram_total = values.get("MemTotal", 0)
    ram_available = values.get("MemAvailable", values.get("MemFree", 0))
    ram_used = max(0, ram_total - ram_available)

    swap_total = values.get("SwapTotal", 0)
    swap_free = values.get("SwapFree", 0)
    swap_used = max(0, swap_total - swap_free)

    return ram_used, ram_total, swap_used, swap_total


VIRTUAL_IFACE_PREFIXES = (
    "lo", "tun", "tap", "wg", "ppp", "proton", "tailscale", "nordlynx",
    "docker", "br-", "veth", "virbr", "wg-", "ipv6leak", "pvpn"
)


def read_network_counters():
    physical_rx = 0
    physical_tx = 0
    fallback_rx = 0
    fallback_tx = 0
    found_physical = False
    try:
        with open("/proc/net/dev", encoding="utf-8") as file:
            for line in file.readlines()[2:]:
                interface, _, raw = line.partition(":")
                iface = interface.strip()
                if not raw or not iface or iface == "lo":
                    continue
                values = raw.split()
                rx_b = int(values[0])
                tx_b = int(values[8])
                if iface.startswith(VIRTUAL_IFACE_PREFIXES):
                    fallback_rx += rx_b
                    fallback_tx += tx_b
                else:
                    physical_rx += rx_b
                    physical_tx += tx_b
                    found_physical = True
    except (OSError, ValueError, IndexError):
        pass
    if found_physical:
        return physical_rx, physical_tx
    return fallback_rx, fallback_tx


def read_process_snapshot():
    result = {}
    try:
        pids = [name for name in os.listdir("/proc") if name.isdigit()]
    except OSError:
        return result

    for pid_text in pids:
        process_dir = Path("/proc") / pid_text
        try:
            stat = (process_dir / "stat").read_text(encoding="utf-8")
            name_end = stat.rfind(")")
            if name_end < 0:
                continue
            name_start = stat.find("(")
            name = stat[name_start + 1:name_end]
            fields = stat[name_end + 2:].split()
            cpu_ticks = int(fields[11]) + int(fields[12])

            rss_bytes = 0
            status_path = process_dir / "status"
            with open(status_path, encoding="utf-8") as status_file:
                for line in status_file:
                    if line.startswith("VmRSS:"):
                        rss_bytes = int(line.split()[1]) * 1024
                        break

            result[int(pid_text)] = {
                "name": name.replace("\n", " "),
                "ticks": cpu_ticks,
                "rss": rss_bytes,
            }
        except (OSError, ValueError, IndexError, PermissionError):
            continue
    return result


def format_bytes(value):
    value = float(max(0, value))
    for unit in ("B", "KiB", "MiB", "GiB", "TiB"):
        if value < 1024.0 or unit == "TiB":
            if unit == "B":
                return f"{int(value)} B"
            return f"{value:.1f} {unit}"
        value /= 1024.0
    return f"{value:.1f} TiB"


def make_bar_parts(percent, width=10):
    width = max(4, int(width))
    percent = max(0.0, min(100.0, float(percent)))
    filled = round(width * percent / 100.0)
    return "█" * filled, "░" * (width - filled)


def make_sparkline_markup(history):
    if not history:
        return "", ""
    plain_chars = []
    markup_parts = []
    for val in history:
        clamped = max(0.0, min(100.0, float(val)))
        idx = min(len(SPARK_CHARS) - 1, max(0, int(round((clamped / 100.0) * (len(SPARK_CHARS) - 1)))))
        ch = SPARK_CHARS[idx]
        plain_chars.append(ch)
        col = percent_to_tier_color(clamped)
        markup_parts.append(f'<span foreground="{col}">{html.escape(ch)}</span>')
    return "".join(plain_chars), "".join(markup_parts)


def read_json(path):
    try:
        with path.open("r", encoding="utf-8") as file:
            data = json.load(file)
        return data if isinstance(data, dict) else {}
    except (OSError, json.JSONDecodeError, UnicodeDecodeError):
        return {}


def save_json(path, payload):
    try:
        path.parent.mkdir(parents=True, exist_ok=True)
        tmp_path = path.with_suffix(path.suffix + ".tmp")
        with tmp_path.open("w", encoding="utf-8") as file:
            json.dump(payload, file, indent=2, ensure_ascii=False)
            file.flush()
            os.fsync(file.fileno())
        os.replace(tmp_path, path)
    except OSError:
        pass


def latest_session_from_log():
    today_prefix = datetime.date.today().strftime("%Y-%m-%d")
    try:
        with NET_LOG_FILE.open("rb") as file:
            file.seek(0, os.SEEK_END)
            size = file.tell()
            file.seek(max(0, size - 12_000))
            tail = file.read().decode("utf-8", errors="replace")

        for line in reversed(tail.splitlines()):
            match = re.search(r"Sesja:\s*([\d.,]+)\s*MB", line)
            if match:
                timestamp = line.split("|", 1)[0].strip()
                if not timestamp.startswith(today_prefix):
                    return None, None
                amount = match.group(1).replace(",", ".")
                return f"{amount} MB", timestamp
    except OSError:
        pass
    return None, None


def extract_quota_bytes(usage, app_cfg, cache_cfg):
    for src in (cache_cfg, app_cfg, usage):
        if not isinstance(src, dict):
            continue
        for key, mult in (
            ("quota_bytes", 1),
            ("monthly_quota_bytes", 1),
            ("month_quota_bytes", 1),
            ("quota_gb", 1000 ** 3),
            ("monthly_quota_gb", 1000 ** 3),
            ("month_quota_gb", 1000 ** 3),
            ("quota_gib", 1024 ** 3),
            ("monthly_quota_gib", 1024 ** 3),
            ("quota_mb", 1000 ** 2),
            ("monthly_quota_mb", 1000 ** 2),
            ("quota_mib", 1024 ** 2),
            ("monthly_quota_mib", 1024 ** 2),
            ("monthly_quota", 1000 ** 3),
            ("quota", 1000 ** 3),
        ):
            val = src.get(key)
            if isinstance(val, (int, float)) and val > 0:
                return int(val * mult)
            if isinstance(val, str):
                s = val.strip().replace(",", ".")
                m = re.match(r"^([\d.]+)\s*(B|KiB|KB|MiB|MB|GiB|GB|TiB|TB)?$", s, re.I)
                if m:
                    num = float(m.group(1))
                    unit = (m.group(2) or "GB").upper()
                    scale = {
                        "B": 1,
                        "KIB": 1024,
                        "KB": 1000,
                        "MIB": 1024 ** 2,
                        "MB": 1000 ** 2,
                        "GIB": 1024 ** 3,
                        "GB": 1000 ** 3,
                        "TIB": 1024 ** 4,
                        "TB": 1000 ** 4,
                    }.get(unit, 1000 ** 3)
                    return int(num * scale)
    return 0


def extract_cost_rate(app_cfg, cache_cfg):
    price = 9.0
    pkg_gb = 9.0
    currency = "zł"

    for src in (app_cfg, cache_cfg):
        if not isinstance(src, dict):
            continue
        if "package_price" in src:
            p = parse_float_loose(src.get("package_price"), -1.0)
            if p >= 0:
                price = p
        if "package_gb" in src:
            g = parse_float_loose(src.get("package_gb"), -1.0)
            if g > 0:
                pkg_gb = g
        cur = str(src.get("currency") or "").strip()
        if cur:
            currency = cur

    return price, pkg_gb, currency


def extract_hotspot_ssids(app_cfg, cache_cfg):
    ssids = []
    for src in (cache_cfg, app_cfg):
        if not isinstance(src, dict):
            continue
        raw_list = src.get("hotspot_ssids")
        if isinstance(raw_list, (list, tuple, set)):
            for item in raw_list:
                s = str(item).strip()
                if s and s not in ssids:
                    ssids.append(s)
        elif isinstance(raw_list, str) and raw_list.strip():
            for part in raw_list.split(","):
                s = part.strip()
                if s and s not in ssids:
                    ssids.append(s)
        single = str(src.get("hotspot_ssid") or "").strip()
        if single and single not in ssids:
            ssids.append(single)
    return ssids


def detect_dns_profile(usage, app_cfg, cache_cfg):
    profile_name = (
        app_cfg.get("dns_profile")
        or usage.get("dns_profile")
        or usage.get("dns")
        or cache_cfg.get("dns_profile")
    )

    servers = []
    for cfg_src in (app_cfg, cache_cfg):
        custom_profiles = cfg_src.get("custom_dns_profiles")
        if isinstance(custom_profiles, dict) and profile_name in custom_profiles:
            cdef = custom_profiles.get(profile_name) or {}
            if isinstance(cdef.get("servers"), list):
                servers = [str(s).strip() for s in cdef["servers"] if str(s).strip()]
                break

    if not servers:
        for path_str in ("/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"):
            p = Path(path_str)
            try:
                if p.is_file():
                    for line in p.read_text(encoding="utf-8", errors="replace").splitlines():
                        line = line.strip()
                        if line.startswith("nameserver"):
                            parts = line.split()
                            if len(parts) >= 2 and parts[1] not in servers:
                                servers.append(parts[1])
                    if servers:
                        break
            except OSError:
                pass

    if profile_name and servers:
        return f"{profile_name} ({', '.join(servers[:2])})"
    if profile_name:
        return str(profile_name)
    if servers:
        return ", ".join(servers[:3])
    return "n/a"


def detect_ufw_profile(usage, app_cfg, cache_cfg):
    profile_name = (
        app_cfg.get("ufw_profile")
        or usage.get("ufw_profile")
        or usage.get("ufw")
        or usage.get("firewall")
        or cache_cfg.get("ufw_profile")
    )

    enabled = None
    try:
        with open("/etc/ufw/ufw.conf", encoding="utf-8") as file:
            for line in file:
                if line.strip().lower().startswith("enabled="):
                    enabled = line.strip().split("=", 1)[1].strip().lower() == "yes"
                    break
    except OSError:
        pass

    if enabled is None and shutil.which("ufw"):
        try:
            res = subprocess.run(
                ["ufw", "status"],
                capture_output=True,
                text=True,
                timeout=1.5,
            )
            if res.returncode == 0 and res.stdout.strip():
                first_line = res.stdout.strip().splitlines()[0].lower()
                if "inactive" in first_line:
                    enabled = False
                elif "active" in first_line:
                    enabled = True
        except (OSError, subprocess.SubprocessError):
            pass

    status_txt = "ON" if enabled else ("OFF" if enabled is False else "n/a")
    if profile_name:
        return f"{profile_name} ({status_txt})"
    return status_txt


def detect_vpn_status_and_flag(usage, app_cfg, active_none_label):
    explicit_cc = (
        usage.get("country_code")
        or usage.get("vpn_country")
        or app_cfg.get("country_code")
        or app_cfg.get("vpn_country")
    )
    flag = country_code_to_flag(explicit_cc)

    custom = usage.get("vpn") or usage.get("vpn_status")
    if custom:
        txt = str(custom)
        if not flag:
            flag = extract_country_flag_from_text(txt)
        return txt, (flag or ("🛡️" if txt.lower() not in ("brak", "none") else ""))

    vpn_ifaces = []
    try:
        with open("/proc/net/dev", encoding="utf-8") as file:
            for line in file.readlines()[2:]:
                iface, _, _ = line.partition(":")
                name = iface.strip()
                if name.startswith(("tun", "wg", "ppp", "proton", "tailscale", "nordlynx")):
                    vpn_ifaces.append(name)
    except OSError:
        pass

    if shutil.which("nmcli"):
        try:
            res = subprocess.run(
                ["nmcli", "-t", "-f", "ACTIVE,TYPE,NAME", "connection", "show", "--active"],
                capture_output=True,
                text=True,
                timeout=1.5,
            )
            if res.returncode == 0:
                active_vpns = []
                for line in res.stdout.splitlines():
                    parts = line.split(":")
                    if len(parts) >= 3:
                        act = parts[0].strip().lower()
                        ctype = parts[1].strip().lower()
                        cname = parts[2].strip()
                        if act in ("yes", "tak") and ("vpn" in ctype or "wireguard" in ctype) and cname:
                            active_vpns.append(cname)
                if active_vpns:
                    joined = ", ".join(active_vpns)
                    if not flag:
                        flag = extract_country_flag_from_text(joined)
                    return f"{joined}", (flag or "🛡️")
        except (OSError, subprocess.SubprocessError):
            pass

    if vpn_ifaces:
        joined = ", ".join(vpn_ifaces)
        if not flag:
            flag = extract_country_flag_from_text(joined)
        return f"{joined}", (flag or "🛡️")

    return active_none_label, ""


def read_hostname():
    try:
        name = socket.gethostname().strip()
        if name:
            return name
    except OSError:
        pass
    return platform.node() or "n/a"


def read_distribution():
    os_release = Path("/etc/os-release")
    try:
        if os_release.is_file():
            for line in os_release.read_text(encoding="utf-8", errors="replace").splitlines():
                if line.startswith("PRETTY_NAME="):
                    val = line.split("=", 1)[1].strip().strip('"').strip("'")
                    if val:
                        return val
    except OSError:
        pass
    return platform.platform() or "n/a"


def read_cpu_model(label_prefix):
    raw_model = None
    try:
        with open("/proc/cpuinfo", encoding="utf-8") as file:
            for line in file:
                key, separator, value = line.partition(":")
                if separator and key.strip().lower() in ("model name", "hardware"):
                    val = value.strip()
                    if val:
                        raw_model = val
                        break
    except OSError:
        pass

    if not raw_model:
        raw_model = platform.processor() or "n/a"

    match = re.search(r"^(.*?)\s+(i5(?:-[\w.-]+)?.*)$", raw_model)
    if match:
        prefix = match.group(1).strip()
        suffix = " " + match.group(2).strip()
        return f"{label_prefix}: {prefix}\n{suffix}"

    return f"{label_prefix}: {raw_model}"


def read_cpu_speed_ghz():
    mhz_values = []
    try:
        with open("/proc/cpuinfo", encoding="utf-8") as file:
            for line in file:
                key, separator, value = line.partition(":")
                if separator and key.strip().lower() == "cpu mhz":
                    try:
                        mhz_values.append(float(value.strip()))
                    except ValueError:
                        pass
    except OSError:
        pass

    if mhz_values:
        avg_ghz = (sum(mhz_values) / len(mhz_values)) / 1000.0
        return f"{avg_ghz:.2f} GHz"
    return "n/a"


def read_logged_user():
    for env_key in ("SUDO_USER", "USER", "LOGNAME"):
        val = os.environ.get(env_key, "").strip()
        if val:
            return val
    try:
        return getpass.getuser()
    except Exception:
        return "n/a"


def storage_entries():
    entries = []
    seen = set()
    pseudo_filesystems = {
        "proc", "sysfs", "devtmpfs", "devpts", "tmpfs", "cgroup",
        "cgroup2", "overlay", "squashfs", "securityfs", "pstore",
        "debugfs", "tracefs", "configfs", "fusectl",
    }

    try:
        with open("/proc/mounts", "r") as mounts:
            for line in mounts:
                fields = line.split()
                if len(fields) < 3:
                    continue

                device, mountpoint, filesystem = fields[:3]
                mountpoint = (
                    mountpoint.replace(r"\040", " ")
                    .replace(r"\011", "\t")
                    .replace(r"\134", "\\")
                )

                if filesystem in pseudo_filesystems or not device.startswith("/dev/"):
                    continue
                if mountpoint in seen or not os.path.exists(mountpoint):
                    continue
                seen.add(mountpoint)

                usage = shutil.disk_usage(mountpoint)
                total_gb = usage.total / (1024 ** 3)
                used_gb = usage.used / (1024 ** 3)
                percent = usage.used / usage.total * 100 if usage.total else 0.0
                label = "Root" if mountpoint == "/" else mountpoint

                entries.append((
                    f"{label}: {used_gb:.1f}/{total_gb:.1f} GB ({percent:.0f}%)",
                    percent,
                ))
    except OSError as exc:
        return [(f"Disk: unavailable ({exc})", 0.0)]

    if not entries:
        usage = shutil.disk_usage("/")
        total_gb = usage.total / (1024 ** 3)
        used_gb = usage.used / (1024 ** 3)
        percent = usage.used / usage.total * 100 if usage.total else 0.0
        return [(f"Root: {used_gb:.1f}/{total_gb:.1f} GB ({percent:.0f}%)", percent)]

    return entries


def calc_path_size(target):
    p = Path(target)
    if not p.exists():
        return 0
    if p.is_symlink() or p.is_file():
        try:
            return p.stat().st_size
        except OSError:
            return 0
    total = 0
    for root, dirs, files in os.walk(p, followlinks=False):
        dirs[:] = [d for d in dirs if not Path(root, d).is_symlink()]
        for fname in files:
            fpath = Path(root) / fname
            if fpath.is_symlink():
                continue
            try:
                total += fpath.stat().st_size
            except OSError:
                continue
    return total


def scan_cleanup_preview(tr):
    home = Path.home()
    categories = [
        (tr("cleanup_apt"), [Path("/var/cache/apt/archives")]),
        (tr("cleanup_crash"), [Path("/var/crash"), home / ".local" / "share" / "apport"]),
        (tr("cleanup_logs"), [home / ".local" / "state"]),
        (
            tr("cleanup_caches"),
            [
                home / ".cache",
                home / "snap" / "firefox" / "common" / ".cache",
                home / "snap" / "google-chrome" / "common" / ".cache",
                home / "snap" / "chromium" / "common" / ".cache",
                home / ".var" / "app" / "org.mozilla.firefox" / "cache",
                home / ".var" / "app" / "com.google.Chrome" / "cache",
                home / ".var" / "app" / "com.microsoft.Edge" / "cache",
            ],
        ),
        (tr("cleanup_trash"), [home / ".local" / "share" / "Trash" / "files"]),
    ]

    lines = []
    grand_total = 0

    for label, paths in categories:
        cat_size = 0
        seen = set()
        for p in paths:
            rp = str(p.resolve()) if p.exists() else str(p)
            if rp in seen:
                continue
            seen.add(rp)
            cat_size += calc_path_size(p)
        grand_total += cat_size
        lines.append(f"• {label}: {format_bytes(cat_size)}")

    lines.append(tr("cleanup_total").format(total=format_bytes(grand_total)))
    lines.append(tr("cleanup_preview_note"))
    return "\n".join(lines)


def find_latest_lynis_html_report():
    candidates = []
    patterns = [
        "/var/log/lynis*.html",
        "/var/log/lynis/*.html",
        str(Path.home() / "lynis*.html"),
        str(Path.home() / ".local" / "share" / "lynis" / "*.html"),
        "/tmp/lynis*.html",
    ]
    for pat in patterns:
        for p_str in glob.glob(pat):
            p = Path(p_str)
            try:
                if p.is_file():
                    candidates.append((p.stat().st_mtime, p))
            except OSError:
                continue
    if not candidates:
        return None
    candidates.sort(key=lambda item: item[0], reverse=True)
    return candidates[0][1]


def parse_lynis_html_report(report_path, lang="pl"):
    if not report_path or not Path(report_path).is_file():
        return None
    try:
        raw = Path(report_path).read_text(encoding="utf-8", errors="replace")
        plain = re.sub(r"<[^>]+>", " ", raw)
        plain = html.unescape(re.sub(r"\s+", " ", plain)).strip()

        score = None
        m = re.search(
            r"(?:hardening[\s_-]*index|indeks[\s_-]*wzmocnienia)[^\d]{0,40}(\d{1,3})\s*(?:/\s*100)?",
            plain,
            re.IGNORECASE,
        )
        if not m:
            m = re.search(r"(\d{1,3})\s*/\s*100\s*(?:pkt|pts|points)?", plain, re.IGNORECASE)
        if m:
            score = int(m.group(1))

        mtime = Path(report_path).stat().st_mtime
        dt = datetime.datetime.fromtimestamp(mtime)
        day_name = WEEKDAYS_PL[dt.weekday()] if lang == "pl" else WEEKDAYS_EN[dt.weekday()]
        age_seconds = max(0.0, time.time() - mtime)
        older_than_week = age_seconds >= (7 * 86400)
        return {
            "path": str(report_path),
            "score": score,
            "day_name": day_name,
            "date_str": dt.strftime("%Y-%m-%d %H:%M"),
            "mtime": mtime,
            "older_than_week": older_than_week,
        }
    except OSError as exc:
        return {"path": str(report_path), "error": str(exc)}


def _classify_upgradable_packages():
    """Zwraca (sys_count, app_count, total_count, ok_flag) dla dostępnych aktualizacji (APT + Snap + Flatpak)."""
    sys_cnt = 0
    app_cnt = 0
    any_ok = False

    apt_done = False
    if os.path.isfile("/usr/lib/update-notifier/apt-check"):
        try:
            res = subprocess.run(
                ["/usr/lib/update-notifier/apt-check"],
                capture_output=True,
                text=True,
                timeout=6.0,
            )
            combined = f"{res.stdout or ''};{res.stderr or ''}".strip()
            parts = [x.strip() for x in re.split(r"[;\n]", combined) if x.strip().isdigit()]
            if parts:
                apt_total = int(parts[0])
                apt_sys = int(parts[1]) if len(parts) > 1 else 0
                apt_app = max(0, apt_total - apt_sys)
                sys_cnt += apt_sys
                app_cnt += apt_app
                any_ok = True
                apt_done = True
        except (OSError, subprocess.SubprocessError):
            pass

    if not apt_done and shutil.which("apt"):
        try:
            res = subprocess.run(
                ["apt", "list", "--upgradable"],
                capture_output=True,
                text=True,
                timeout=6.0,
            )
            if res.returncode == 0:
                pkgs = [ln for ln in (res.stdout or "").splitlines() if "/" in ln and not ln.startswith("Listing")]
                sys_prefixes = (
                    "linux-", "systemd", "udev", "dbus", "glib", "libc", "glibc",
                    "openssl", "libssl", "tzdata", "base-files", "apt", "dpkg",
                    "network-manager", "bluez", "pipewire", "wireplumber", "mesa",
                    "xserver", "wayland", "fwupd",
                )
                for ln in pkgs:
                    pkg_name = ln.split("/", 1)[0].strip().lower()
                    if any(pkg_name.startswith(p) for p in sys_prefixes):
                        sys_cnt += 1
                    else:
                        app_cnt += 1
                any_ok = True
        except (OSError, subprocess.SubprocessError):
            pass

    if shutil.which("snap"):
        try:
            res = subprocess.run(
                ["snap", "refresh", "--list"],
                capture_output=True,
                text=True,
                timeout=5.0,
            )
            out_txt = (res.stdout or "").strip()
            if out_txt and "all snaps up to date" not in out_txt.lower():
                snap_lines = [
                    ln.strip() for ln in out_txt.splitlines()
                    if ln.strip() and not ln.lstrip().startswith(("Name ", "Name	"))
                ]
                if snap_lines:
                    app_cnt += len(snap_lines)
                    any_ok = True
        except (OSError, subprocess.SubprocessError):
            pass

    if shutil.which("flatpak"):
        try:
            res = subprocess.run(
                ["flatpak", "remote-ls", "--updates", "--columns=application"],
                capture_output=True,
                text=True,
                timeout=6.0,
            )
            if res.returncode == 0:
                fp_apps = [
                    ln.strip() for ln in (res.stdout or "").splitlines()
                    if ln.strip()
                ]
                if fp_apps:
                    app_cnt += len(fp_apps)
                    any_ok = True
        except (OSError, subprocess.SubprocessError):
            pass

    total_cnt = sys_cnt + app_cnt
    return sys_cnt, app_cnt, total_cnt, any_ok




def normalize_allowed_ports(raw_ports):
    ports = []
    if isinstance(raw_ports, (list, tuple, set)):
        items = list(raw_ports)
    elif isinstance(raw_ports, str):
        items = re.split(r"[\s,;|]+", raw_ports.strip())
    else:
        items = []

    for it in items:
        s = str(it).strip()
        if not s:
            continue
        m = re.fullmatch(r"(\d{1,5})(?:/(?:tcp|udp))?", s, re.IGNORECASE)
        if m:
            p_num = int(m.group(1))
            if 1 <= p_num <= 65535 and p_num not in ports:
                ports.append(p_num)
    return ports


def extract_allowed_ports(app_cfg, cache_cfg):
    for src in (cache_cfg, app_cfg):
        if isinstance(src, dict) and "allowed_ports" in src:
            return normalize_allowed_ports(src.get("allowed_ports"))
    return []




def normalize_allowed_apps(raw_apps):
    apps = []
    if isinstance(raw_apps, (list, tuple, set)):
        items = list(raw_apps)
    elif isinstance(raw_apps, str):
        items = re.split(r"[,;|]+", raw_apps.strip())
    else:
        items = []
    for it in items:
        s = str(it).strip().lower()
        if s and s not in apps:
            apps.append(s)
    return apps


def extract_allowed_apps(app_cfg, cache_cfg):
    for d in (cache_cfg, app_cfg):
        if isinstance(d, dict) and "allowed_apps" in d:
            return normalize_allowed_apps(d.get("allowed_apps"))
    return [
        "networkmanager",
        "nm-applet",
        "dnsmasq",
        "systemd-resolve",
        "systemd-resolved",
        "wpa_supplicant",
        "dhclient",
    ]


def _proc_name_from_pid(pid_val):
    try:
        pid_int = int(pid_val)
        if pid_int <= 0:
            return ""
        comm_path = Path(f"/proc/{pid_int}/comm")
        if comm_path.is_file():
            comm = comm_path.read_text(encoding="utf-8", errors="replace").strip().lower()
            if comm:
                return comm
    except (OSError, ValueError):
        pass
    return ""


def get_listening_port_processes():
    """Zwraca mapę {(proto, port): set_of_process_names} z ss -tuanpe + /proc/<pid>/comm + cgroup."""
    proc_map = {}
    if not shutil.which("ss"):
        return proc_map

    out_text = ""
    for cmd in (["ss", "-tuanpe"], ["sudo", "-n", "ss", "-tuanpe"], ["ss", "-tulnp"]):
        try:
            res = subprocess.run(cmd, capture_output=True, text=True, timeout=3.0)
            if res.returncode == 0 and res.stdout:
                out_text = res.stdout
                if "users:(" in out_text or "cgroup:" in out_text:
                    break
        except (OSError, subprocess.SubprocessError):
            continue

    for line in out_text.splitlines()[1:]:
        cols = line.split()
        if len(cols) < 5:
            continue
        proto = cols[0].strip().lower()
        state = cols[1].strip().upper()
        if proto == "udp" and state not in ("UNCONN", "ESTAB"):
            continue
        if proto == "tcp" and state not in ("LISTEN", "UNCONN"):
            continue
        local_addr = cols[4].strip()
        _, p_num = split_ss_local_address(local_addr)
        if p_num is None:
            continue
        names = set()
        for m in re.finditer(r'users:\(\("([^"]+)"(?:,pid=(\d+))?', line):
            p_name = (m.group(1) or "").strip().lower()
            pid_str = (m.group(2) or "").strip()
            if p_name:
                names.add(p_name)
            if pid_str:
                real_comm = _proc_name_from_pid(pid_str)
                if real_comm:
                    names.add(real_comm)
        for cg in re.finditer(r"cgroup:(\S+)", line):
            cg_path = cg.group(1).strip().lower()
            if "networkmanager" in cg_path:
                names.add("networkmanager")
            for svc_tok in ("dnsmasq", "systemd-resolved", "wpa_supplicant", "dhclient"):
                if svc_tok in cg_path:
                    names.add(svc_tok)
        if names:
            proc_map.setdefault((proto, p_num), set()).update(names)
    return proc_map
def split_ss_local_address(addr_str):
    raw = str(addr_str or "").strip()
    if not raw:
        return "", None
    if ":" not in raw:
        return raw, None
    host_part, _, port_part = raw.rpartition(":")
    host_clean = host_part.strip("[]")
    port_clean = re.sub(r"\D.*$", "", port_part.strip())
    if not port_clean.isdigit():
        return host_clean, None
    p_num = int(port_clean)
    if not (1 <= p_num <= 65535):
        return host_clean, None
    return host_clean, p_num


def _parse_sig_version_and_date(raw_str):
    """Wyciąga (wersja_sygnatur, data_yyyymmdd_lub_iso) z napisu typu '3232 - 20261209' lub '3232/2026-12-09'."""
    s = str(raw_str or "").strip()
    if not s:
        return "", ""
    ver = ""
    date_str = ""
    m_ver = re.search(r"\b(syg\.?\s*)?(\d{2,6})\b", s, re.IGNORECASE)
    if m_ver:
        ver = m_ver.group(2)
    m_d8 = re.search(r"\b(20\d{2})(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\b", s)
    if m_d8:
        date_str = f"{m_d8.group(1)}-{m_d8.group(2)}-{m_d8.group(3)}"
    else:
        m_iso = re.search(r"\b(20\d{2})[-/.](0[1-9]|1[0-2])[-/.](0[1-9]|[12]\d|3[01])\b", s)
        if m_iso:
            date_str = f"{m_iso.group(1)}-{m_iso.group(2)}-{m_iso.group(3)}"
    return ver, date_str


def inspect_clamav_status(lang="pl"):
    """Sprawdza stan ClamAV / ClamTk, wersję i datę sygnatur, dostępność nowej wersji oraz raporty skanowania."""
    installed_bins = []
    for b in ("clamscan", "clamd", "freshclam", "clamtk", "sigtool"):
        if shutil.which(b):
            installed_bins.append(b)

    svc_active = False
    if shutil.which("systemctl"):
        for svc in ("clamav-daemon", "clamav-freshclam"):
            try:
                res = subprocess.run(
                    ["systemctl", "is-active", svc],
                    capture_output=True,
                    text=True,
                    timeout=1.5,
                )
                if res.returncode == 0 and res.stdout.strip().lower() == "active":
                    svc_active = True
                    break
            except (OSError, subprocess.SubprocessError):
                continue

    installed = bool(installed_bins or svc_active or Path("/var/lib/clamav").exists() or Path("/etc/clamav").exists())
    enabled = bool(svc_active or shutil.which("clamscan") or shutil.which("clamtk"))

    sig_ver = ""
    sig_date = ""
    db_mtime = 0.0
    db_files = []
    for pat in ("/var/lib/clamav/*.cvd", "/var/lib/clamav/*.cld", "/var/lib/clamav/*.cud"):
        for p_str in glob.glob(pat):
            p = Path(p_str)
            try:
                st = p.stat()
                db_files.append((st.st_mtime, p))
                if st.st_mtime > db_mtime:
                    db_mtime = st.st_mtime
            except OSError:
                continue
    db_files.sort(key=lambda x: x[0], reverse=True)

    if shutil.which("sigtool") and db_files:
        for _, db_path in db_files[:4]:
            try:
                res = subprocess.run(
                    ["sigtool", "--info", str(db_path)],
                    capture_output=True,
                    text=True,
                    timeout=2.5,
                )
                if res.returncode == 0 and res.stdout:
                    v_m = re.search(r"^Version:\s*(\d+)", res.stdout, re.MULTILINE)
                    d_m = re.search(r"^Build time:\s*(.+)$", res.stdout, re.MULTILINE)
                    if v_m and not sig_ver:
                        sig_ver = v_m.group(1).strip()
                    if d_m and not sig_date:
                        raw_dt = d_m.group(1).strip()
                        parsed_ok = False
                        for fmt, slen in (("%d %b %Y %H:%M", 20), ("%d %b %Y", 11)):
                            try:
                                dt_parsed = datetime.datetime.strptime(raw_dt[:slen], fmt)
                                sig_date = dt_parsed.strftime("%Y-%m-%d")
                                parsed_ok = True
                                break
                            except ValueError:
                                continue
                        if not parsed_ok:
                            m_dmy = re.search(r"\b(\d{1,2})\s+([A-Za-z]{3})\s+(20\d{2})\b", raw_dt)
                            if m_dmy:
                                try:
                                    dt_p = datetime.datetime.strptime(f"{m_dmy.group(1)} {m_dmy.group(2)} {m_dmy.group(3)}", "%d %b %Y")
                                    sig_date = dt_p.strftime("%Y-%m-%d")
                                    parsed_ok = True
                                except ValueError:
                                    pass
                        if not parsed_ok:
                            _, parsed_d = _parse_sig_version_and_date(raw_dt)
                            sig_date = parsed_d if (parsed_d and len(parsed_d) == 10) else ""
                    if sig_ver and sig_date:
                        break
            except (OSError, subprocess.SubprocessError):
                continue

    if not sig_ver:
        for log_p in (Path("/var/log/clamav/freshclam.log"), Path("/var/log/clamav/clamd.log")):
            try:
                if log_p.is_file():
                    tail_txt = log_p.read_text(encoding="utf-8", errors="replace")[-8000:]
                    m_db = re.search(r"(?:daily|main|bytecode)\.(?:cvd|cld)\s+updated\s+to\s+version\s+(\d+)", tail_txt, re.IGNORECASE)
                    if m_db:
                        sig_ver = m_db.group(1).strip()
                        break
            except OSError:
                pass

    if not sig_date and db_mtime > 0:
        sig_date = datetime.datetime.fromtimestamp(db_mtime).strftime("%Y-%m-%d")

    # Sprawdzenie czy w sieci jest nowsza wersja sygnatur (np. przez host/DNS TXT lub freshclam --check)
    remote_newer = False
    remote_info = ""
    if shutil.which("host") and sig_ver:
        for rec in ("daily.cvd.clamav.net", "main.cvd.clamav.net"):
            try:
                res = subprocess.run(
                    ["host", "-t", "TXT", rec],
                    capture_output=True,
                    text=True,
                    timeout=2.0,
                )
                if res.returncode == 0 and res.stdout:
                    m_txt = re.search(r'"([^"]+)"', res.stdout)
                    if m_txt:
                        txt_val = m_txt.group(1)
                        parts = txt_val.split(":")
                        if len(parts) >= 2 and parts[1].strip().isdigit():
                            rem_ver = int(parts[1].strip())
                            if sig_ver.isdigit() and rem_ver > int(sig_ver):
                                remote_newer = True
                                remote_info = f"nowa syg {rem_ver}"
                                break
            except (OSError, subprocess.SubprocessError):
                continue

    if not remote_newer and shutil.which("freshclam"):
        try:
            res = subprocess.run(
                ["freshclam", "--check"],
                capture_output=True,
                text=True,
                timeout=3.0,
            )
            comb = f"{res.stdout or ''}\n{res.stderr or ''}".lower()
            if any(k in comb for k in ("database is outdated", "new version available", "outdated")):
                remote_newer = True
                if not remote_info:
                    remote_info = "nowa wersja dostępna"
        except (OSError, subprocess.SubprocessError):
            pass

    today_str = datetime.date.today().strftime("%Y-%m-%d")
    is_outdated = False
    if sig_date and sig_date < today_str:
        is_outdated = True
    elif db_mtime > 0 and (time.time() - db_mtime) > (36 * 3600):
        is_outdated = True

    needs_update_alert = bool(is_outdated and remote_newer)

    # Wyszukaj najnowsze raporty skanowania ClamAV / ClamTk
    report_candidates = []
    report_patterns = [
        "/var/log/clamav/*.log",
        str(Path.home() / ".clamtk" / "viruses" / "*"),
        str(Path.home() / ".local" / "share" / "clamtk" / "logs" / "*"),
        str(Path.home() / "*clam*report*.txt"),
        str(Path.home() / "*clam*scan*.log"),
    ]
    for pat in report_patterns:
        for p_str in glob.glob(pat):
            p = Path(p_str)
            try:
                if p.is_file() and p.stat().st_size > 0:
                    report_candidates.append((p.stat().st_mtime, p))
            except OSError:
                continue
    report_candidates.sort(key=lambda x: x[0], reverse=True)

    latest_report_path = ""
    latest_report_date = ""
    threat_level = "none"  # none | low | medium | high
    threat_summary = "brak zagrożeń" if lang == "pl" else "no threats"
    report_excerpt = ""

    if report_candidates:
        rmtime, rpath = report_candidates[0]
        latest_report_path = str(rpath)
        latest_report_date = datetime.datetime.fromtimestamp(rmtime).strftime("%Y-%m-%d %H:%M")
        try:
            raw_rep = rpath.read_text(encoding="utf-8", errors="replace")
            lines_rep = raw_rep.splitlines()
            report_excerpt = "\n".join(lines_rep[-25:]) if lines_rep else ""
            infected_hits = []
            for ln in lines_rep:
                m_inf = re.search(r"^(.*?):\s*(.+?)\s+FOUND\s*$", ln.strip())
                if m_inf:
                    infected_hits.append(f"{m_inf.group(1)}: {m_inf.group(2)}")
            m_sum_inf = re.search(r"Infected files:\s*(\d+)", raw_rep, re.IGNORECASE)
            inf_count = len(infected_hits)
            if m_sum_inf and m_sum_inf.group(1).isdigit():
                inf_count = max(inf_count, int(m_sum_inf.group(1)))

            if inf_count > 0:
                joined_hits = " ".join(infected_hits).lower()
                if any(w in joined_hits for w in ("trojan", "ransom", "rootkit", "exploit", "backdoor", "worm", "spyware")):
                    threat_level = "high"
                elif inf_count >= 2:
                    threat_level = "medium"
                else:
                    threat_level = "low"
                if lang == "pl":
                    threat_summary = f"wykryto ({inf_count}) [{threat_level}]"
                else:
                    threat_summary = f"detected ({inf_count}) [{threat_level}]"
            else:
                threat_level = "none"
                threat_summary = f"ok ({latest_report_date[:10]})" if lang == "pl" else f"ok ({latest_report_date[:10]})"
        except OSError:
            pass

    ver_part = f"syg {sig_ver}" if sig_ver else ""
    date_part = sig_date if sig_date else ""
    if ver_part and date_part:
        sig_label = f"{ver_part}  - {date_part}"
    else:
        sig_label = ver_part or date_part or ("brak syg" if lang == "pl" else "no sig")

    state_word = ("ON" if enabled else "OFF") if installed else ("OFF" if lang == "en" else "BRAK")
    if lang == "pl":
        line_plain = f"ClamAV {state_word}, {sig_label} | {threat_summary}"
    else:
        line_plain = f"ClamAV {state_word}, {sig_label} | {threat_summary}"

    return {
        "installed": installed,
        "enabled": enabled,
        "sig_ver": sig_ver,
        "sig_date": sig_date,
        "sig_label": sig_label,
        "is_outdated": is_outdated,
        "remote_newer": remote_newer,
        "remote_info": remote_info,
        "needs_update_alert": needs_update_alert,
        "threat_level": threat_level,
        "threat_summary": threat_summary,
        "latest_report_path": latest_report_path,
        "latest_report_date": latest_report_date,
        "report_excerpt": report_excerpt,
        "line_plain": line_plain,
    }

def run_readonly_security_check(tr, lang="pl", prev_snapshot=None, allowed_ports=None, allowed_apps=None):
    manual_txt = tr("sec_manual")
    now_ts = time.time()
    checked_time = datetime.datetime.now().strftime("%H:%M:%S")
    checked_full = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    detail_lines = [f"Czas sprawdzenia: {checked_full}", ""]
    prev = prev_snapshot if isinstance(prev_snapshot, dict) else {}

    updates_status = manual_txt
    updates_overdue_red = False
    updates_since_ts = parse_float_loose(prev.get("updates_since_ts", 0.0), 0.0)

    sys_cnt, app_cnt, total_cnt, upd_ok = _classify_upgradable_packages()
    if upd_ok:
        if total_cnt > 0:
            if updates_since_ts <= 0.0:
                updates_since_ts = now_ts
            elapsed_days = (now_ts - updates_since_ts) / 86400.0
            updates_overdue_red = elapsed_days >= 1.0
            if lang == "pl":
                updates_status = f"{total_cnt} dostępne ({sys_cnt} system {app_cnt} aplikacje)"
            else:
                updates_status = f"{total_cnt} available ({sys_cnt} system {app_cnt} apps)"
        else:
            updates_since_ts = 0.0
            updates_overdue_red = False
            updates_status = "0"
    else:
        updates_since_ts = 0.0
        updates_overdue_red = False
        updates_status = manual_txt

    detail_lines.append(
        f"• {tr('sec_updates')}: {updates_status}"
        + (" [zaległe >= 24h]" if updates_overdue_red else "")
    )

    ufw_status = manual_txt
    ufw_enabled = None
    try:
        with open("/etc/ufw/ufw.conf", encoding="utf-8") as f:
            for line in f:
                if line.strip().lower().startswith("enabled="):
                    ufw_enabled = line.strip().split("=", 1)[1].strip().lower() == "yes"
                    break
    except OSError:
        ufw_enabled = None

    if ufw_enabled is True:
        ufw_status = tr("sec_on")
    elif ufw_enabled is False:
        ufw_status = tr("sec_off")
    elif shutil.which("ufw"):
        try:
            res = subprocess.run(["ufw", "status"], capture_output=True, text=True, timeout=2.0)
            out_low = f"{res.stdout or ''} {res.stderr or ''}".lower()
            if "status: active" in out_low:
                ufw_status = tr("sec_on")
            elif "status: inactive" in out_low:
                ufw_status = tr("sec_off")
        except (OSError, subprocess.SubprocessError):
            ufw_status = manual_txt
    detail_lines.append(f"• {tr('sec_ufw')}: {ufw_status}")

    usage_now = read_json(NET_STATE_FILE)
    app_cfg_now = read_json(CONFIG_FILE)
    vpn_status_txt, _ = detect_vpn_status_and_flag(usage_now, app_cfg_now, "brak" if lang == "pl" else "none")
    ks_enabled = bool(app_cfg_now.get("vpn_killswitch_enabled"))
    ks_state_txt = tr("sec_on") if ks_enabled else tr("sec_off")
    ks_prof = str(app_cfg_now.get("vpn_killswitch_profile") or "").strip()
    ks_suffix = f" ({ks_prof})" if (ks_enabled and ks_prof) else ""
    detail_lines.append(f"• VPN: {vpn_status_txt}")
    detail_lines.append(f"• Kill switch (UFW): {ks_state_txt}{ks_suffix}")

    reboot_req = os.path.exists("/var/run/reboot-required")
    reboot_status = tr("sec_yes") if reboot_req else tr("sec_no")
    detail_lines.append(f"• {tr('sec_reboot')}: {reboot_status}")

    allowed_set = set(normalize_allowed_ports(allowed_ports or []))
    allowed_apps_set = set(normalize_allowed_apps(allowed_apps or []))
    proc_map = get_listening_port_processes()
    services_status = manual_txt
    listening_list = []
    unexpected_ports = []
    unexpected_entries = []
    trusted_app_ports = []
    if shutil.which("ss"):
        try:
            res = subprocess.run(["ss", "-tuan"], capture_output=True, text=True, timeout=3.0)
            if res.returncode == 0 and res.stdout:
                for line in res.stdout.splitlines()[1:]:
                    cols = line.split()
                    if len(cols) >= 5:
                        proto = cols[0].strip().lower()
                        state = cols[1].strip().upper()
                        if proto == "udp" and state not in ("UNCONN", "ESTAB"):
                            continue
                        if proto == "tcp" and state not in ("LISTEN", "UNCONN"):
                            continue
                        local_addr = cols[4].strip()
                        listening_list.append(f"{proto} {local_addr}")
                        _, p_num = split_ss_local_address(local_addr)
                        if p_num is not None:
                            p_procs = proc_map.get((proto, p_num), set())
                            app_trusted = bool(p_procs and (p_procs & allowed_apps_set))
                            if p_num in allowed_set or app_trusted:
                                if app_trusted and p_num not in allowed_set:
                                    p_str = ", ".join(sorted(p_procs))
                                    t_lbl = f"{proto}/{p_num} ({p_str})"
                                    if t_lbl not in trusted_app_ports:
                                        trusted_app_ports.append(t_lbl)
                                continue
                            if p_num not in unexpected_ports:
                                unexpected_ports.append(p_num)
                            proc_suffix = f" [{', '.join(sorted(p_procs))}]" if p_procs else ""
                            entry = f"{proto}/{p_num} ({local_addr}){proc_suffix}"
                            if entry not in unexpected_entries:
                                unexpected_entries.append(entry)
                cnt = len(listening_list)
                services_status = (
                    f"{cnt} porty nasłuchujące" if lang == "pl" else f"{cnt} listening ports"
                )
        except (OSError, subprocess.SubprocessError):
            services_status = manual_txt
    nm_sockets = []
    for (pr, pn), pnames in sorted(proc_map.items()):
        if any("networkmanager" in n or n == "nm-applet" for n in pnames):
            nm_sockets.append(f"{pr}/{pn}")

    unexpected_ports_red = len(unexpected_ports) > 0
    detail_lines.append(f"• {tr('sec_services')}: {services_status}")
    if listening_list:
        detail_lines.append("  Nasłuchujące gniazda: " + ", ".join(listening_list[:12]))
    if nm_sockets:
        detail_lines.append("  Nasłuchiwanie NetworkManager: " + ", ".join(nm_sockets[:12]))
    if allowed_set:
        detail_lines.append("  Dozwolone porty: " + ", ".join(str(p) for p in sorted(allowed_set)))
    if allowed_apps_set:
        detail_lines.append("  Zaufane aplikacje: " + ", ".join(sorted(allowed_apps_set)))
    if trusted_app_ports:
        detail_lines.append("  Porty zaufanych aplikacji: " + ", ".join(trusted_app_ports[:12]))
    if unexpected_entries:
        detail_lines.append("  Nieoczekiwane otwarte porty: " + ", ".join(unexpected_entries[:12]))

    lynis_report = find_latest_lynis_html_report()
    lynis_parsed = parse_lynis_html_report(lynis_report, lang=lang)
    lynis_stale_red = False
    if lynis_parsed and not lynis_parsed.get("error"):
        day_s = lynis_parsed.get("day_name") or lynis_parsed.get("date_str")
        date_s = lynis_parsed.get("date_str") or day_s
        sc = lynis_parsed.get("score")
        score_s = f"{sc}/100pkt" if sc is not None else manual_txt
        lynis_stale_red = bool(lynis_parsed.get("older_than_week"))
        if lang == "pl":
            lynis_status = f"ostatni audyt: {date_s} ({score_s})"
        else:
            lynis_status = f"last audit: {date_s} ({score_s})"
        detail_lines.append(
            f"• Lynis raport: {lynis_parsed.get('path')} ({date_s}) -> hardening index {score_s}"
            + (" [raport starszy niż tydzień]" if lynis_stale_red else "")
        )
    elif lynis_parsed and lynis_parsed.get("error"):
        lynis_status = manual_txt
        detail_lines.append(f"• Lynis błąd odczytu: {lynis_parsed.get('error')}")
    else:
        lynis_status = manual_txt
        detail_lines.append("• Lynis: nie znaleziono raportu HTML (np. /var/log/lynis*.html)")


    clam_info = inspect_clamav_status(lang=lang)
    detail_lines.append(
        f"• ClamAV: {'ON' if clam_info.get('enabled') else 'OFF'} | {clam_info.get('sig_label')} "
        f"| nieaktualna: {'TAK' if clam_info.get('is_outdated') else 'NIE'} "
        f"| nowa dostępna: {'TAK' if clam_info.get('remote_newer') else 'NIE'} "
        f"| raport: {clam_info.get('threat_summary')}"
    )
    if clam_info.get("latest_report_path"):
        detail_lines.append(f"  Ostatni raport ClamAV: {clam_info.get('latest_report_path')} ({clam_info.get('latest_report_date')})")

    return {
        "checked_ts": now_ts,
        "checked_time": checked_time,
        "updates": updates_status,
        "updates_ok": bool(upd_ok),
        "updates_total_count": total_cnt if upd_ok else 0,
        "updates_sys_count": sys_cnt if upd_ok else 0,
        "updates_app_count": app_cnt if upd_ok else 0,
        "updates_since_ts": updates_since_ts,
        "updates_overdue_red": updates_overdue_red,
        "ufw": ufw_status,
        "ufw_enabled": ufw_enabled,
        "reboot": reboot_status,
        "reboot_required": bool(reboot_req),
        "services": services_status,
        "services_count": len(listening_list) if shutil.which("ss") else None,
        "unexpected_ports": unexpected_ports,
        "unexpected_entries": unexpected_entries,
        "unexpected_ports_red": unexpected_ports_red,
        "lynis": lynis_status,
        "lynis_date": (lynis_parsed.get("date_str") if (lynis_parsed and not lynis_parsed.get("error")) else None),
        "lynis_score": (lynis_parsed.get("score") if (lynis_parsed and not lynis_parsed.get("error")) else None),
        "lynis_stale_red": lynis_stale_red,
        "clamav": clam_info,
        "details": "\n".join(detail_lines),
    }


class Dashboard(Gtk.Window):
    def __init__(self):
        super().__init__(title="System Dashboard")

        self.set_name("dashboard")
        self.set_decorated(False)
        self.set_resizable(True)
        self.always_on_top = False
        self.set_keep_above(False)
        self.set_skip_taskbar_hint(True)
        self.set_skip_pager_hint(True)
        self.set_app_paintable(True)
        self.add_events(Gdk.EventMask.BUTTON_PRESS_MASK)
        self.connect("button-press-event", self.on_any_press, "banner_block")

        screen = self.get_screen()
        monitor = screen.get_primary_monitor()
        if monitor < 0:
            monitor = 0

        geometry = screen.get_monitor_geometry(monitor)
        layout_cfg = read_json(LAYOUT_FILE)

        saved_order = layout_cfg.get("order", [])
        self.block_order = [k for k in saved_order if k in DEFAULT_BLOCK_ORDER]
        for k in DEFAULT_BLOCK_ORDER:
            if k not in self.block_order:
                self.block_order.append(k)

        saved_collapsed = layout_cfg.get("collapsed_blocks", [])
        self.collapsed_blocks = {
            k for k in saved_collapsed
            if k in DEFAULT_BLOCK_ORDER or k == "banner_block"
        }

        self.header_color = layout_cfg.get("header_color", "#51e0ad")
        if self.header_color not in FONT_COLORS.values():
            self.header_color = "#51e0ad"

        self.body_color = layout_cfg.get("body_color", "#e1f5ed")
        if self.body_color not in FONT_COLORS.values():
            self.body_color = "#e1f5ed"

        self.font_size = float(layout_cfg.get("font_size", 12.0))
        if self.font_size not in FONT_SIZES:
            self.font_size = 12.0

        self.system_fonts = self.list_system_fonts()
        saved_font_family = str(layout_cfg.get("font_family", "") or "")
        self.font_family = saved_font_family if saved_font_family in self.system_fonts else ""

        lang_mode = str(layout_cfg.get("language_mode", "auto") or "auto").lower()
        self.language_mode = lang_mode if lang_mode in ("auto", "pl", "en") else "auto"

        self.global_scale = float(layout_cfg.get("global_scale", 1.0))
        self.global_scale = max(0.6, min(2.0, self.global_scale))

        self.always_on_top = bool(layout_cfg.get("always_on_top", False))
        self.set_keep_above(self.always_on_top)
        if not self.always_on_top:
            self.set_keep_below(True)

        self.global_resize_active = False
        self.global_hovered = False
        self.resize_drag_state = None
        self.reads_paused = False

        default_right = geometry.x + geometry.width - 8
        self.anchor_right_x = int(layout_cfg.get("right_x", default_right))
        self.anchor_top_y = int(layout_cfg.get("top_y", geometry.y + 24))

        self.window_width = 280
        self.window_height = 640

        self.set_default_size(self.window_width, self.window_height)
        self.move(
            max(0, self.anchor_right_x - self.window_width),
            max(0, self.anchor_top_y),
        )

        rgba_visual = screen.get_rgba_visual()
        if rgba_visual:
            self.set_visual(rgba_visual)

        self.css_provider = Gtk.CssProvider()
        Gtk.StyleContext.add_provider_for_screen(
            Gdk.Screen.get_default(),
            self.css_provider,
            Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION,
        )
        self.install_css()

        self.cpu_previous = read_cpu_stats()
        self.cpu_history = []
        self.process_previous = {}
        self.process_cpu_total_previous = self.cpu_previous.get("cpu", (0, 0))[0]

        self.network_previous = read_network_counters()
        self.network_time_previous = time.monotonic()

        self.net_cache = self.load_initial_net_cache()
        self.widget_session_rx = 0
        self.widget_session_tx = 0
        self.widget_session_start = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")

        self.last_process_refresh = 0.0
        self.last_disk_refresh = 0.0
        self.last_json_refresh = 0.0
        self.last_vpn_refresh = 0.0
        self.current_vpn_txt = self.tr("net_vpn_none")
        self.current_vpn_flag = ""
        self.prev_vpn_connected = None
        self.vpn_autorestart_in_progress = False
        self.last_vpn_autorestart_ts = 0.0
        self.vpn_status_banner_msg = ""
        self.vpn_status_banner_until = 0.0
        self.security_snapshot = self.net_cache.get("security_snapshot") or {}

        self.blocks = {}
        self.bar_widgets = {}
        self.title_labels_map = {}
        self.content_labels_map = {}
        self.arrow_buttons = []
        self.build_ui()
        self.apply_block_order()
        self.apply_collapsed_states()
        self.apply_global_scale()
        self.refresh_outer_frame_visibility()
        self.refresh()

        self.connect("configure-event", self.on_configure)
        GLib.timeout_add(500, self.refresh_fast_net)
        GLib.timeout_add_seconds(1, self.refresh)

    def active_lang(self):
        if self.language_mode == "auto":
            return detect_system_language()
        return self.language_mode if self.language_mode in TRANSLATIONS else "pl"

    def tr(self, key):
        lang = self.active_lang()
        table = TRANSLATIONS.get(lang) or TRANSLATIONS["pl"]
        if key in table:
            return table[key]
        return TRANSLATIONS["pl"].get(key, key)

    def get_block_title(self, block_id, distro_text=""):
        key = BLOCK_TITLE_KEYS.get(block_id, "title_banner")
        base = self.tr(key)
        if block_id == "banner_block":
            return f"🖥️ {base} {distro_unicode_icon(distro_text)}"
        if block_id == "cpu_block":
            return f"⚡ {base}"
        if block_id == "ram_block":
            return f"🧠 {base}"
        if block_id == "top_cpu_block":
            return f"🔥 {base}"
        if block_id == "top_ram_block":
            return f"📊 {base}"
        if block_id == "disk_block":
            return f"💾 {base}"
        if block_id == "net_block":
            if self.current_vpn_flag:
                return f"{self.current_vpn_flag} {base}"
            return f"🌐 {base}"
        if block_id == "security_block":
            return f"🛡️ {base}"
        return base

    def list_system_fonts(self):
        names = set()
        try:
            pango_ctx = self.get_pango_context()
            for fam in pango_ctx.list_families():
                n = fam.get_name()
                if n:
                    names.add(str(n).strip())
        except Exception:
            pass
        for fallback in ("DejaVu Sans Mono", "Ubuntu Mono", "Liberation Mono", "Noto Sans"):
            names.add(fallback)
        return sorted(names, key=lambda s: s.lower())

    def load_initial_net_cache(self):
        today = datetime.date.today().strftime("%Y-%m-%d")
        month = datetime.date.today().strftime("%Y-%m")
        cached = read_json(WIDGET_NET_CACHE_FILE)
        if not cached:
            cached = {}
        usage = read_json(NET_STATE_FILE)
        app_cfg = read_json(CONFIG_FILE)

        if not isinstance(cached.get("months_history"), dict):
            cached["months_history"] = {}

        prev_month = cached.get("month_key")
        if prev_month and prev_month != month:
            prev_m_rx = int(cached.get("month_rx", 0) or 0)
            prev_m_tx = int(cached.get("month_tx", 0) or 0)
            if prev_m_rx > 0 or prev_m_tx > 0:
                cached["months_history"][prev_month] = {"rx": prev_m_rx, "tx": prev_m_tx}
            cached["month_key"] = month
            cached["month_rx"] = 0
            cached["month_tx"] = 0
        else:
            cached.setdefault("month_key", month)
            cached.setdefault("month_rx", 0)
            cached.setdefault("month_tx", 0)

        if cached.get("day_key") != today:
            cached["day_key"] = today
            cached["day_rx"] = 0
            cached["day_tx"] = 0
        else:
            cached.setdefault("day_key", today)
            cached.setdefault("day_rx", 0)
            cached.setdefault("day_tx", 0)

        # Przy starcie uwzględnij najwyższą zapisaną wartość z bieżącego dnia/miesiąca (np. jeśli zewnętrzny skrypt zapisał stan przed wyłączeniem)
        if usage.get("day_key") == today:
            u_drx = int(usage.get("day_rx", 0) or 0)
            u_dtx = int(usage.get("day_tx", 0) or 0)
            cached["day_rx"] = max(int(cached.get("day_rx", 0) or 0), u_drx)
            cached["day_tx"] = max(int(cached.get("day_tx", 0) or 0), u_dtx)

        if usage.get("month_key") == month:
            u_mrx = int(usage.get("month_rx", 0) or 0)
            u_mtx = int(usage.get("month_tx", 0) or 0)
            cached["month_rx"] = max(int(cached.get("month_rx", 0) or 0), u_mrx)
            cached["month_tx"] = max(int(cached.get("month_tx", 0) or 0), u_mtx)

        q_bytes = extract_quota_bytes({}, app_cfg, cached)
        cached["quota_bytes"] = q_bytes
        if q_bytes > 0:
            cached["quota_gb"] = round(q_bytes / (1000 ** 3), 4)
        else:
            cached.setdefault("quota_gb", 0.0)

        price, pkg_gb, curr = extract_cost_rate(app_cfg, cached)
        cached["package_price"] = price
        cached["package_gb"] = pkg_gb
        cached["currency"] = curr

        ssids = extract_hotspot_ssids(app_cfg, cached)
        cached["hotspot_ssids"] = ssids
        cached["hotspot_ssid"] = ssids[0] if ssids else ""

        if not isinstance(cached.get("months_history"), dict):
            cached["months_history"] = {}
        return cached

    def _estimate_cost_for_bytes(self, total_bytes):
        app_cfg = read_json(CONFIG_FILE)
        price, pkg_gb, curr = extract_cost_rate(app_cfg, self.net_cache)
        used_gb = max(0.0, float(total_bytes)) / (1000 ** 3)
        packages = (used_gb / pkg_gb) if pkg_gb > 0 else 0.0
        cost = packages * price
        return cost, curr, packages

    def _collect_months_map(self):
        months = {}
        hist = self.net_cache.get("months_history")
        if isinstance(hist, dict):
            for k, v in hist.items():
                if isinstance(v, dict):
                    b_val = parse_float_loose(v.get("rx", 0), 0.0) + parse_float_loose(v.get("tx", 0), 0.0)
                else:
                    b_val = parse_float_loose(v, 0.0)
                months[str(k)] = max(0.0, b_val)

        cur_month = self.net_cache.get("month_key") or datetime.date.today().strftime("%Y-%m")
        cur_total = float(int(self.net_cache.get("month_rx", 0) or 0) + int(self.net_cache.get("month_tx", 0) or 0))
        if cur_total > 0 or cur_month not in months:
            months[cur_month] = max(months.get(cur_month, 0.0), cur_total)
        return dict(sorted(months.items()))

    def _style_system_dialog(self, dialog):
        is_dark = detect_system_dark_theme()
        settings = Gtk.Settings.get_default()
        if settings is not None:
            try:
                settings.set_property("gtk-application-prefer-dark-theme", bool(is_dark))
            except Exception:
                pass
        dialog.set_decorated(True)
        dialog.set_skip_taskbar_hint(False)
        dialog.set_skip_pager_hint(False)
        dialog.set_keep_above(False)
        dialog.set_app_paintable(False)
        dialog.set_opacity(1.0)
        try:
            screen = dialog.get_screen()
            if screen is not None and screen.get_system_visual() is not None:
                dialog.set_visual(screen.get_system_visual())
        except Exception:
            pass

        if is_dark:
            bg, fg, btn_bg, btn_fg, bdr = "#1e2229", "#f0f4f8", "#2c323d", "#ffffff", "#3b4352"
            ent_bg, ent_fg, ent_caret, ent_sel_bg, ent_sel_fg = "#11151b", "#ffffff", "#51e0ad", "#2d6a56", "#ffffff"
        else:
            bg, fg, btn_bg, btn_fg, bdr = "#f6f8fa", "#14181f", "#e6ebf0", "#14181f", "#c8d1dc"
            ent_bg, ent_fg, ent_caret, ent_sel_bg, ent_sel_fg = "#ffffff", "#0b0f14", "#0b0f14", "#b8d8ff", "#0b0f14"

        dlg_css = Gtk.CssProvider()
        css_str = (
            "dialog, dialog > box, dialog .dialog-vbox, dialog .dialog-action-area {"
            f"background-color: {bg}; color: {fg};"
            "}"
            f"dialog label {{ color: {fg}; }}"
            "dialog entry, dialog entry text, dialog entry > text {"
            f"background-color: {ent_bg}; background-image: none; color: {ent_fg}; "
            f"caret-color: {ent_caret}; -GtkWidget-cursor-color: {ent_caret}; "
            f"border: 1px solid {bdr}; border-radius: 4px; padding: 4px 8px;"
            "}"
            "dialog entry:focus, dialog entry text:focus {"
            f"border-color: #51e0ad; color: {ent_fg}; caret-color: {ent_caret};"
            "}"
            "dialog entry selection, dialog entry text selection {"
            f"background-color: {ent_sel_bg}; color: {ent_sel_fg};"
            "}"
            "dialog button {"
            f"background-color: {btn_bg}; color: {btn_fg}; border: 1px solid {bdr}; border-radius: 4px; padding: 4px 12px;"
            "}"
            "dialog button:hover { border-color: #51e0ad; }"
        )
        dlg_css.load_from_data(css_str.encode("utf-8"))
        dialog.get_style_context().add_provider(dlg_css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION + 50)
        for child in dialog.get_children():
            self._apply_css_recursive(child, dlg_css)

    def _apply_css_recursive(self, widget, provider):
        try:
            widget.get_style_context().add_provider(provider, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION + 50)
        except Exception:
            pass
        if isinstance(widget, Gtk.Container):
            for ch in widget.get_children():
                self._apply_css_recursive(ch, provider)

    def show_message(self, title, text, kind=Gtk.MessageType.INFO):
        dialog = Gtk.MessageDialog(
            transient_for=self,
            modal=True,
            message_type=kind,
            buttons=Gtk.ButtonsType.OK,
            text=title,
        )
        dialog.format_secondary_text(text)
        self._style_system_dialog(dialog)
        dialog.show_all()
        dialog.run()
        dialog.destroy()

    def show_about_dialog(self):
        dialog = Gtk.Dialog(
            title=self.tr("about_title").format(name=APP_NAME, version=APP_VERSION),
            transient_for=self,
            modal=True,
        )
        dialog.add_button("OK", Gtk.ResponseType.OK)
        dialog.set_default_size(460, 320)

        content = dialog.get_content_area()
        content.set_spacing(8)
        content.set_border_width(14)

        lbl_head = Gtk.Label()
        lbl_head.set_xalign(0)
        lbl_head.set_markup(
            f"<b>{html.escape(APP_NAME)}</b>  <tt>{html.escape(APP_VERSION)}</tt>"
        )
        content.pack_start(lbl_head, False, False, 0)

        lbl_desc = Gtk.Label(label=self.tr("about_desc"))
        lbl_desc.set_xalign(0)
        lbl_desc.set_line_wrap(True)
        content.pack_start(lbl_desc, False, False, 0)

        lbl_lic_title = Gtk.Label()
        lbl_lic_title.set_xalign(0)
        lbl_lic_title.set_markup(f"<b>{html.escape(self.tr('about_license_header'))}</b>")
        content.pack_start(lbl_lic_title, False, False, 0)

        lbl_lic = Gtk.Label(label=self.tr("about_license_body"))
        lbl_lic.set_xalign(0)
        lbl_lic.set_line_wrap(True)
        lbl_lic.set_selectable(True)
        content.pack_start(lbl_lic, True, True, 0)

        self._style_system_dialog(dialog)
        dialog.show_all()
        dialog.run()
        dialog.destroy()

    def run_cmd(self, args, timeout=15):
        try:
            res = subprocess.run(
                args,
                capture_output=True,
                text=True,
                timeout=timeout,
            )
            out = (res.stdout or "").strip()
            if res.stderr:
                out += ("\n" if out else "") + res.stderr.strip()
            return res.returncode, out
        except FileNotFoundError:
            return 127, f"Nie znaleziono polecenia: {args[0]}"
        except subprocess.TimeoutExpired:
            return 124, f"Przekroczono limit czasu: {' '.join(args)}"
        except OSError as exc:
            return 1, str(exc)

    def set_colored_lines(self, label_widget, line_specs):
        parts = []
        ani_pt = self.font_size * 2.0
        for item in line_specs:
            plain = item[0]
            is_alert = item[1]
            double_height = item[2] if len(item) > 2 else False
            custom_markup = item[3] if len(item) > 3 else None

            inner = custom_markup if custom_markup is not None else html.escape(plain)
            attrs = []
            if double_height:
                attrs.append(f'size="{int(ani_pt * 1024)}"')
            if is_alert:
                attrs.append(f'foreground="{ALERT_COLOR}"')
            if attrs:
                parts.append(f'<span {" ".join(attrs)}>{inner}</span>')
            else:
                parts.append(inner)
        label_widget.set_markup("\n".join(parts))

    def format_percent_bar_line(self, prefix_and_pct, percent, width):
        filled_str, empty_str = make_bar_parts(percent, width)
        tier_col = percent_to_tier_color(percent)
        plain = f"{prefix_and_pct} {filled_str}{empty_str}"
        markup = (
            f"{html.escape(prefix_and_pct)} "
            f'<span foreground="{tier_col}">{html.escape(filled_str)}</span>'
            f"{html.escape(empty_str)}"
        )
        return plain, markup

    def get_plain_text(self, label_widget):
        return label_widget.get_text() or ""

    def install_css(self):
        font_family_rule = (
            f'font-family: "{self.font_family.replace(chr(34), "")}", monospace;'
            if self.font_family
            else "font-family: monospace;"
        )
        is_dark = detect_system_dark_theme()
        if is_dark:
            menu_bg = "#1b1f24"
            menu_fg = "#f2f5f8"
            menu_border = "#323a44"
            menu_hover_bg = "#2b3542"
            menu_hover_fg = "#ffffff"
            menu_disabled_fg = "#8b98a8"
        else:
            menu_bg = "#f6f8fa"
            menu_fg = "#161b22"
            menu_border = "#cfd7e0"
            menu_hover_bg = "#dce6f2"
            menu_hover_fg = "#0b0f14"
            menu_disabled_fg = "#6e7781"

        css = f"""
        window#dashboard {{
            background-color: transparent;
            border: none;
        }}

        scrolledwindow, viewport, frame, box, eventbox {{
            background-color: transparent;
            border: none;
        }}

        menu {{
            background-color: {menu_bg};
            color: {menu_fg};
            border: 1px solid {menu_border};
            padding: 3px;
        }}

        menu menuitem {{
            color: {menu_fg};
            background-color: transparent;
            padding: 4px 8px;
        }}

        menu menuitem:hover {{
            background-color: {menu_hover_bg};
            color: {menu_hover_fg};
        }}

        menu menuitem:disabled {{
            color: {menu_disabled_fg};
        }}

        menu separator {{
            background-color: {menu_border};
            min-height: 1px;
            margin: 2px 4px;
        }}

        .header-box {{
            background-color: transparent;
            border: none;
            padding: 0px;
        }}

        .ani-box {{
            background-color: rgba(255, 255, 255, 0.06);
            border: 1px solid rgba(81, 224, 173, 0.28);
            border-radius: 4px;
            padding: 2px 6px;
            margin-top: 2px;
            margin-bottom: 2px;
        }}

        .outer-resize-frame {{
            border: 1px solid rgba(81, 224, 173, 0.95);
            border-radius: 4px;
            background-color: rgba(8, 18, 22, {BACKGROUND_ALPHA});
        }}

        .resize-dot {{
            background-color: #51e0ad;
            color: #081216;
            font-weight: bold;
            font-size: 7pt;
            border-radius: 99px;
            padding: 0 2px;
            min-width: 10px;
            min-height: 10px;
        }}

        .resize-dot:hover {{
            background-color: #ffffff;
            color: #081216;
        }}

        .title {{
            color: {self.header_color};
            font-weight: bold;
            font-size: {self.font_size + 0.5}pt;
        }}

        .collapsed-header {{
            opacity: 0.45;
        }}

        .data {{
            color: {self.body_color};
            {font_family_rule}
            font-size: {self.font_size}pt;
        }}

        .sec-mini-btn {{
            color: {self.header_color};
            background-color: rgba(255, 255, 255, 0.06);
            border: 1px solid rgba(81, 224, 173, 0.35);
            border-radius: 3px;
            padding: 0 5px;
            font-size: {max(7.5, self.font_size - 2.0)}pt;
            min-height: 15px;
        }}

        .sec-mini-btn:hover {{
            background-color: rgba(81, 224, 173, 0.20);
            color: #ffffff;
        }}

        button {{
            color: {self.header_color};
            background: transparent;
            border: none;
            padding: 0 2px;
            min-height: 16px;
            min-width: 16px;
        }}

        button:hover {{
            color: #ffffff;
        }}
        """
        self.css_provider.load_from_data(css.encode("utf-8"))

    def measure_text_px(self, text):
        if not text:
            return 0, 0
        layout = self.hw_user_label.create_pango_layout(text)
        w, h = layout.get_pixel_size()
        return w, h

    def estimate_label_height_px(self, block_id, lbl):
        txt = self.get_plain_text(lbl)
        if not txt:
            return 0
        _, base_h = self.measure_text_px(txt)
        return int(base_h + 6)

    def compute_bar_width(self, reserved_chars=13):
        max_chars = 28
        for block_id, lbl in getattr(self, "content_labels_map", {}).items():
            if block_id in self.collapsed_blocks or not lbl.get_visible():
                continue
            txt = self.get_plain_text(lbl)
            for line in txt.splitlines():
                if line.startswith(("ALL ", "CPU", "RAM ", "SWAP ")):
                    continue
                if len(line) > max_chars:
                    max_chars = len(line)
        return max(8, max_chars - reserved_chars)

    def fit_size_to_content(self, force=False):
        if self.resize_drag_state is not None:
            return
        if self.global_resize_active and not force:
            return

        max_line_px = 0
        total_text_h = 0

        for block_id, lbl in self.content_labels_map.items():
            if block_id in self.collapsed_blocks or not lbl.get_visible():
                continue
            if block_id == "cpu_block" and hasattr(self, "cpu_spark_box") and self.cpu_spark_box.get_visible():
                spark_txt = self.get_plain_text(self.cpu_spark_label)
                if spark_txt:
                    ani_pt = self.font_size * 2.0
                    layout = self.hw_user_label.create_pango_layout(spark_txt)
                    fdesc = Pango.FontDescription(
                        f'"{self.font_family or "monospace"}" {ani_pt:g}'
                    )
                    layout.set_font_description(fdesc)
                    sw, sh = layout.get_pixel_size()
                    if sw + 16 > max_line_px:
                        max_line_px = sw + 16
                    total_text_h += sh + 8
            txt = self.get_plain_text(lbl)
            w, _ = self.measure_text_px(txt)
            if w > max_line_px:
                max_line_px = w
            total_text_h += self.estimate_label_height_px(block_id, lbl)

        arrow_pad = 54 if self.global_resize_active else 8
        for block_id, title_lbl in getattr(self, "title_labels_map", {}).items():
            txt = self.get_plain_text(title_lbl)
            w, _ = self.measure_text_px(txt)
            extra_btn_w = 88 if (block_id == "security_block" and block_id not in self.collapsed_blocks) else 0
            title_total_w = w + arrow_pad + extra_btn_w
            if title_total_w > max_line_px:
                max_line_px = title_total_w

        extra_w = 28 if self.global_resize_active else 14
        target_w = max(220, max_line_px + extra_w)

        if hasattr(self, "top_status_label"):
            status_txt = self.get_plain_text(self.top_status_label)
            if status_txt:
                n_lines = max(1, len(status_txt.splitlines()))
                if n_lines > 1:
                    _, one_line_h = self.measure_text_px("Ag")
                    total_text_h += (n_lines - 1) * (one_line_h + 3)

        all_collapsed = all(bid in self.collapsed_blocks for bid in self.block_order)
        expanded_count = sum(1 for bid in self.block_order if bid not in self.collapsed_blocks)
        visible_headers = 1 + expanded_count
        _, one_line_h = self.measure_text_px("Ag")
        header_row_h = max(20, int(one_line_h + 6))
        headers_h = visible_headers * header_row_h
        spacing_h = (visible_headers + 2) * 5 + (24 if self.global_resize_active else 14)
        ideal_h = total_text_h + headers_h + spacing_h

        screen = self.get_screen()
        monitor = screen.get_primary_monitor()
        if monitor < 0:
            monitor = 0
        geom = screen.get_monitor_geometry(monitor)

        min_h = max(28, header_row_h + 10) if all_collapsed else 120
        target_w = min(geom.width - 8, target_w)
        target_h = min(geom.height - 16, max(min_h, ideal_h))

        max_avail_h = geom.height - 16
        needs_vscroll = ideal_h > max_avail_h
        if hasattr(self, "scroll_win"):
            self.scroll_win.set_policy(
                Gtk.PolicyType.NEVER,
                Gtk.PolicyType.AUTOMATIC if needs_vscroll else Gtk.PolicyType.NEVER,
            )

        if abs(target_w - self.window_width) > 1 or abs(target_h - self.window_height) > 1 or force:
            self.window_width = target_w
            self.window_height = target_h
            self.set_size_request(self.window_width, self.window_height)
            self.resize(self.window_width, self.window_height)
            new_x = max(geom.x, min(geom.x + geom.width - self.window_width, self.anchor_right_x - self.window_width))
            new_y = max(geom.y, min(geom.y + geom.height - self.window_height, self.anchor_top_y))
            self.move(new_x, new_y)
        elif hasattr(self, "set_size_request"):
            self.set_size_request(self.window_width, self.window_height)

    def update_pause_state(self):
        should_pause = bool(
            self.resize_drag_state is not None
            or (self.global_resize_active and self.global_hovered)
        )
        was_paused = self.reads_paused
        self.reads_paused = should_pause

        if was_paused and not should_pause:
            self.cpu_previous = read_cpu_stats()
            self.network_previous = read_network_counters()
            self.network_time_previous = time.monotonic()
            self.refresh()

    def on_configure(self, widget, event):
        if event.width >= 160 and event.height >= 120:
            self.window_width = event.width
            self.window_height = event.height
            if self.resize_drag_state is None and not self.global_resize_active:
                self.anchor_right_x = event.x + event.width
                self.anchor_top_y = event.y

    def save_layout(self):
        save_json(
            LAYOUT_FILE,
            {
                "order": self.block_order,
                "collapsed_blocks": sorted(self.collapsed_blocks),
                "width": self.window_width,
                "height": self.window_height,
                "right_x": self.anchor_right_x,
                "top_y": self.anchor_top_y,
                "header_color": self.header_color,
                "body_color": self.body_color,
                "font_size": self.font_size,
                "font_family": self.font_family,
                "language_mode": self.language_mode,
                "global_scale": self.global_scale,
                "always_on_top": self.always_on_top,
            },
        )

    def toggle_always_on_top(self):
        self.always_on_top = not self.always_on_top
        self.set_keep_above(self.always_on_top)
        self.set_keep_below(not self.always_on_top)
        if not self.always_on_top:
            self.lower()
        self.save_layout()

    def apply_collapsed_states(self):
        all_collapsed = all(bid in self.collapsed_blocks for bid in self.block_order)
        for block_id, content_lbl in self.content_labels_map.items():
            is_collapsed = block_id in self.collapsed_blocks
            content_lbl.set_visible(not is_collapsed)
            if block_id == "cpu_block" and hasattr(self, "cpu_spark_box"):
                self.cpu_spark_box.set_visible(not is_collapsed and bool(self.cpu_history))
            if block_id == "security_block" and hasattr(self, "sec_check_btn"):
                self.sec_check_btn.set_visible(not is_collapsed)

            container_tuple = self.blocks.get(block_id)
            if container_tuple:
                container_tuple[0].set_visible(not all_collapsed)

            title_lbl = self.title_labels_map.get(block_id)
            if title_lbl:
                ctx = title_lbl.get_style_context()
                if is_collapsed:
                    ctx.add_class("collapsed-header")
                else:
                    ctx.remove_class("collapsed-header")
        if hasattr(self, "update_top_status_strip"):
            self.update_top_status_strip()

    def toggle_block_collapsed(self, block_id):
        if block_id in self.collapsed_blocks:
            self.collapsed_blocks.remove(block_id)
        else:
            self.collapsed_blocks.add(block_id)
        self.apply_collapsed_states()
        self.fit_size_to_content(force=True)
        self.save_layout()

    def get_cpu_graph_target_width(self):
        sample_line = f"{'ALL':<4} {'100.0':>5}% {'█' * max(4, self.compute_bar_width(reserved_chars=15))}"
        w, _ = self.measure_text_px(sample_line)
        return max(120, int(w + 14))

    def apply_global_scale(self):
        for bar_id, info in self.bar_widgets.items():
            if self.global_resize_active and bar_id not in self.collapsed_blocks:
                w = max(140, int(info["base_w"] * self.global_scale))
                h = max(20, int(info["base_h"] * self.global_scale))
                info["box"].set_size_request(w, h)
            else:
                info["box"].set_size_request(-1, -1)
        if hasattr(self, "cpu_spark_box") and hasattr(self, "cpu_spark_label"):
            if "cpu_block" not in self.collapsed_blocks:
                target_w = self.get_cpu_graph_target_width()
                if self.global_resize_active:
                    target_w = max(120, int(target_w * self.global_scale))
                self.cpu_spark_box.set_size_request(target_w, -1)
            else:
                self.cpu_spark_box.set_size_request(-1, -1)
        self.update_cpu()

    def refresh_arrows_visibility(self):
        for btn in self.arrow_buttons:
            if self.global_resize_active:
                btn.show()
            else:
                btn.hide()

    def refresh_outer_frame_visibility(self):
        ctx = self.outer_frame_ev.get_style_context()
        if self.global_resize_active:
            ctx.add_class("outer-resize-frame")
            self.top_row.show_all()
            self.bottom_row.show_all()
            self.l_dot.show_all()
            self.r_dot.show_all()
        else:
            ctx.remove_class("outer-resize-frame")
            self.top_row.hide()
            self.bottom_row.hide()
            self.l_dot.hide()
            self.r_dot.hide()
        self.apply_collapsed_states()
        self.refresh_arrows_visibility()

    def toggle_global_resize_mode(self):
        self.global_resize_active = not self.global_resize_active
        self.resize_drag_state = None
        if not self.global_resize_active:
            self.global_scale = 1.0
        self.apply_global_scale()
        self.refresh_outer_frame_visibility()
        self.update_pause_state()
        self.fit_size_to_content(force=not self.global_resize_active)
        self.save_layout()

    def set_header_color(self, color_hex):
        self.header_color = color_hex
        self.install_css()
        self.save_layout()

    def set_body_color(self, color_hex):
        self.body_color = color_hex
        self.install_css()
        self.save_layout()

    def set_font_size(self, size_pt):
        self.font_size = float(size_pt)
        self.install_css()
        self.update_cpu()
        self.update_memory()
        self.fit_size_to_content(force=True)
        self.save_layout()

    def set_font_family(self, family_name):
        self.font_family = str(family_name or "")
        self.install_css()
        self.update_cpu()
        self.update_memory()
        self.fit_size_to_content(force=True)
        self.save_layout()

    def set_language_mode(self, mode):
        self.language_mode = mode if mode in ("auto", "pl", "en") else "auto"
        self.last_vpn_refresh = 0.0
        if hasattr(self, "sec_check_btn"):
            self.sec_check_btn.set_label(self.tr("btn_check_now"))
        self.update_hw_user_bar()
        self.refresh()
        self.fit_size_to_content(force=True)
        self.save_layout()

    def move_block(self, block_id, delta):
        idx = self.block_order.index(block_id)
        new_idx = idx + delta
        if 0 <= new_idx < len(self.block_order):
            self.block_order[idx], self.block_order[new_idx] = (
                self.block_order[new_idx],
                self.block_order[idx],
            )
            self.apply_block_order()
            self.save_layout()

    def apply_block_order(self):
        for widget in list(self.blocks_container.get_children()):
            self.blocks_container.remove(widget)

        for idx, block_id in enumerate(self.block_order):
            container, up_btn, down_btn = self.blocks[block_id]
            up_btn.set_sensitive(idx > 0)
            down_btn.set_sensitive(idx < len(self.block_order) - 1)
            self.blocks_container.pack_start(container, False, False, 0)

        self.blocks_container.show_all()
        self.apply_collapsed_states()
        self.refresh_arrows_visibility()

    def make_outer_dot(self, handle_id):
        ev = Gtk.EventBox()
        ev.set_visible_window(True)
        ev.add_events(
            Gdk.EventMask.BUTTON_PRESS_MASK
            | Gdk.EventMask.BUTTON_RELEASE_MASK
            | Gdk.EventMask.POINTER_MOTION_MASK
        )
        lbl = Gtk.Label(label="●")
        lbl.get_style_context().add_class("resize-dot")
        ev.add(lbl)

        ev.connect("button-press-event", self.on_outer_dot_press, handle_id)
        ev.connect("motion-notify-event", self.on_outer_dot_motion, handle_id)
        ev.connect("button-release-event", self.on_outer_dot_release)
        return ev

    def on_outer_dot_press(self, widget, event, handle_id):
        if event.button == 1 and self.global_resize_active:
            self.resize_drag_state = {
                "start_x": event.x_root,
                "start_y": event.y_root,
                "start_scale": self.global_scale,
                "start_w": self.window_width,
                "start_h": self.window_height,
                "handle": handle_id,
            }
            self.update_pause_state()
            return True
        return False

    def on_outer_dot_motion(self, widget, event, handle_id):
        if not self.resize_drag_state or not self.global_resize_active:
            return False

        dx = event.x_root - self.resize_drag_state["start_x"]
        dy = event.y_root - self.resize_drag_state["start_y"]

        if handle_id in ("R", "TR", "BR"):
            delta_scale = dx / 260.0
        elif handle_id in ("L", "TL", "BL"):
            delta_scale = -dx / 260.0
        elif handle_id in ("B",):
            delta_scale = dy / 320.0
        else:
            delta_scale = -dy / 320.0

        new_scale = max(0.6, min(2.0, self.resize_drag_state["start_scale"] + delta_scale))
        self.global_scale = round(new_scale, 3)
        self.apply_global_scale()

        new_w = max(200, int(self.resize_drag_state["start_w"] * (self.global_scale / self.resize_drag_state["start_scale"])))
        new_h = max(180, int(self.resize_drag_state["start_h"] * (self.global_scale / self.resize_drag_state["start_scale"])))
        self.window_width = new_w
        self.window_height = new_h
        self.resize(new_w, new_h)
        self.move(max(0, self.anchor_right_x - new_w), max(0, self.anchor_top_y))
        return True

    def on_outer_dot_release(self, widget, event):
        if self.resize_drag_state and self.global_resize_active:
            self.resize_drag_state = None
            self.save_layout()
            self.update_pause_state()
            return True
        return False

    def on_outer_enter(self, widget, event):
        if event.detail != Gdk.NotifyType.INFERIOR:
            self.global_hovered = True
            self.update_pause_state()
        return False

    def on_outer_leave(self, widget, event):
        if event.detail != Gdk.NotifyType.INFERIOR:
            self.global_hovered = False
            self.update_pause_state()
        return False

    def on_top_header_press(self, widget, event):
        if event.button == 1 and event.type == getattr(Gdk.EventType, "2BUTTON_PRESS"):
            self.collapsed_blocks.clear()
            self.apply_collapsed_states()
            self.fit_size_to_content(force=True)
            self.save_layout()
            return True
        if event.button == 3:
            self.install_css()
            menu = self.build_context_menu("banner_block")
            menu.popup_at_pointer(event)
            return True
        if event.button == 1 and event.type == Gdk.EventType.BUTTON_PRESS and not self.global_resize_active:
            toplevel = self.get_toplevel()
            if isinstance(toplevel, Gtk.Window):
                toplevel.begin_move_drag(
                    event.button,
                    int(event.x_root),
                    int(event.y_root),
                    event.time,
                )
        return False

    def on_header_title_press(self, widget, event, block_id):
        if event.button == 1 and event.type == Gdk.EventType.BUTTON_PRESS:
            self.toggle_block_collapsed(block_id)
            return True
        return False

    def on_any_press(self, widget, event, bar_id="banner_block"):
        if event.button == 3:
            self.install_css()
            menu = self.build_context_menu(bar_id)
            menu.popup_at_pointer(event)
            return True

        if event.button == 1 and not self.global_resize_active:
            toplevel = self.get_toplevel()
            if isinstance(toplevel, Gtk.Window):
                toplevel.begin_move_drag(
                    event.button,
                    int(event.x_root),
                    int(event.y_root),
                    event.time,
                )
        return False

    def make_block_bar(self, block_id):
        bar = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=2)

        title_ev = Gtk.EventBox()
        title_ev.set_visible_window(False)
        title_ev.add_events(Gdk.EventMask.BUTTON_PRESS_MASK)

        lbl = Gtk.Label(label=self.get_block_title(block_id))
        lbl.get_style_context().add_class("title")
        lbl.set_xalign(0)
        title_ev.add(lbl)
        title_ev.set_tooltip_text("Kliknij, aby schować/pokazać treść")
        title_ev.connect("button-press-event", self.on_header_title_press, block_id)

        bar.pack_start(title_ev, True, True, 0)
        self.all_title_labels.append(lbl)
        self.title_labels_map[block_id] = lbl

        if block_id == "security_block":
            self.sec_check_btn = Gtk.Button(label=self.tr("btn_check_now"))
            self.sec_check_btn.set_relief(Gtk.ReliefStyle.NONE)
            self.sec_check_btn.set_no_show_all(True)
            self.sec_check_btn.get_style_context().add_class("sec-mini-btn")
            self.sec_check_btn.connect("clicked", lambda *_: self.update_security_block(force=True))
            bar.pack_end(self.sec_check_btn, False, False, 2)

        up_btn = Gtk.Button(label="↑")
        up_btn.set_relief(Gtk.ReliefStyle.NONE)
        up_btn.set_no_show_all(True)
        up_btn.set_tooltip_text("Przesuń blok wyżej")
        up_btn.connect("clicked", lambda *_, bid=block_id: self.move_block(bid, -1))
        bar.pack_end(up_btn, False, False, 0)

        down_btn = Gtk.Button(label="↓")
        down_btn.set_relief(Gtk.ReliefStyle.NONE)
        down_btn.set_no_show_all(True)
        down_btn.set_tooltip_text("Przesuń blok niżej")
        down_btn.connect("clicked", lambda *_, bid=block_id: self.move_block(bid, 1))
        bar.pack_end(down_btn, False, False, 0)

        self.arrow_buttons.extend([up_btn, down_btn])
        return bar, up_btn, down_btn

    def register_bar(self, bar_id, container_widget, sized_box, base_w, base_h):
        self.bar_widgets[bar_id] = {
            "container": container_widget,
            "box": sized_box,
            "base_w": base_w,
            "base_h": base_h,
        }

    def make_single_block(self, block_id, base_w, base_h):
        wrapper = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=1)
        bar, up_btn, down_btn = self.make_block_bar(block_id)

        content_box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=1)
        content_box.pack_start(bar, False, False, 0)

        if block_id == "cpu_block":
            self.cpu_spark_box = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=0)
            self.cpu_spark_box.get_style_context().add_class("ani-box")
            self.cpu_spark_box.set_halign(Gtk.Align.START)
            self.cpu_spark_box.set_hexpand(False)

            self.cpu_spark_label = Gtk.Label()
            self.cpu_spark_label.get_style_context().add_class("data")
            self.cpu_spark_label.set_xalign(1)
            self.cpu_spark_label.set_halign(Gtk.Align.END)
            self.cpu_spark_label.set_hexpand(True)
            self.cpu_spark_label.set_ellipsize(Pango.EllipsizeMode.START)
            self.cpu_spark_label.set_selectable(False)
            self.cpu_spark_box.pack_start(self.cpu_spark_label, True, True, 0)
            content_box.pack_start(self.cpu_spark_box, False, False, 0)

        value_label = Gtk.Label()
        value_label.get_style_context().add_class("data")
        value_label.set_xalign(0)
        value_label.set_selectable(False)
        content_box.pack_start(value_label, False, False, 0)

        wrapper.pack_start(content_box, False, False, 0)
        self.blocks[block_id] = (wrapper, up_btn, down_btn)
        self.register_bar(block_id, wrapper, content_box, base_w, base_h)
        self.all_data_labels.append(value_label)
        self.content_labels_map[block_id] = value_label
        return value_label

    def build_ui(self):
        self.all_data_labels = []
        self.all_title_labels = []

        scroll = Gtk.ScrolledWindow()
        self.scroll_win = scroll
        scroll.set_policy(
            Gtk.PolicyType.NEVER,
            Gtk.PolicyType.NEVER,
        )
        scroll.set_shadow_type(Gtk.ShadowType.NONE)
        self.add(scroll)

        self.outer_frame_ev = Gtk.EventBox()
        self.outer_frame_ev.set_visible_window(True)
        self.outer_frame_ev.add_events(
            Gdk.EventMask.BUTTON_PRESS_MASK
            | Gdk.EventMask.ENTER_NOTIFY_MASK
            | Gdk.EventMask.LEAVE_NOTIFY_MASK
        )
        self.outer_frame_ev.connect("button-press-event", self.on_any_press, "banner_block")
        self.outer_frame_ev.connect("enter-notify-event", self.on_outer_enter)
        self.outer_frame_ev.connect("leave-notify-event", self.on_outer_leave)
        scroll.add(self.outer_frame_ev)

        outer_grid = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=0)
        outer_grid.set_border_width(2)
        self.outer_frame_ev.add(outer_grid)

        tl = self.make_outer_dot("TL")
        t = self.make_outer_dot("T")
        tr = self.make_outer_dot("TR")
        self.l_dot = self.make_outer_dot("L")
        self.r_dot = self.make_outer_dot("R")
        bl = self.make_outer_dot("BL")
        b = self.make_outer_dot("B")
        br = self.make_outer_dot("BR")
        self.outer_dots = [tl, t, tr, self.l_dot, self.r_dot, bl, b, br]

        self.top_row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL)
        self.top_row.pack_start(tl, False, False, 0)
        self.top_row.pack_start(Gtk.Box(), True, True, 0)
        self.top_row.pack_start(t, False, False, 0)
        self.top_row.pack_start(Gtk.Box(), True, True, 0)
        self.top_row.pack_end(tr, False, False, 0)
        outer_grid.pack_start(self.top_row, False, False, 0)

        mid_row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=0)
        mid_row.pack_start(self.l_dot, False, False, 0)

        self.root = Gtk.Box(
            orientation=Gtk.Orientation.VERTICAL,
            spacing=3,
        )
        mid_row.pack_start(self.root, True, True, 0)
        mid_row.pack_end(self.r_dot, False, False, 0)
        outer_grid.pack_start(mid_row, True, True, 0)

        self.bottom_row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL)
        self.bottom_row.pack_start(bl, False, False, 0)
        self.bottom_row.pack_start(Gtk.Box(), True, True, 0)
        self.bottom_row.pack_start(b, False, False, 0)
        self.bottom_row.pack_start(Gtk.Box(), True, True, 0)
        self.bottom_row.pack_end(br, False, False, 0)
        outer_grid.pack_start(self.bottom_row, False, False, 0)

        top_status_bar = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=4)
        top_status_bar.get_style_context().add_class("header-box")

        top_status_ev = Gtk.EventBox()
        top_status_ev.set_visible_window(False)
        top_status_ev.add_events(Gdk.EventMask.BUTTON_PRESS_MASK)
        top_status_ev.connect("button-press-event", self.on_top_header_press)

        self.top_status_label = Gtk.Label()
        self.top_status_label.get_style_context().add_class("data")
        self.top_status_label.set_xalign(0)
        self.top_status_label.set_line_wrap(False)
        self.top_status_label.set_selectable(False)
        top_status_ev.add(self.top_status_label)
        top_status_bar.pack_start(top_status_ev, True, True, 0)

        close_button = Gtk.Button(label="×")
        close_button.set_relief(Gtk.ReliefStyle.NONE)
        close_button.set_tooltip_text("Zamknij widżet")
        close_button.connect("clicked", self.on_close)
        top_status_bar.pack_end(close_button, False, False, 2)
        self.root.pack_start(top_status_bar, False, False, 0)

        self.blocks_container = Gtk.Box(
            orientation=Gtk.Orientation.VERTICAL,
            spacing=3,
        )
        self.root.pack_start(self.blocks_container, False, False, 0)

        self.hw_user_label = self.make_single_block("banner_block", 240, 110)
        self.cpu_label = self.make_single_block("cpu_block", 240, 90)
        self.ram_label = self.make_single_block("ram_block", 240, 68)
        self.cpu_process_label = self.make_single_block("top_cpu_block", 240, 96)
        self.ram_process_label = self.make_single_block("top_ram_block", 240, 96)
        self.disk_label = self.make_single_block("disk_block", 240, 36)
        self.network_label = self.make_single_block("net_block", 240, 140)
        self.security_label = self.make_single_block("security_block", 240, 100)

        self.update_hw_user_bar()

    def action_mark_current_wifi_hotspot(self):
        ssid = detect_active_wifi_ssid()
        if not ssid:
            self.show_message(
                self.tr("act_mark_hotspot"),
                "Nie wykryto aktywnej sieci Wi-Fi (SSID).",
                Gtk.MessageType.INFO,
            )
            return

        app_cfg = read_json(CONFIG_FILE)
        ssids = extract_hotspot_ssids(app_cfg, self.net_cache)
        if ssid not in ssids:
            ssids.append(ssid)

        self.net_cache["hotspot_ssids"] = ssids
        self.net_cache["hotspot_ssid"] = ssid
        save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

        app_cfg["hotspot_ssids"] = ssids
        app_cfg["hotspot_ssid"] = ssid
        save_json(CONFIG_FILE, app_cfg)

        self.update_network_combined(time.monotonic())
        self.fit_size_to_content(force=True)
        self.show_message(self.tr("act_mark_hotspot"), f"Dodano SSID hotspotu: {ssid}")

    def action_set_quota_and_rate(self):
        app_cfg = read_json(CONFIG_FILE)
        cur_quota_bytes = extract_quota_bytes({}, app_cfg, self.net_cache)
        cur_quota_gb = round(cur_quota_bytes / (1000 ** 3), 2) if cur_quota_bytes > 0 else 9.0
        cur_price, cur_pkg_gb, cur_currency = extract_cost_rate(app_cfg, self.net_cache)

        dialog = Gtk.Dialog(
            title=self.tr("act_set_quota_rate"),
            transient_for=self,
            modal=True,
        )
        dialog.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        dialog.add_button("Zapisz", Gtk.ResponseType.OK)
        dialog.set_default_size(360, 220)

        content = dialog.get_content_area()
        content.set_spacing(8)
        content.set_border_width(12)

        def add_field(lbl_txt, val_txt):
            row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=8)
            lbl = Gtk.Label(label=lbl_txt)
            lbl.set_xalign(0)
            ent = Gtk.Entry()
            ent.set_text(str(val_txt))
            row.pack_start(lbl, True, True, 0)
            row.pack_end(ent, False, False, 0)
            content.pack_start(row, False, False, 0)
            return ent

        ent_quota = add_field("Kwota miesięczna (GB, 0=brak):", cur_quota_gb)
        ent_price = add_field("Cena pakietu:", cur_price)
        ent_pkg_gb = add_field("Rozmiar pakietu (GB):", cur_pkg_gb)
        ent_curr = add_field("Waluta:", cur_currency)

        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        if resp == Gtk.ResponseType.OK:
            q_gb = max(0.0, parse_float_loose(ent_quota.get_text(), cur_quota_gb))
            price = max(0.0, parse_float_loose(ent_price.get_text(), cur_price))
            pkg_gb = max(0.1, parse_float_loose(ent_pkg_gb.get_text(), cur_pkg_gb))
            currency = ent_curr.get_text().strip() or "zł"

            q_bytes = int(q_gb * (1000 ** 3)) if q_gb > 0 else 0
            self.net_cache["quota_gb"] = q_gb
            self.net_cache["quota_bytes"] = q_bytes
            self.net_cache["package_price"] = price
            self.net_cache["package_gb"] = pkg_gb
            self.net_cache["currency"] = currency
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

            app_cfg["quota_gb"] = q_gb
            app_cfg["quota_bytes"] = q_bytes
            app_cfg["package_price"] = price
            app_cfg["package_gb"] = pkg_gb
            app_cfg["currency"] = currency
            save_json(CONFIG_FILE, app_cfg)

            self.update_network_combined(time.monotonic())
            self.fit_size_to_content(force=True)
        dialog.destroy()

    def action_show_months_report(self):
        months = self._collect_months_map()
        if not months:
            txt = "Brak zapisanej historii miesięcznej."
        else:
            lines = ["Miesiąc   | Zużycie       | Koszt szac."]
            lines.append("-" * 42)
            for m_key, b_val in months.items():
                cost, curr, _ = self._estimate_cost_for_bytes(b_val)
                lines.append(f"{m_key:<9} | {format_gb_decimal(b_val):<13} | {cost:.2f} {curr}")
            txt = "\n".join(lines)
        self.show_message(self.tr("act_report_months"), txt, Gtk.MessageType.INFO)

    def action_show_yearly_scale_report(self):
        months = self._collect_months_map()
        vals = list(months.values())
        avg_bytes = (sum(vals) / len(vals)) if vals else 0.0
        year_bytes = avg_bytes * 12.0
        avg_cost, curr, _ = self._estimate_cost_for_bytes(avg_bytes)
        year_cost, _, _ = self._estimate_cost_for_bytes(year_bytes)
        lines = [
            f"Zebrane miesiące: {len(vals)}",
            f"Średnie zużycie miesięczne: {format_gb_decimal(avg_bytes)} ({avg_cost:.2f} {curr})",
            f"Skala roczna (12 mies.): {format_gb_decimal(year_bytes)} ({year_cost:.2f} {curr})",
        ]
        self.show_message(self.tr("act_report_year"), "\n".join(lines), Gtk.MessageType.INFO)

    def action_open_updates_settings(self):
        """Otwiera ustawienia źródeł i aktualizacji oprogramowania."""
        for cmd in ("software-properties-gtk", "update-manager"):
            if shutil.which(cmd):
                try:
                    subprocess.Popen(
                        [cmd],
                        stdout=subprocess.DEVNULL,
                        stderr=subprocess.DEVNULL,
                        start_new_session=True,
                    )
                    return
                except OSError:
                    continue
        self.show_message(
            self.tr("act_open_updates_settings"),
            "Nie znaleziono ustawień aktualizacji (software-properties-gtk / update-manager).",
            Gtk.MessageType.WARNING,
        )

    def _launch_terminal_with_command(self, shell_cmd):
        """Otwiera dostępny emulator terminala i wykonuje przekazaną komendę."""
        import shlex
        runner_path = "/tmp/run_dashboard_task.sh"
        runner_script = (
            "#!/usr/bin/env bash\n"
            f"{shell_cmd}\n"
            "echo ''\n"
            "read -r -p 'Naciśnij Enter, aby zamknąć...' _\n"
        )
        try:
            with open(runner_path, "w", encoding="utf-8") as rf:
                rf.write(runner_script)
            os.chmod(runner_path, 0o755)
        except OSError:
            pass

        q_runner = shlex.quote(runner_path)
        candidates = [
            ("gnome-terminal", ["gnome-terminal", "--", "bash", runner_path]),
            ("kgx", ["kgx", "-e", "bash", runner_path]),
            ("xfce4-terminal", ["xfce4-terminal", "-e", f"bash {q_runner}"]),
            ("konsole", ["konsole", "-e", "bash", runner_path]),
            ("mate-terminal", ["mate-terminal", "--", "bash", runner_path]),
            ("tilix", ["tilix", "-e", f"bash {q_runner}"]),
            ("alacritty", ["alacritty", "-e", "bash", runner_path]),
            ("kitty", ["kitty", "bash", runner_path]),
            ("x-terminal-emulator", ["x-terminal-emulator", "-e", f"bash {q_runner}"]),
            ("xterm", ["xterm", "-e", "bash", runner_path]),
        ]
        for bin_name, argv in candidates:
            if shutil.which(bin_name):
                try:
                    subprocess.Popen(
                        argv,
                        stdout=subprocess.DEVNULL,
                        stderr=subprocess.DEVNULL,
                        start_new_session=True,
                    )
                    return True
                except OSError:
                    continue
        return False
    def action_open_updates_software(self):
        """Otwiera Menedżer oprogramowania GNOME (zakładka aktualizacji), a w razie braku terminal z komendami aktualizacji."""
        if shutil.which("gnome-software"):
            try:
                subprocess.Popen(
                    ["gnome-software", "--mode=updates"],
                    stdout=subprocess.DEVNULL,
                    stderr=subprocess.DEVNULL,
                    start_new_session=True,
                )
                return
            except OSError:
                pass

        for alt_gui in ("snap-store", "plasma-discover"):
            if shutil.which(alt_gui):
                try:
                    args = [alt_gui, "--mode=updates"] if alt_gui == "snap-store" else [alt_gui]
                    subprocess.Popen(
                        args,
                        stdout=subprocess.DEVNULL,
                        stderr=subprocess.DEVNULL,
                        start_new_session=True,
                    )
                    return
                except OSError:
                    continue

        cmd_parts = ["sudo apt-get update && sudo apt-get upgrade"]
        if shutil.which("snap"):
            cmd_parts.append("sudo snap refresh")
        if shutil.which("flatpak"):
            cmd_parts.append("flatpak update")
        full_cmd = " ; ".join(cmd_parts)

        if not self._launch_terminal_with_command(full_cmd):
            self.show_message(
                self.tr("act_open_updates_software"),
                f"Nie znaleziono Menedżera oprogramowania GNOME ani terminala.\nUruchom ręcznie:\n{full_cmd}",
                Gtk.MessageType.WARNING,
            )


    def action_update_clamav_signatures(self):
        cmd = "sudo freshclam"
        if not self._launch_terminal_with_command(cmd):
            self.show_message(
                self.tr("act_update_clamav"),
                f"Nie znaleziono terminala.\nUruchom ręcznie:\n{cmd}",
                Gtk.MessageType.WARNING,
            )

    def action_open_clamtk(self):
        if shutil.which("clamtk"):
            try:
                subprocess.Popen(
                    ["clamtk"],
                    stdout=subprocess.DEVNULL,
                    stderr=subprocess.DEVNULL,
                    start_new_session=True,
                )
                return
            except OSError:
                pass
        self.show_message(
            self.tr("act_open_clamtk"),
            "Nie znaleziono programu ClamTk (clamtk).",
            Gtk.MessageType.WARNING,
        )

    def action_show_clamav_report(self):
        clam = (self.security_snapshot or {}).get("clamav") or inspect_clamav_status(lang=self.active_lang())
        rpath = clam.get("latest_report_path") or ""
        rdate = clam.get("latest_report_date") or ""
        summary = clam.get("threat_summary") or ""
        excerpt = clam.get("report_excerpt") or ""
        if not rpath:
            self.show_message(
                self.tr("act_show_clamav_report"),
                "Nie znaleziono raportu skanowania ClamAV / ClamTk.",
                Gtk.MessageType.INFO,
            )
            return
        body = f"Plik: {rpath}\nData: {rdate}\nStatus: {summary}\n\n{excerpt or '(brak treści)'}"
        self.show_message(self.tr("act_show_clamav_report"), body, Gtk.MessageType.INFO)

    def action_run_lynis_html_audit(self):
        """Uruchamia audyt Lynis w terminalu i generuje kolorowy raport HTML."""
        html_target = os.path.expanduser("~/lynis-report.html")
        log_target = "/tmp/lynis-audit.log"
        dat_target = "/tmp/lynis-report.dat"
        gen_script = "/tmp/lynis_to_html.py"
        script_code = (
            "import datetime, html, re, sys, pathlib\n"
            "src_p = pathlib.Path(sys.argv[1])\n"
            "dst_p = pathlib.Path(sys.argv[2])\n"
            "raw = src_p.read_text(encoding='utf-8', errors='replace') if src_p.exists() else ''\n"
            "e = html.escape(raw)\n"
            "e = re.sub(r'(\[\s*(WARNING|WARN)\s*\])', r'<span style=\"color:#ff4d4d;font-weight:bold\">\1</span>', e)\n"
            "e = re.sub(r'(\[\s*SUGGESTION\s*\])', r'<span style=\"color:#ffd166;font-weight:bold\">\1</span>', e)\n"
            "e = re.sub(r'(\[\s*(OK|DONE|FOUND)\s*\])', r'<span style=\"color:#51e0ad;font-weight:bold\">\1</span>', e)\n"
            "ts = datetime.datetime.now().strftime('%Y-%m-%d %H:%M:%S')\n"
            "doc = (\n"
            "  '<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>Lynis Report</title>'\n"
            "  '<style>body{background:#0d1117;color:#e6edf3;font-family:monospace;padding:24px}'\n"
            "  'pre{background:#161b22;border:1px solid #30363d;padding:16px;border-radius:6px;white-space:pre-wrap}</style></head>'\n"
            "  '<body><h1 style=\"color:#51e0ad\">Lynis System Audit</h1>'\n"
            "  '<p style=\"color:#8b949e\">' + ts + '</p><pre>' + e + '</pre></body></html>'\n"
            ")\n"
            "dst_p.write_text(doc, encoding='utf-8')\n"
        )
        try:
            with open(gen_script, "w", encoding="utf-8") as sf:
                sf.write(script_code)
        except OSError:
            pass

        lynis_cmd = (
            f"if ! command -v lynis >/dev/null 2>&1; then "
            f"  echo 'Brak zainstalowanego lynis. Zainstaluj: sudo apt install lynis'; "
            f"else "
            f"  : > {log_target}; "
            f"  sudo lynis audit system --no-colors --report-file {dat_target} 2>&1 | tee {log_target}; "
            f"  python3 {gen_script} {log_target} {html_target} && echo 'Raport HTML zapisany: {html_target}'; "
            f"fi"
        )
        if not self._launch_terminal_with_command(lynis_cmd):
            self.show_message(
                self.tr("act_run_lynis_html"),
                f"Nie znaleziono terminala.\nUruchom ręcznie:\n{lynis_cmd}",
                Gtk.MessageType.WARNING,
            )
    def action_set_allowed_ports(self):
        app_cfg = read_json(CONFIG_FILE)
        cur_ports = extract_allowed_ports(app_cfg, self.net_cache)
        cur_text = ", ".join(str(p) for p in cur_ports)
        cur_apps = extract_allowed_apps(app_cfg, self.net_cache)
        cur_apps_text = ", ".join(cur_apps)

        dialog = Gtk.Dialog(
            title=self.tr("act_set_allowed_ports"),
            transient_for=self,
            modal=True,
        )
        dialog.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        dialog.add_button("Zapisz", Gtk.ResponseType.OK)
        dialog.set_default_size(420, 210)

        content = dialog.get_content_area()
        content.set_spacing(8)
        content.set_border_width(12)

        lbl = Gtk.Label(label="Numery dozwolonych portów (np. 53, 67, 80):")
        lbl.set_xalign(0)
        content.pack_start(lbl, False, False, 0)

        ent = Gtk.Entry()
        ent.set_text(cur_text)
        content.pack_start(ent, False, False, 0)

        lbl_apps = Gtk.Label(label="Zaufane aplikacje / procesy (np. NetworkManager, dnsmasq):")
        lbl_apps.set_xalign(0)
        content.pack_start(lbl_apps, False, False, 0)

        ent_apps = Gtk.Entry()
        ent_apps.set_text(cur_apps_text)
        content.pack_start(ent_apps, False, False, 0)

        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        if resp == Gtk.ResponseType.OK:
            parsed_ports = normalize_allowed_ports(ent.get_text())
            parsed_apps = normalize_allowed_apps(ent_apps.get_text())
            self.net_cache["allowed_ports"] = parsed_ports
            self.net_cache["allowed_apps"] = parsed_apps
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

            app_cfg["allowed_ports"] = parsed_ports
            app_cfg["allowed_apps"] = parsed_apps
            save_json(CONFIG_FILE, app_cfg)

            self.update_security_block(force=True)
        dialog.destroy()
    def action_block_unexpected_ports(self):
        pkexec = shutil.which("pkexec")
        ufw = shutil.which("ufw")
        if not pkexec or not ufw:
            self.show_message("UFW", "Nie znaleziono pkexec lub ufw.", Gtk.MessageType.WARNING)
            return

        if not self.security_snapshot:
            self.update_security_block(force=True)

        ports = [
            int(p) for p in (self.security_snapshot.get("unexpected_ports") or [])
            if 1 <= int(p) <= 65535
        ]
        if not ports:
            self.show_message(
                self.tr("act_block_unexpected_ports"),
                "Brak nieoczekiwanych otwartych portów do zablokowania.",
                Gtk.MessageType.INFO,
            )
            return

        cmds = [f"{ufw} deny {p}" for p in sorted(set(ports))]
        code, output = self.run_cmd([pkexec, "sh", "-c", " && ".join(cmds)], timeout=30)
        self.update_security_block(force=True)
        if code == 0:
            self.show_message(
                self.tr("act_block_unexpected_ports"),
                "Dodano reguły blokujące (UFW deny) dla portów: " + ", ".join(str(p) for p in sorted(set(ports))),
            )
        else:
            self.show_message(
                self.tr("act_block_unexpected_ports"),
                output or "Nie udało się dodać reguł UFW.",
                Gtk.MessageType.WARNING,
            )

    def action_show_security_details(self):
        if not self.security_snapshot:
            self.update_security_block(force=True)
        details = self.security_snapshot.get("details") or self.tr("sec_manual")
        self.show_message(self.tr("act_show_sec_details"), details, Gtk.MessageType.INFO)

    def action_set_ufw_profile(self, profile_name):
        pkexec = shutil.which("pkexec")
        ufw = shutil.which("ufw")
        if not pkexec or not ufw:
            self.show_message("UFW", "Nie znaleziono pkexec lub ufw.", Gtk.MessageType.WARNING)
            return

        app_cfg = read_json(CONFIG_FILE)
        profiles = app_cfg.get("ufw_profiles") if isinstance(app_cfg.get("ufw_profiles"), dict) else {}
        pdef = profiles.get(profile_name) or {
            "incoming": "deny",
            "outgoing": "allow",
            "rules": [],
        }
        inc = pdef.get("incoming") if pdef.get("incoming") in ("allow", "deny", "reject") else "deny"
        out = pdef.get("outgoing") if pdef.get("outgoing") in ("allow", "deny", "reject") else "allow"
        rules = [str(r).strip() for r in (pdef.get("rules") or []) if isinstance(r, str) and str(r).strip()]

        cmds = [
            f"{ufw} default {inc} incoming",
            f"{ufw} default {out} outgoing",
        ] + [f"{ufw} {r}" for r in rules]

        code, output = self.run_cmd([pkexec, "sh", "-c", " && ".join(cmds)], timeout=30)
        if code == 0:
            app_cfg["ufw_profile"] = profile_name
            save_json(CONFIG_FILE, app_cfg)
            self.net_cache["ufw_profile"] = profile_name
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
            self.last_json_refresh = 0.0
            self.refresh()
            self.show_message("UFW", f"Zastosowano profil zapory: {profile_name}")
        else:
            self.show_message(
                "UFW",
                output or "Nie udało się zmienić profilu UFW albo anulowano operację.",
                Gtk.MessageType.WARNING,
            )

    def action_restart_ufw(self):
        pkexec = shutil.which("pkexec")
        ufw = shutil.which("ufw")
        if not pkexec or not ufw:
            self.show_message("UFW", "Nie znaleziono pkexec lub ufw.", Gtk.MessageType.WARNING)
            return

        code, output = self.run_cmd([pkexec, ufw, "reload"], timeout=20)
        self.last_json_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("UFW", "Przeładowano reguły zapory UFW.")
        else:
            self.show_message("UFW", output or "Nie udało się przeładować UFW.", Gtk.MessageType.WARNING)

    def _dns_target_interfaces(self):
        targets = []
        try:
            raw = Path("/proc/net/dev").read_text(encoding="utf-8", errors="replace")
            ifaces = []
            for line in raw.splitlines()[2:]:
                if ":" in line:
                    name = line.split(":", 1)[0].strip()
                    if name and name != "lo":
                        ifaces.append(name)
            for prefix in ("proton", "wg", "tun", "ppp", "wl", "en", "eth"):
                for iface in ifaces:
                    if iface.startswith(prefix) and iface not in targets:
                        targets.append(iface)
        except OSError:
            pass
        return targets or ["wlo1"]

    def action_set_dns_profile(self, profile_name, servers=None, revert=False):
        pkexec = shutil.which("pkexec")
        resolvectl = shutil.which("resolvectl")
        if not pkexec or not resolvectl:
            self.show_message("DNS", "Nie znaleziono pkexec lub resolvectl.", Gtk.MessageType.WARNING)
            return

        targets = self._dns_target_interfaces()
        cmds = []
        if revert:
            for iface in targets:
                cmds.append(f"{resolvectl} revert {iface} || true")
        else:
            srv_str = " ".join(servers or [])
            for iface in targets:
                cmds.append(f"{resolvectl} dns {iface} {srv_str} || true")

        code, output = self.run_cmd([pkexec, "sh", "-c", " && ".join(cmds)], timeout=25)
        if code == 0:
            app_cfg = read_json(CONFIG_FILE)
            app_cfg["dns_profile"] = profile_name
            save_json(CONFIG_FILE, app_cfg)
            self.net_cache["dns_profile"] = profile_name
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
            self.last_json_refresh = 0.0
            self.refresh()
            self.show_message("DNS", f"Ustawiono profil DNS: {profile_name}")
        else:
            self.show_message("DNS", output or "Nie udało się zmienić profilu DNS.", Gtk.MessageType.WARNING)

    def action_restart_service(self, service_name):
        pkexec = shutil.which("pkexec")
        systemctl = shutil.which("systemctl")
        if not pkexec or not systemctl:
            self.show_message("Usługi", "Nie znaleziono pkexec lub systemctl.", Gtk.MessageType.WARNING)
            return

        code, output = self.run_cmd([pkexec, systemctl, "restart", service_name], timeout=30)
        self.last_json_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("Usługi", f"Zrestartowano usługę: {service_name}")
        else:
            self.show_message("Usługi", output or f"Błąd restartu {service_name}.", Gtk.MessageType.WARNING)

    def get_all_vpn_profiles(self):
        """Zwraca listę wszystkich zapisanych profili VPN i WireGuard."""
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        if not os.path.exists(nmcli_bin):
            return []
        try:
            res = subprocess.run(
                [nmcli_bin, "-t", "-f", "NAME,TYPE", "connection", "show"],
                capture_output=True,
                text=True,
                timeout=3.0,
            )
            if res.returncode != 0:
                return []
            profiles = []
            seen = set()
            for line in res.stdout.splitlines():
                name, sep, ctype = line.rpartition(":")
                if not sep:
                    continue
                pname = name.strip()
                ptype = ctype.strip().lower()
                if pname and ptype in ("vpn", "wireguard") and pname not in seen:
                    seen.add(pname)
                    profiles.append(pname)
            return profiles
        except (OSError, subprocess.SubprocessError):
            return []

    def get_active_vpn_profiles(self):
        """Zwraca listę aktualnie aktywnych profili VPN i WireGuard."""
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        if not os.path.exists(nmcli_bin):
            return []
        try:
            res = subprocess.run(
                [nmcli_bin, "-t", "-f", "ACTIVE,TYPE,NAME", "connection", "show", "--active"],
                capture_output=True,
                text=True,
                timeout=3.0,
            )
            if res.returncode != 0:
                return []
            active = []
            seen = set()
            for line in res.stdout.splitlines():
                parts = line.split(":")
                if len(parts) < 3:
                    continue
                act = parts[0].strip().lower()
                ptype = parts[1].strip().lower()
                pname = ":".join(parts[2:]).strip()
                if (
                    act in ("yes", "tak")
                    and ptype in ("vpn", "wireguard")
                    and pname
                    and pname not in seen
                ):
                    seen.add(pname)
                    active.append(pname)
            return active
        except (OSError, subprocess.SubprocessError):
            return []

    def action_toggle_vpn_profile(self, profile_name, enable):
        """Włącza lub wyłącza wskazany profil VPN/WireGuard przez nmcli."""
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        has_gui = bool(os.environ.get("DISPLAY") or os.environ.get("WAYLAND_DISPLAY"))

        nm_args = ["connection", "up" if enable else "down", "id", profile_name]
        if has_gui and pkexec_bin:
            cmd = [pkexec_bin, nmcli_bin, *nm_args]
        else:
            sudo_bin = shutil.which("sudo") or "/usr/bin/sudo"
            cmd = [sudo_bin, "-n", nmcli_bin, *nm_args]

        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        self.fit_size_to_content(force=True)

        if code == 0:
            msg = (
                f"Włączono profil VPN: {profile_name}"
                if enable
                else f"Wyłączono profil VPN: {profile_name}"
            )
            self.show_message("VPN", msg, Gtk.MessageType.INFO)
        else:
            self.show_message(
                "VPN",
                out or f"Nie udało się zmienić stanu profilu VPN: {profile_name}",
                Gtk.MessageType.WARNING,
            )

    def _detect_active_vpn_ifaces(self):
        ifaces = []
        try:
            with open("/proc/net/dev", encoding="utf-8") as f:
                for line in f.readlines()[2:]:
                    iface, _, _ = line.partition(":")
                    name = iface.strip()
                    if name.startswith(("tun", "wg", "ppp", "proton", "tailscale", "nordlynx")) and name not in ifaces:
                        ifaces.append(name)
        except OSError:
            pass
        return ifaces

    def _is_killswitch_enabled(self):
        app_cfg = read_json(CONFIG_FILE)
        return bool(app_cfg.get("vpn_killswitch_enabled") or self.net_cache.get("vpn_killswitch_enabled"))

    def action_set_vpn_killswitch(self, enable):
        pkexec = shutil.which("pkexec")
        ufw = shutil.which("ufw")
        if not pkexec or not ufw:
            self.show_message("Kill switch", "Nie znaleziono pkexec lub ufw.", Gtk.MessageType.WARNING)
            return

        active_vpns = self.get_active_vpn_profiles()
        vpn_ifaces = self._detect_active_vpn_ifaces()
        app_cfg = read_json(CONFIG_FILE)

        if enable:
            if not vpn_ifaces:
                self.show_message(
                    "Kill switch",
                    "Brak aktywnego interfejsu VPN (np. wg0 / tun0). Najpierw włącz profil VPN.",
                    Gtk.MessageType.WARNING,
                )
                return

            cmds = [
                f"{ufw} default deny outgoing",
                f"{ufw} default deny incoming",
                f"{ufw} allow out on lo",
                f"{ufw} allow in on lo",
                f"{ufw} allow out 51820/udp",
                f"{ufw} allow out 1194/udp",
                f"{ufw} allow out 443/tcp",
                f"{ufw} allow out 53",
            ]
            for iface in vpn_ifaces:
                cmds.append(f"{ufw} allow out on {iface}")
            cmds.append(f"{ufw} reload")
            code, output = self.run_cmd([pkexec, "sh", "-c", " && ".join(cmds)], timeout=30)
            if code == 0:
                app_cfg["vpn_killswitch_enabled"] = True
                app_cfg["vpn_killswitch_profile"] = ", ".join(active_vpns or vpn_ifaces)
                app_cfg["vpn_killswitch_ifaces"] = vpn_ifaces
                save_json(CONFIG_FILE, app_cfg)
                self.net_cache["vpn_killswitch_enabled"] = True
                self.net_cache["vpn_killswitch_profile"] = app_cfg["vpn_killswitch_profile"]
                save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
                self.last_vpn_refresh = 0.0
                self.update_security_block(force=True)
                self.refresh()
                self.show_message(
                    "Kill switch",
                    f"Włączono kill switch (UFW) dla: {app_cfg['vpn_killswitch_profile']}",
                    Gtk.MessageType.INFO,
                )
            else:
                self.show_message(
                    "Kill switch",
                    output or "Nie udało się włączyć kill switcha w UFW.",
                    Gtk.MessageType.WARNING,
                )
        else:
            saved_ifaces = app_cfg.get("vpn_killswitch_ifaces") or vpn_ifaces
            cmds = [
                f"{ufw} default allow outgoing",
                f"{ufw} default deny incoming",
            ]
            for iface in saved_ifaces:
                cmds.append(f"{ufw} delete allow out on {iface} || true")
            cmds.append(f"{ufw} reload")
            code, output = self.run_cmd([pkexec, "sh", "-c", " && ".join(cmds)], timeout=30)
            if code == 0:
                app_cfg["vpn_killswitch_enabled"] = False
                save_json(CONFIG_FILE, app_cfg)
                self.net_cache["vpn_killswitch_enabled"] = False
                save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
                self.last_vpn_refresh = 0.0
                self.update_security_block(force=True)
                self.refresh()
                self.show_message("Kill switch", "Wyłączono kill switch (UFW).", Gtk.MessageType.INFO)
            else:
                self.show_message(
                    "Kill switch",
                    output or "Nie udało się wyłączyć kill switcha w UFW.",
                    Gtk.MessageType.WARNING,
                )

    @staticmethod
    def _split_nmcli_terse(line):
        fields = []
        field = []
        escaped = False
        for ch in line:
            if escaped:
                field.append(ch)
                escaped = False
            elif ch == "\\":
                escaped = True
            elif ch == ":":
                fields.append("".join(field))
                field = []
            else:
                field.append(ch)
        if escaped:
            field.append("\\")
        fields.append("".join(field))
        return fields

    def _list_nm_profiles(self):
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        if not os.path.exists(nmcli_bin):
            return []
        code_all, out_all = self.run_cmd([nmcli_bin, "-t", "-f", "NAME,UUID,TYPE,DEVICE", "connection", "show"], timeout=6)
        if code_all != 0:
            raise RuntimeError(out_all or "Nie udało się pobrać listy profili NetworkManager.")
        _, out_act = self.run_cmd([nmcli_bin, "-t", "-f", "UUID", "connection", "show", "--active"], timeout=6)
        active_uuids = {ln.strip() for ln in out_act.splitlines() if ln.strip()}
        profiles = []
        for line in out_all.splitlines():
            parts = self._split_nmcli_terse(line)
            if len(parts) < 4:
                continue
            name, uuid, ctype, dev = parts[:4]
            if not uuid:
                continue
            profiles.append({
                "name": name,
                "uuid": uuid,
                "type": ctype,
                "device": dev or "—",
                "active": uuid in active_uuids,
            })
        return profiles

    def _ask_text_dialog(self, title, prompt_label, initial_value="", password=False):
        dialog = Gtk.Dialog(title=title, transient_for=self, modal=True)
        dialog.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        dialog.add_button("OK", Gtk.ResponseType.OK)
        dialog.set_default_size(380, 130)

        box = dialog.get_content_area()
        box.set_spacing(8)
        box.set_border_width(12)

        lbl = Gtk.Label(label=prompt_label)
        lbl.set_xalign(0)
        box.pack_start(lbl, False, False, 0)

        ent = Gtk.Entry()
        ent.set_text(str(initial_value or ""))
        if password:
            ent.set_visibility(False)
        box.pack_start(ent, False, False, 0)

        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        val = ent.get_text() if resp == Gtk.ResponseType.OK else None
        dialog.destroy()
        return val

    def _select_nm_profile_dialog(self, title, prompt_label, only_active=None):
        try:
            profiles = self._list_nm_profiles()
        except Exception as err:
            self.show_message(title, str(err), Gtk.MessageType.WARNING)
            return None

        if only_active is True:
            profiles = [p for p in profiles if p["active"]]
        elif only_active is False:
            profiles = [p for p in profiles if not p["active"]]

        if not profiles:
            self.show_message(title, "Brak pasujących profili NetworkManager.", Gtk.MessageType.INFO)
            return None

        dialog = Gtk.Dialog(title=title, transient_for=self, modal=True)
        dialog.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        dialog.add_button("Wybierz", Gtk.ResponseType.OK)
        dialog.set_default_size(460, 150)

        box = dialog.get_content_area()
        box.set_spacing(8)
        box.set_border_width(12)

        lbl = Gtk.Label(label=prompt_label)
        lbl.set_xalign(0)
        box.pack_start(lbl, False, False, 0)

        combo = Gtk.ComboBoxText()
        for p in profiles:
            st_lbl = "aktywne" if p["active"] else "nieaktywne"
            combo.append(p["uuid"], f"{p['name']} [{p['type']} | {p['device']} | {st_lbl}]")
        combo.set_active(0)
        box.pack_start(combo, False, False, 0)

        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        chosen_uuid = combo.get_active_id() if resp == Gtk.ResponseType.OK else None
        dialog.destroy()
        return chosen_uuid

    def _confirm_dialog(self, title, text):
        dialog = Gtk.MessageDialog(
            transient_for=self,
            modal=True,
            message_type=Gtk.MessageType.QUESTION,
            buttons=Gtk.ButtonsType.YES_NO,
            text=title,
        )
        dialog.format_secondary_text(text)
        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        dialog.destroy()
        return resp == Gtk.ResponseType.YES

    def action_nm_add_wifi(self):
        ssid = self._ask_text_dialog("Dodaj Wi-Fi", "Nazwa sieci (SSID):")
        if not ssid:
            return
        password = self._ask_text_dialog("Hasło Wi-Fi", "Hasło sieci:", password=True)
        if password is None:
            return
        name = self._ask_text_dialog("Nazwa profilu", "Nazwa profilu:", initial_value=ssid)
        if not name:
            return

        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        cmd = (
            [pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]
        ) + [
            "connection", "add",
            "type", "wifi",
            "ifname", "*",
            "con-name", name,
            "ssid", ssid,
            "wifi-sec.key-mgmt", "wpa-psk",
            "wifi-sec.psk", password,
        ]
        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("NetworkManager", "Dodano profil Wi-Fi.", Gtk.MessageType.INFO)
        else:
            self.show_message("NetworkManager", out or "Nie udało się dodać profilu.", Gtk.MessageType.WARNING)

    def action_nm_edit_profile(self):
        uuid = self._select_nm_profile_dialog("Edytuj profil", "Wybierz profil do edycji:")
        if not uuid:
            return

        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        c_id, cur_name = self.run_cmd([nmcli_bin, "-g", "connection.id", "connection", "show", "uuid", uuid], timeout=8)
        c_ac, cur_auto = self.run_cmd([nmcli_bin, "-g", "connection.autoconnect", "connection", "show", "uuid", uuid], timeout=8)
        if c_id != 0 or c_ac != 0:
            self.show_message("NetworkManager", "Nie udało się odczytać właściwości profilu.", Gtk.MessageType.WARNING)
            return

        new_name = self._ask_text_dialog("Edytuj profil", "Nazwa profilu:", initial_value=cur_name.strip())
        if not new_name:
            return
        auto_raw = self._ask_text_dialog("Autoconnect", "Automatyczne łączenie? Wpisz yes albo no:", initial_value=cur_auto.strip())
        if auto_raw is None:
            return
        auto_val = auto_raw.strip().lower()
        if auto_val not in ("yes", "no", "true", "false", "1", "0"):
            self.show_message("NetworkManager", "Wpisz yes albo no.", Gtk.MessageType.WARNING)
            return

        pkexec_bin = shutil.which("pkexec")
        cmd = (
            [pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]
        ) + [
            "connection", "modify", "uuid", uuid,
            "connection.id", new_name,
            "connection.autoconnect", auto_val,
        ]
        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("NetworkManager", "Zaktualizowano profil.", Gtk.MessageType.INFO)
        else:
            self.show_message("NetworkManager", out or "Nie udało się edytować profilu.", Gtk.MessageType.WARNING)

    def action_nm_activate_profile(self):
        uuid = self._select_nm_profile_dialog("Aktywuj profil", "Wybierz profil do aktywacji:", only_active=False)
        if not uuid:
            return
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        cmd = ([pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]) + ["connection", "up", "uuid", uuid]
        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("NetworkManager", "Aktywowano profil.", Gtk.MessageType.INFO)
        else:
            self.show_message("NetworkManager", out or "Nie udało się aktywować profilu.", Gtk.MessageType.WARNING)

    def action_nm_deactivate_profile(self):
        uuid = self._select_nm_profile_dialog("Wyłącz profil", "Wybierz aktywny profil do wyłączenia:", only_active=True)
        if not uuid:
            return
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        cmd = ([pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]) + ["connection", "down", "uuid", uuid]
        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("NetworkManager", "Wyłączono profil.", Gtk.MessageType.INFO)
        else:
            self.show_message("NetworkManager", out or "Nie udało się wyłączyć profilu.", Gtk.MessageType.WARNING)

    def action_nm_delete_profile(self):
        uuid = self._select_nm_profile_dialog("Usuń profil", "Wybierz profil do usunięcia:")
        if not uuid:
            return
        if not self._confirm_dialog("Potwierdź usunięcie", "Usunąć wybrany profil? Tej operacji nie można cofnąć."):
            return
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        cmd = ([pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]) + ["connection", "delete", "uuid", uuid]
        code, out = self.run_cmd(cmd, timeout=25)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("NetworkManager", "Usunięto profil.", Gtk.MessageType.INFO)
        else:
            self.show_message("NetworkManager", out or "Nie udało się usunąć profilu.", Gtk.MessageType.WARNING)

    def action_nm_backup_profiles(self):
        chooser = Gtk.FileChooserDialog(
            title="Zapisz kopię profili",
            parent=self,
            action=Gtk.FileChooserAction.SAVE,
        )
        chooser.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        chooser.add_button("Zapisz", Gtk.ResponseType.OK)
        chooser.set_current_name("networkmanager-profiles.tar.gz")
        self._style_system_dialog(chooser)
        resp = chooser.run()
        dest = chooser.get_filename() if resp == Gtk.ResponseType.OK else None
        chooser.destroy()
        if not dest:
            return
        if not dest.endswith(".tar.gz"):
            dest += ".tar.gz"

        pkexec_bin = shutil.which("pkexec")
        tar_bin = shutil.which("tar") or "/bin/tar"
        cmd = ([pkexec_bin, tar_bin] if pkexec_bin else [tar_bin]) + ["-czf", "-", "-C", SYSTEM_CONNECTIONS_DIR, "."]
        try:
            proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False, timeout=30)
            if proc.returncode != 0:
                err = proc.stderr.decode(errors="replace").strip()
                raise RuntimeError(err or "Nie udało się utworzyć kopii.")
            fd = os.open(dest, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
            with os.fdopen(fd, "wb") as f_out:
                f_out.write(proc.stdout)
            self.show_message("Backup gotowy", f"Kopia profili została zapisana:\n{dest}", Gtk.MessageType.INFO)
        except Exception as err:
            self.show_message("Błąd backupu", str(err), Gtk.MessageType.WARNING)

    def action_nm_restore_profiles(self):
        chooser = Gtk.FileChooserDialog(
            title="Wybierz kopię profili",
            parent=self,
            action=Gtk.FileChooserAction.OPEN,
        )
        chooser.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        chooser.add_button("Otwórz", Gtk.ResponseType.OK)
        self._style_system_dialog(chooser)
        resp = chooser.run()
        src = chooser.get_filename() if resp == Gtk.ResponseType.OK else None
        chooser.destroy()
        if not src:
            return

        if not self._confirm_dialog(
            "Potwierdź przywracanie",
            "Załadować profile z wybranej kopii? Profile o tych samych identyfikatorach mogą zostać zaktualizowane.",
        ):
            return

        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        try:
            loaded = 0
            with tarfile.open(src, mode="r:gz") as archive:
                with tempfile.TemporaryDirectory(prefix="nm-profiles-") as temp_dir:
                    for member in archive.getmembers():
                        if member.isdir():
                            continue
                        member_path = pathlib.PurePosixPath(member.name)
                        if (
                            not member.isfile()
                            or member.issym()
                            or member.islnk()
                            or len(member_path.parts) != 1
                            or not member_path.name.endswith(".nmconnection")
                        ):
                            continue
                        src_file = archive.extractfile(member)
                        if src_file is None:
                            continue
                        target = pathlib.Path(temp_dir) / f"profile-{loaded}.nmconnection"
                        with src_file, open(target, "wb") as out_file:
                            out_file.write(src_file.read())
                        os.chmod(target, 0o600)
                        cmd = ([pkexec_bin, nmcli_bin] if pkexec_bin else [nmcli_bin]) + ["connection", "load", str(target)]
                        code, out = self.run_cmd(cmd, timeout=25)
                        if code != 0:
                            raise RuntimeError(out or f"Błąd ładowania {target.name}")
                        loaded += 1

            if loaded == 0:
                self.show_message("Brak profili", "W wybranej kopii nie znaleziono plików .nmconnection.", Gtk.MessageType.INFO)
            else:
                self.last_vpn_refresh = 0.0
                self.refresh()
                self.show_message("Przywracanie zakończone", f"Załadowano profili: {loaded}", Gtk.MessageType.INFO)
        except Exception as err:
            self.show_message("Błąd przywracania", str(err), Gtk.MessageType.WARNING)

    def _log_vpn_wizard_step(self, step_msg):
        ts = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        line = f"[{ts}] {step_msg}"
        try:
            APP_CONFIG_DIR.mkdir(parents=True, exist_ok=True)
            with VPN_WIZARD_LOG_FILE.open("a", encoding="utf-8") as lf:
                lf.write(line + "\n")
        except OSError:
            pass
        return line

    def _wizard_step_1_cleanup(self, nmcli_bin, priv, ufw_bin):
        lines = []
        active_vpns = self.get_active_vpn_profiles()
        if active_vpns:
            for old_vpn in active_vpns:
                c_ac, out_ac = self.run_cmd(
                    priv + [nmcli_bin, "connection", "modify", "id", old_vpn, "connection.autoconnect", "no"],
                    timeout=15,
                )
                if c_ac == 0:
                    lines.append(self._log_vpn_wizard_step(f"Krok 1: Ustawiono autoconnect=no dla wyłączanego VPN: {old_vpn}"))
                else:
                    lines.append(self._log_vpn_wizard_step(f"Krok 1: Ostrzeżenie przy autoconnect=no dla {old_vpn}: {out_ac or 'błąd'}"))

                c_down, out_down = self.run_cmd(
                    priv + [nmcli_bin, "connection", "down", "id", old_vpn],
                    timeout=20,
                )
                if c_down == 0:
                    lines.append(self._log_vpn_wizard_step(f"Krok 1: Rozłączono aktywny VPN: {old_vpn}"))
                else:
                    lines.append(self._log_vpn_wizard_step(f"Krok 1: Ostrzeżenie przy rozłączaniu VPN {old_vpn}: {out_down or 'błąd'}"))
        else:
            lines.append(self._log_vpn_wizard_step("Krok 1: Brak innych aktywnych połączeń VPN."))

        if self._is_killswitch_enabled():
            if ufw_bin:
                app_cfg = read_json(CONFIG_FILE)
                saved_ifaces = app_cfg.get("vpn_killswitch_ifaces") or self._detect_active_vpn_ifaces()
                cmds = [
                    f"{ufw_bin} default allow outgoing",
                    f"{ufw_bin} default deny incoming",
                ]
                for iface in saved_ifaces:
                    cmds.append(f"{ufw_bin} delete allow out on {iface} || true")
                cmds.append(f"{ufw_bin} reload")
                c_ks, out_ks = self.run_cmd(priv + ["sh", "-c", " && ".join(cmds)], timeout=25)
                if c_ks == 0:
                    app_cfg["vpn_killswitch_enabled"] = False
                    save_json(CONFIG_FILE, app_cfg)
                    self.net_cache["vpn_killswitch_enabled"] = False
                    save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
                    lines.append(self._log_vpn_wizard_step("Krok 1: Wyłączono kill switch (UFW) i przywrócono ruch."))
                else:
                    lines.append(self._log_vpn_wizard_step(f"Krok 1: Błąd wyłączania kill switcha: {out_ks or 'błąd'}"))
            else:
                lines.append(self._log_vpn_wizard_step("Krok 1: Brak narzędzia ufw — pominięto wyłączanie kill switcha."))
        else:
            lines.append(self._log_vpn_wizard_step("Krok 1: Kill switch (UFW) nie był aktywny."))
        return lines

    def _wizard_step_2_restart_nm_wait_dhcp_dns(self, nmcli_bin, priv, systemctl_bin):
        lines = []
        if systemctl_bin:
            c_rst, out_rst = self.run_cmd(priv + [systemctl_bin, "restart", "NetworkManager"], timeout=30)
            if c_rst == 0:
                lines.append(self._log_vpn_wizard_step("Krok 2: Zrestartowano usługę NetworkManager."))
            else:
                lines.append(self._log_vpn_wizard_step(f"Krok 2: Ostrzeżenie przy restarcie NetworkManager: {out_rst or 'błąd'}"))
        else:
            lines.append(self._log_vpn_wizard_step("Krok 2: Brak systemctl — pominięto restart NetworkManager."))

        net_ready = False
        dns_ready = False
        for _ in range(15):
            c_st, out_st = self.run_cmd([nmcli_bin, "-t", "-f", "STATE", "general"], timeout=4)
            state_txt = (out_st or "").strip().lower()
            if c_st == 0 and "connected" in state_txt and "disconnect" not in state_txt:
                net_ready = True
            try:
                socket.getaddrinfo("example.com", 443, type=socket.SOCK_STREAM)
                dns_ready = True
            except OSError:
                dns_ready = False
            if net_ready and dns_ready:
                break
            time.sleep(1.0)

        lines.append(
            self._log_vpn_wizard_step(
                f"Krok 2: Stan po restarcie — DHCP/sieć: {'OK' if net_ready else 'brak'}, "
                f"DNS: {'OK' if dns_ready else 'brak'}."
            )
        )
        return lines

    def _wizard_step_3_connect_vpn_autoconnect(self, nmcli_bin, priv, target_profile):
        lines = []
        ok = False
        c_ac, out_ac = self.run_cmd(
            priv + [nmcli_bin, "connection", "modify", "id", target_profile, "connection.autoconnect", "yes"],
            timeout=15,
        )
        if c_ac == 0:
            lines.append(self._log_vpn_wizard_step(f"Krok 3: Ustawiono autoconnect=yes dla profilu: {target_profile}"))
        else:
            lines.append(self._log_vpn_wizard_step(f"Krok 3: Ostrzeżenie przy ustawianiu autoconnect: {out_ac or 'błąd'}"))

        c_up, out_up = self.run_cmd(
            priv + [nmcli_bin, "connection", "up", "id", target_profile],
            timeout=30,
        )
        if c_up == 0:
            lines.append(self._log_vpn_wizard_step(f"Krok 3: Połączono pomyślnie z profilem VPN: {target_profile}"))
            ok = True
        else:
            lines.append(self._log_vpn_wizard_step(f"Krok 3: Nie udało się połączyć z VPN {target_profile}: {out_up or 'błąd'}"))
        return lines, ok

    def _wizard_step_4_log_and_report(self, target_profile, report_lines, msg_kind=Gtk.MessageType.INFO):
        report_lines.append(
            self._log_vpn_wizard_step(f"Krok 4: Zalogowano przebieg dla [{target_profile}] -> {VPN_WIZARD_LOG_FILE}")
        )
        self.last_vpn_refresh = 0.0
        self.update_security_block(force=True)
        self.refresh()
        self.fit_size_to_content(force=True)
        self.show_message(
            self.tr("act_vpn_wizard"),
            "\n".join(report_lines),
            msg_kind,
        )

    def _is_vpn_autorestart_enabled(self):
        app_cfg = read_json(CONFIG_FILE)
        return bool(app_cfg.get("vpn_autorestart_nm") or self.net_cache.get("vpn_autorestart_nm"))

    def _get_vpn_autorestart_msg(self):
        app_cfg = read_json(CONFIG_FILE)
        msg = str(
            app_cfg.get("vpn_autorestart_msg")
            or self.net_cache.get("vpn_autorestart_msg")
            or "Tunel został zamknięty, będzie restart połączenia internetowego, proszę czekać..."
        ).strip()
        return msg

    def _is_vpn_tunnel_up(self):
        if self._detect_active_vpn_ifaces():
            return True
        if self.get_active_vpn_profiles():
            return True
        return False

    def action_vpn_properties(self):
        app_cfg = read_json(CONFIG_FILE)
        cur_enabled = self._is_vpn_autorestart_enabled()
        cur_msg = self._get_vpn_autorestart_msg()

        dialog = Gtk.Dialog(
            title=self.tr("act_vpn_properties"),
            transient_for=self,
            modal=True,
        )
        dialog.add_button("Anuluj", Gtk.ResponseType.CANCEL)
        dialog.add_button("Zapisz", Gtk.ResponseType.OK)
        dialog.set_default_size(470, 190)

        box = dialog.get_content_area()
        box.set_spacing(10)
        box.set_border_width(12)

        chk = Gtk.CheckButton(
            label="Autorestart NetworkManager, gdy zniknie / zawiesi się tunel VPN"
        )
        chk.set_active(cur_enabled)
        box.pack_start(chk, False, False, 0)

        lbl_msg = Gtk.Label(label="Wiadomość przy zamknięciu tunelu:")
        lbl_msg.set_xalign(0)
        box.pack_start(lbl_msg, False, False, 0)

        ent_msg = Gtk.Entry()
        ent_msg.set_text(cur_msg)
        box.pack_start(ent_msg, False, False, 0)

        self._style_system_dialog(dialog)
        dialog.show_all()
        resp = dialog.run()
        if resp == Gtk.ResponseType.OK:
            enabled_val = bool(chk.get_active())
            msg_val = ent_msg.get_text().strip() or "Tunel został zamknięty, będzie restart połączenia internetowego, proszę czekać..."
            self.net_cache["vpn_autorestart_nm"] = enabled_val
            self.net_cache["vpn_autorestart_msg"] = msg_val
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

            app_cfg["vpn_autorestart_nm"] = enabled_val
            app_cfg["vpn_autorestart_msg"] = msg_val
            save_json(CONFIG_FILE, app_cfg)
        dialog.destroy()

    def _set_vpn_inline_status(self, msg, ttl=8.0):
        self.vpn_status_banner_msg = str(msg or "")
        self.vpn_status_banner_until = (time.monotonic() + ttl) if msg else 0.0

    def _find_target_vpn_profile_for_reconnect(self):
        if getattr(self, "last_known_vpn_profile", ""):
            return self.last_known_vpn_profile
        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        all_vpns = self.get_all_vpn_profiles()
        for prof in all_vpns:
            try:
                res = subprocess.run(
                    [nmcli_bin, "-g", "connection.autoconnect", "connection", "show", "id", prof],
                    capture_output=True,
                    text=True,
                    timeout=3.0,
                )
                if res.returncode == 0 and res.stdout.strip().lower() in ("yes", "true", "1"):
                    return prof
            except (OSError, subprocess.SubprocessError):
                continue
        return all_vpns[0] if all_vpns else ""

    def _trigger_vpn_tunnel_lost_autorestart(self):
        if self.vpn_autorestart_in_progress:
            return
        now_m = time.monotonic()
        if now_m - self.last_vpn_autorestart_ts < 15.0:
            return

        self.vpn_autorestart_in_progress = True
        self.last_vpn_autorestart_ts = now_m
        target_vpn = self._find_target_vpn_profile_for_reconnect()
        self._log_vpn_wizard_step(f"AUTO-RESTART NM: wykryto zamknięcie tunelu (cel VPN: {target_vpn or 'auto'})")

        import threading

        def worker():
            try:
                # 1. Odliczanie 5 sekund z informacją w linii VPN:
                for sec_left in range(5, 0, -1):
                    # Jeśli w międzyczasie tunel sam wrócił, przerwij restart
                    if self._is_vpn_tunnel_up():
                        def cancel_ui():
                            self.vpn_autorestart_in_progress = False
                            self._set_vpn_inline_status("", 0.0)
                            self.update_network_combined(time.monotonic())
                            return False
                        GLib.idle_add(cancel_ui)
                        return
                    GLib.idle_add(
                        lambda s=sec_left: (
                            self._set_vpn_inline_status(f"brak — restart za {s} sek.", 2.5),
                            self.update_network_combined(time.monotonic()),
                        ) and False
                    )
                    time.sleep(1.0)

                # 2. Restart NetworkManager
                GLib.idle_add(
                    lambda: (
                        self._set_vpn_inline_status("restart NetworkManager...", 20.0),
                        self.update_network_combined(time.monotonic()),
                    ) and False
                )

                systemctl_bin = shutil.which("systemctl") or "/usr/bin/systemctl"
                pkexec_bin = shutil.which("pkexec")
                sudo_bin = shutil.which("sudo")
                nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"

                cmds = [[systemctl_bin, "restart", "NetworkManager"]]
                if sudo_bin:
                    cmds.append([sudo_bin, "-n", systemctl_bin, "restart", "NetworkManager"])
                if pkexec_bin:
                    cmds.append([pkexec_bin, systemctl_bin, "restart", "NetworkManager"])

                nm_ok = False
                for cmd in cmds:
                    try:
                        res = subprocess.run(cmd, capture_output=True, text=True, timeout=25)
                        if res.returncode == 0:
                            nm_ok = True
                            break
                    except (OSError, subprocess.SubprocessError):
                        continue

                if not nm_ok:
                    def fail_nm_ui():
                        self.vpn_autorestart_in_progress = False
                        self._set_vpn_inline_status("błąd restartu NetworkManager", 8.0)
                        self.update_network_combined(time.monotonic())
                        return False
                    GLib.idle_add(fail_nm_ui)
                    return

                # 3. Oczekiwanie na gotowość sieci bazowej po restarcie NM
                for _ in range(12):
                    try:
                        st = subprocess.run(
                            [nmcli_bin, "-t", "-f", "STATE", "general"],
                            capture_output=True,
                            text=True,
                            timeout=3.0,
                        )
                        if st.returncode == 0 and "connected" in (st.stdout or "").lower() and "disconnect" not in (st.stdout or "").lower():
                            break
                    except (OSError, subprocess.SubprocessError):
                        pass
                    time.sleep(0.8)

                # 4. Próba połączenia z VPN i weryfikacja tunelu
                if not self._is_vpn_tunnel_up() and target_vpn:
                    GLib.idle_add(
                        lambda p=target_vpn: (
                            self._set_vpn_inline_status(f"próba łączenia z VPN ({p})...", 20.0),
                            self.update_network_combined(time.monotonic()),
                        ) and False
                    )
                    up_cmds = [[nmcli_bin, "connection", "up", "id", target_vpn]]
                    if sudo_bin:
                        up_cmds.append([sudo_bin, "-n", nmcli_bin, "connection", "up", "id", target_vpn])
                    if pkexec_bin:
                        up_cmds.append([pkexec_bin, nmcli_bin, "connection", "up", "id", target_vpn])
                    for ucmd in up_cmds:
                        try:
                            ures = subprocess.run(ucmd, capture_output=True, text=True, timeout=25)
                            if ures.returncode == 0:
                                break
                        except (OSError, subprocess.SubprocessError):
                            continue

                # Weryfikacja końcowa czy tunel rzeczywiście działa
                tunnel_verified = False
                for _ in range(6):
                    if self._is_vpn_tunnel_up():
                        tunnel_verified = True
                        break
                    time.sleep(0.5)

                def finish_ui():
                    self.vpn_autorestart_in_progress = False
                    self.last_vpn_refresh = 0.0
                    if tunnel_verified:
                        self._set_vpn_inline_status("połączono z VPN ✓", 5.0)
                    else:
                        self._set_vpn_inline_status("nie udało się połączyć z VPN", 8.0)
                    self.update_network_combined(time.monotonic())
                    return False

                GLib.idle_add(finish_ui)
            except Exception:
                GLib.idle_add(lambda: setattr(self, "vpn_autorestart_in_progress", False) or False)

        threading.Thread(target=worker, daemon=True).start()

    def update_top_status_strip(self):
        if not hasattr(self, "top_status_label"):
            return

        # 1. Ikona firewall (🧱) bez napisu UFW: kolorowa gdy ON, szara gdy OFF
        ufw_on = None
        if isinstance(self.security_snapshot, dict) and self.security_snapshot.get("ufw_enabled") is not None:
            ufw_on = bool(self.security_snapshot.get("ufw_enabled"))
        else:
            try:
                with open("/etc/ufw/ufw.conf", encoding="utf-8") as f:
                    for line in f:
                        if line.strip().lower().startswith("enabled="):
                            ufw_on = line.strip().split("=", 1)[1].strip().lower() == "yes"
                            break
            except OSError:
                pass
        ufw_markup = (
            '<span foreground="#51e0ad">🧱</span>'
            if ufw_on
            else '<span foreground="#7a828e">🧱</span>'
        )

        # 2. Flaga kraju / tarcza VPN bez napisu VPN: kolorowa gdy aktywna, szara gdy wyłączona
        vpn_up = self._is_vpn_tunnel_up()
        if vpn_up:
            v_icon = self.current_vpn_flag if self.current_vpn_flag else "🛡️"
            vpn_markup = f'<span foreground="#51e0ad">{html.escape(v_icon)}</span>'
        else:
            vpn_markup = '<span foreground="#7a828e">🛡️</span>'

        # 3. CPU % i RAM % bez zbędnych odstępów
        cpu_pct = self.cpu_history[-1] if self.cpu_history else 0.0
        ram_used, ram_total, _, _ = read_memory()
        ram_pct = (100.0 * ram_used / ram_total) if ram_total else 0.0
        cpu_col = percent_to_tier_color(cpu_pct)
        ram_col = percent_to_tier_color(ram_pct)
        cpu_ram_markup = (
            f'CPU:<span foreground="{cpu_col}">{cpu_pct:.0f}%</span>'
            f'RAM:<span foreground="{ram_col}">{ram_pct:.0f}%</span>'
        )

        # 4. Dyskietka 💾 + zajęcie dysku Root w %
        try:
            du = shutil.disk_usage("/")
            disk_pct = (100.0 * du.used / du.total) if du.total else 0.0
        except OSError:
            disk_pct = 0.0
        disk_col = percent_to_tier_color(disk_pct)
        disk_markup = f'💾<span foreground="{disk_col}">{disk_pct:.0f}%</span>'

        # 5. Dzienne zużycie ze wszystkich sesji (↓ pobrane / ↑ wysłane), odświeżane co >= 10 MiB
        today_key = self.net_cache.get("day_key") or datetime.date.today().strftime("%Y-%m-%d")
        day_rx = int(self.net_cache.get("day_rx", 0) or 0)
        day_tx = int(self.net_cache.get("day_tx", 0) or 0)
        step_bytes = 10 * 1024 * 1024  # 10 MiB
        last_disp = getattr(self, "_top_strip_net_disp", None)
        if (
            last_disp is None
            or last_disp[0] != today_key
            or abs(day_rx - last_disp[1]) >= step_bytes
            or abs(day_tx - last_disp[2]) >= step_bytes
        ):
            self._top_strip_net_disp = (today_key, day_rx, day_tx)
        disp_rx = self._top_strip_net_disp[1]
        disp_tx = self._top_strip_net_disp[2]
        net_day_markup = f'↓{html.escape(format_bytes(disp_rx))}↑{html.escape(format_bytes(disp_tx))}'

        # Atomowe tokeny (nigdy nie dzielone w środku wartości/jednostki przy zawijaniu wierszy)
        rx_tok_plain = f"↓{format_bytes(disp_rx)}"
        tx_tok_plain = f"↑{format_bytes(disp_tx)}"
        rx_tok_markup = html.escape(rx_tok_plain)
        tx_tok_markup = html.escape(tx_tok_plain)

        tokens = [
            (f"🧱🛡️CPU:{cpu_pct:.0f}%", f"{ufw_markup}{vpn_markup}CPU:<span foreground=\"{cpu_col}\">{cpu_pct:.0f}%</span>"),
            (f"RAM:{ram_pct:.0f}%", f"RAM:<span foreground=\"{ram_col}\">{ram_pct:.0f}%</span>"),
            (f"💾{disk_pct:.0f}%", disk_markup),
            (rx_tok_plain, rx_tok_markup),
            (tx_tok_plain, tx_tok_markup),
        ]

        all_collapsed = all(bid in self.collapsed_blocks for bid in getattr(self, "block_order", DEFAULT_BLOCK_ORDER))
        if all_collapsed:
            single_line_markup = " ".join(t_markup for _, t_markup in tokens)
            self.top_status_label.set_markup(single_line_markup)
            return

        avail_px = max(140, int(getattr(self, "window_width", 260)) - 34)
        lines_out = []
        cur_plain = ""
        cur_markup = ""
        for t_plain, t_markup in tokens:
            sep = " " if cur_plain else ""
            cand_plain = f"{cur_plain}{sep}{t_plain}"
            cand_w, _ = self.measure_text_px(cand_plain)
            if cur_plain and cand_w > avail_px:
                lines_out.append(cur_markup)
                cur_plain = t_plain
                cur_markup = t_markup
            else:
                cur_plain = cand_plain
                cur_markup = f"{cur_markup}{sep}{t_markup}"
        if cur_markup:
            lines_out.append(cur_markup)

        self.top_status_label.set_markup("\n".join(lines_out))

    def refresh_fast_net(self):
        if self.reads_paused:
            return True
        now = time.monotonic()
        self.update_network_combined(now)
        self.update_top_status_strip()
        return True

    def action_vpn_wizard(self):
        all_vpns = self.get_all_vpn_profiles()
        if not all_vpns:
            self.show_message(
                self.tr("act_vpn_wizard"),
                "Brak zapisanych profili VPN / WireGuard w NetworkManager.",
                Gtk.MessageType.INFO,
            )
            return

        dialog = Gtk.Dialog(
            title=self.tr("act_vpn_wizard"),
            transient_for=self,
            modal=True,
        )
        dialog.add_button("Zamknij", Gtk.ResponseType.CLOSE)
        dialog.set_default_size(480, 210)

        box = dialog.get_content_area()
        box.set_spacing(8)
        box.set_border_width(12)

        lbl = Gtk.Label(label="Wybierz profil VPN oraz uruchom cały kreator lub powtórz wybrany krok:")
        lbl.set_xalign(0)
        box.pack_start(lbl, False, False, 0)

        combo = Gtk.ComboBoxText()
        for vpn_name in all_vpns:
            combo.append(vpn_name, vpn_name)
        combo.set_active(0)
        box.pack_start(combo, False, False, 0)

        btn_all = Gtk.Button(label="Uruchom po kolei (1 → 2 → 3 → 4)")
        box.pack_start(btn_all, False, False, 2)

        steps_row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=6)
        btn_s1 = Gtk.Button(label="Krok 1: Rozłącz VPN/KS")
        btn_s2 = Gtk.Button(label="Krok 2: Restart NM + DHCP/DNS")
        btn_s3 = Gtk.Button(label="Krok 3: Autoconnect + VPN")
        btn_s4 = Gtk.Button(label="Krok 4: Log i raport")
        for b_step in (btn_s1, btn_s2, btn_s3, btn_s4):
            steps_row.pack_start(b_step, True, True, 0)
        box.pack_start(steps_row, False, False, 2)

        chosen_action = {"mode": None, "profile": None}

        def trigger_mode(mode_name):
            chosen_action["mode"] = mode_name
            chosen_action["profile"] = combo.get_active_id()
            dialog.response(Gtk.ResponseType.APPLY)

        btn_all.connect("clicked", lambda _b: trigger_mode("all"))
        btn_s1.connect("clicked", lambda _b: trigger_mode("step1"))
        btn_s2.connect("clicked", lambda _b: trigger_mode("step2"))
        btn_s3.connect("clicked", lambda _b: trigger_mode("step3"))
        btn_s4.connect("clicked", lambda _b: trigger_mode("step4"))

        self._style_system_dialog(dialog)
        dialog.show_all()
        dialog.run()
        dialog.destroy()

        mode = chosen_action["mode"]
        target_profile = chosen_action["profile"]
        if not mode or not target_profile:
            return

        nmcli_bin = shutil.which("nmcli") or "/usr/bin/nmcli"
        pkexec_bin = shutil.which("pkexec")
        systemctl_bin = shutil.which("systemctl")
        ufw_bin = shutil.which("ufw")
        priv = [pkexec_bin] if pkexec_bin else []

        report_lines = [self._log_vpn_wizard_step(f"START Kreator VPN ({mode}) dla profilu: {target_profile}")]
        msg_kind = Gtk.MessageType.INFO

        if mode == "all":
            report_lines.extend(self._wizard_step_1_cleanup(nmcli_bin, priv, ufw_bin))
            report_lines.extend(self._wizard_step_2_restart_nm_wait_dhcp_dns(nmcli_bin, priv, systemctl_bin))
            s3_lines, ok3 = self._wizard_step_3_connect_vpn_autoconnect(nmcli_bin, priv, target_profile)
            report_lines.extend(s3_lines)
            if not ok3:
                msg_kind = Gtk.MessageType.WARNING
            self._wizard_step_4_log_and_report(target_profile, report_lines, msg_kind)
        elif mode == "step1":
            report_lines.extend(self._wizard_step_1_cleanup(nmcli_bin, priv, ufw_bin))
            self._wizard_step_4_log_and_report(target_profile, report_lines, msg_kind)
        elif mode == "step2":
            report_lines.extend(self._wizard_step_2_restart_nm_wait_dhcp_dns(nmcli_bin, priv, systemctl_bin))
            self._wizard_step_4_log_and_report(target_profile, report_lines, msg_kind)
        elif mode == "step3":
            s3_lines, ok3 = self._wizard_step_3_connect_vpn_autoconnect(nmcli_bin, priv, target_profile)
            report_lines.extend(s3_lines)
            if not ok3:
                msg_kind = Gtk.MessageType.WARNING
            self._wizard_step_4_log_and_report(target_profile, report_lines, msg_kind)
        elif mode == "step4":
            self._wizard_step_4_log_and_report(target_profile, report_lines, msg_kind)

    def action_reconnect_wifi(self):
        _, devices = self.run_cmd(["nmcli", "-t", "-f", "DEVICE,TYPE", "device", "status"], timeout=6)
        wifi_dev = None
        for line in devices.splitlines():
            parts = line.split(":")
            if len(parts) >= 2 and parts[1].strip() == "wifi":
                wifi_dev = parts[0].strip()
                break

        if not wifi_dev:
            self.show_message("Wi-Fi", "Nie wykryto karty Wi-Fi w NetworkManager.", Gtk.MessageType.INFO)
            return

        self.run_cmd(["nmcli", "radio", "wifi", "on"], timeout=6)
        self.run_cmd(["nmcli", "device", "disconnect", wifi_dev], timeout=8)
        code, out = self.run_cmd(["nmcli", "device", "connect", wifi_dev], timeout=20)
        self.last_vpn_refresh = 0.0
        self.refresh()
        if code == 0:
            self.show_message("Wi-Fi", f"Połączono ponownie przez {wifi_dev}.")
        else:
            self.show_message("Wi-Fi", out or f"Nie udało się połączyć przez {wifi_dev}.", Gtk.MessageType.WARNING)

    def action_flush_swap(self):
        _, swap_used, _, _ = read_memory()
        if swap_used <= 0:
            self.show_message("SWAP", "SWAP jest już pusty (0 B).", Gtk.MessageType.INFO)
            return

        pkexec = shutil.which("pkexec")
        swapoff = shutil.which("swapoff")
        swapon = shutil.which("swapon")
        if not pkexec or not swapoff or not swapon:
            self.show_message("SWAP", "Nie znaleziono pkexec, swapoff lub swapon.", Gtk.MessageType.WARNING)
            return

        code, out = self.run_cmd([pkexec, "sh", "-c", f"{swapoff} -a && {swapon} -a"], timeout=60)
        self.update_memory()
        self.fit_size_to_content(force=True)
        if code == 0:
            self.show_message("SWAP", "Zwolniono pamięć SWAP i ponownie ją aktywowano.")
        else:
            self.show_message("SWAP", out or "Nie udało się zwolnić SWAP.", Gtk.MessageType.WARNING)

    def action_scan_cleanup(self):
        self.show_message(self.tr("act_scan_cleanup"), scan_cleanup_preview(self.tr), Gtk.MessageType.INFO)

    def _populate_block_actions(self, target_menu, block_id):
        if block_id == "banner_block":
            item_ref = Gtk.MenuItem(label=self.tr("act_refresh_sys"))
            item_ref.connect("activate", lambda _w: (self.update_hw_user_bar(), self.refresh()))
            target_menu.append(item_ref)

        elif block_id == "cpu_block":
            item_ref = Gtk.MenuItem(label=self.tr("act_refresh_cpu"))
            item_ref.connect("activate", lambda _w: (self.update_cpu(), self.fit_size_to_content(force=True)))
            target_menu.append(item_ref)

        elif block_id == "ram_block":
            item_swap = Gtk.MenuItem(label=self.tr("act_flush_swap"))
            item_swap.connect("activate", lambda _w: self.action_flush_swap())
            target_menu.append(item_swap)

            item_ref = Gtk.MenuItem(label=self.tr("act_refresh_ram"))
            item_ref.connect("activate", lambda _w: (self.update_memory(), self.fit_size_to_content(force=True)))
            target_menu.append(item_ref)

        elif block_id in ("top_cpu_block", "top_ram_block"):
            item_ref = Gtk.MenuItem(label=self.tr("act_refresh_procs"))
            item_ref.connect(
                "activate",
                lambda _w: (self.update_processes(read_cpu_stats()), self.fit_size_to_content(force=True)),
            )
            target_menu.append(item_ref)

        elif block_id == "disk_block":
            item_scan = Gtk.MenuItem(label=self.tr("act_scan_cleanup"))
            item_scan.connect("activate", lambda _w: self.action_scan_cleanup())
            target_menu.append(item_scan)

            item_ref = Gtk.MenuItem(label=self.tr("act_refresh_disks"))
            item_ref.connect("activate", lambda _w: (self.update_disks(), self.fit_size_to_content(force=True)))
            target_menu.append(item_ref)

        elif block_id == "net_block":
            m_hot = Gtk.MenuItem(label=self.tr("act_mark_hotspot"))
            m_hot.connect("activate", lambda _w: self.action_mark_current_wifi_hotspot())
            target_menu.append(m_hot)

            m_qr = Gtk.MenuItem(label=self.tr("act_set_quota_rate"))
            m_qr.connect("activate", lambda _w: self.action_set_quota_and_rate())
            target_menu.append(m_qr)

            m_rep_m = Gtk.MenuItem(label=self.tr("act_report_months"))
            m_rep_m.connect("activate", lambda _w: self.action_show_months_report())
            target_menu.append(m_rep_m)

            m_rep_y = Gtk.MenuItem(label=self.tr("act_report_year"))
            m_rep_y.connect("activate", lambda _w: self.action_show_yearly_scale_report())
            target_menu.append(m_rep_y)

            target_menu.append(Gtk.SeparatorMenuItem())

            for pname in ("Dom", "Biuro", "Publiczny"):
                p_item = Gtk.MenuItem(label=self.tr("act_ufw_profile").format(profile=pname))
                p_item.connect("activate", lambda _w, p=pname: self.action_set_ufw_profile(p))
                target_menu.append(p_item)

            ufw_reload = Gtk.MenuItem(label=self.tr("act_ufw_reload"))
            ufw_reload.connect("activate", lambda _w: self.action_restart_ufw())
            target_menu.append(ufw_reload)

            target_menu.append(Gtk.SeparatorMenuItem())

            for dname, srvs, is_rev in (
                ("Quad9", ["9.9.9.9", "149.112.112.112"], False),
                ("Cloudflare", ["1.1.1.1", "1.0.0.1"], False),
                (None, [], True),
            ):
                label_txt = self.tr("act_dns_vpn_auto") if is_rev else self.tr("act_dns_profile").format(profile=dname)
                d_item = Gtk.MenuItem(label=label_txt)
                d_item.connect(
                    "activate",
                    lambda _w, n=(dname or "VPN"), s=srvs, r=is_rev: self.action_set_dns_profile(n, s, r),
                )
                target_menu.append(d_item)

            target_menu.append(Gtk.SeparatorMenuItem())

            item_rst_dns = Gtk.MenuItem(label=self.tr("act_restart_dns"))
            item_rst_dns.connect("activate", lambda _w: self.action_restart_service("systemd-resolved"))
            target_menu.append(item_rst_dns)

            item_rst_nm = Gtk.MenuItem(label=self.tr("act_restart_nm"))
            item_rst_nm.connect("activate", lambda _w: self.action_restart_service("NetworkManager"))
            target_menu.append(item_rst_nm)

            item_wifi = Gtk.MenuItem(label=self.tr("act_reconnect_wifi"))
            item_wifi.connect("activate", lambda _w: self.action_reconnect_wifi())
            target_menu.append(item_wifi)

            target_menu.append(Gtk.SeparatorMenuItem())

            active_vpns = self.get_active_vpn_profiles()
            for vpn_name in active_vpns:
                v_down = Gtk.MenuItem(label=self.tr("act_vpn_down").format(profile=vpn_name))
                v_down.connect(
                    "activate",
                    lambda _w, n=vpn_name: self.action_toggle_vpn_profile(n, False),
                )
                target_menu.append(v_down)

            all_vpns = self.get_all_vpn_profiles()
            if all_vpns:
                for vpn_name in all_vpns:
                    v_up = Gtk.MenuItem(label=self.tr("act_vpn_up").format(profile=vpn_name))
                    v_up.connect(
                        "activate",
                        lambda _w, n=vpn_name: self.action_toggle_vpn_profile(n, True),
                    )
                    target_menu.append(v_up)
            else:
                v_empty = Gtk.MenuItem(label=self.tr("act_vpn_none_saved"))
                v_empty.set_sensitive(False)
                target_menu.append(v_empty)

            target_menu.append(Gtk.SeparatorMenuItem())

            ks_on = Gtk.MenuItem(label=self.tr("act_killswitch_on"))
            ks_on.connect("activate", lambda _w: self.action_set_vpn_killswitch(True))
            target_menu.append(ks_on)

            ks_off = Gtk.MenuItem(label=self.tr("act_killswitch_off"))
            ks_off.connect("activate", lambda _w: self.action_set_vpn_killswitch(False))
            target_menu.append(ks_off)

            target_menu.append(Gtk.SeparatorMenuItem())

            vpn_props = Gtk.MenuItem(label=self.tr("act_vpn_properties"))
            vpn_props.connect("activate", lambda _w: self.action_vpn_properties())
            target_menu.append(vpn_props)

            vpn_wiz = Gtk.MenuItem(label=self.tr("act_vpn_wizard"))
            vpn_wiz.connect("activate", lambda _w: self.action_vpn_wizard())
            target_menu.append(vpn_wiz)

            target_menu.append(Gtk.SeparatorMenuItem())

            nm_add_w = Gtk.MenuItem(label=self.tr("act_nm_add_wifi"))
            nm_add_w.connect("activate", lambda _w: self.action_nm_add_wifi())
            target_menu.append(nm_add_w)

            nm_edit_p = Gtk.MenuItem(label=self.tr("act_nm_edit_profile"))
            nm_edit_p.connect("activate", lambda _w: self.action_nm_edit_profile())
            target_menu.append(nm_edit_p)

            nm_act_p = Gtk.MenuItem(label=self.tr("act_nm_activate_profile"))
            nm_act_p.connect("activate", lambda _w: self.action_nm_activate_profile())
            target_menu.append(nm_act_p)

            nm_deact_p = Gtk.MenuItem(label=self.tr("act_nm_deactivate_profile"))
            nm_deact_p.connect("activate", lambda _w: self.action_nm_deactivate_profile())
            target_menu.append(nm_deact_p)

            nm_del_p = Gtk.MenuItem(label=self.tr("act_nm_delete_profile"))
            nm_del_p.connect("activate", lambda _w: self.action_nm_delete_profile())
            target_menu.append(nm_del_p)

            nm_bak_p = Gtk.MenuItem(label=self.tr("act_nm_backup_profiles"))
            nm_bak_p.connect("activate", lambda _w: self.action_nm_backup_profiles())
            target_menu.append(nm_bak_p)

            nm_res_p = Gtk.MenuItem(label=self.tr("act_nm_restore_profiles"))
            nm_res_p.connect("activate", lambda _w: self.action_nm_restore_profiles())
            target_menu.append(nm_res_p)

        elif block_id == "security_block":
            m_upd_set = Gtk.MenuItem(label=self.tr("act_open_updates_settings"))
            m_upd_set.connect("activate", lambda _w: self.action_open_updates_settings())
            target_menu.append(m_upd_set)

            m_upd_sw = Gtk.MenuItem(label=self.tr("act_open_updates_software"))
            m_upd_sw.connect("activate", lambda _w: self.action_open_updates_software())
            target_menu.append(m_upd_sw)

            m_lynis = Gtk.MenuItem(label=self.tr("act_run_lynis_html"))
            m_lynis.connect("activate", lambda _w: self.action_run_lynis_html_audit())
            target_menu.append(m_lynis)

            m_det = Gtk.MenuItem(label=self.tr("act_show_sec_details"))
            m_det.connect("activate", lambda _w: self.action_show_security_details())
            target_menu.append(m_det)

            m_ports = Gtk.MenuItem(label=self.tr("act_set_allowed_ports"))
            m_ports.connect("activate", lambda _w: self.action_set_allowed_ports())
            target_menu.append(m_ports)

            m_blk = Gtk.MenuItem(label=self.tr("act_block_unexpected_ports"))
            m_blk.connect("activate", lambda _w: self.action_block_unexpected_ports())
            target_menu.append(m_blk)

            m_clam_upd = Gtk.MenuItem(label=self.tr("act_update_clamav"))
            m_clam_upd.connect("activate", lambda _w: self.action_update_clamav_signatures())
            target_menu.append(m_clam_upd)

            m_clamtk = Gtk.MenuItem(label=self.tr("act_open_clamtk"))
            m_clamtk.connect("activate", lambda _w: self.action_open_clamtk())
            target_menu.append(m_clamtk)

            m_clam_rep = Gtk.MenuItem(label=self.tr("act_show_clamav_report"))
            m_clam_rep.connect("activate", lambda _w: self.action_show_clamav_report())
            target_menu.append(m_clam_rep)

            m_aud = Gtk.MenuItem(label=self.tr("act_repeat_audit"))
            m_aud.connect("activate", lambda _w: self.update_security_block(force=True))
            target_menu.append(m_aud)

    def _build_properties_submenu(self):
        props_sub = Gtk.Menu()

        resize_item = Gtk.CheckMenuItem(label=self.tr("menu_resize"))
        resize_item.set_active(self.global_resize_active)
        resize_item.connect("activate", lambda *_: self.toggle_global_resize_mode())
        props_sub.append(resize_item)

        on_top_item = Gtk.CheckMenuItem(label=self.tr("menu_always_on_top"))
        on_top_item.set_active(self.always_on_top)
        on_top_item.connect("activate", lambda *_: self.toggle_always_on_top())
        props_sub.append(on_top_item)

        color_item = Gtk.MenuItem(label=self.tr("menu_font_color"))
        color_submenu = Gtk.Menu()

        headers_item = Gtk.MenuItem(label=self.tr("menu_headers"))
        headers_sub = Gtk.Menu()
        for label, hex_val in FONT_COLORS.items():
            h_item = Gtk.CheckMenuItem(label=label)
            h_item.set_active(self.header_color == hex_val)
            h_item.connect("activate", lambda _, c=hex_val: self.set_header_color(c))
            headers_sub.append(h_item)
        headers_item.set_submenu(headers_sub)
        color_submenu.append(headers_item)

        body_item = Gtk.MenuItem(label=self.tr("menu_body"))
        body_sub = Gtk.Menu()
        for label, hex_val in FONT_COLORS.items():
            b_item = Gtk.CheckMenuItem(label=label)
            b_item.set_active(self.body_color == hex_val)
            b_item.connect("activate", lambda _, c=hex_val: self.set_body_color(c))
            body_sub.append(b_item)
        body_item.set_submenu(body_sub)
        color_submenu.append(body_item)

        color_item.set_submenu(color_submenu)
        props_sub.append(color_item)

        size_item = Gtk.MenuItem(label=self.tr("menu_font_size"))
        size_submenu = Gtk.Menu()
        for pt in FONT_SIZES:
            s_item = Gtk.CheckMenuItem(label=f"{pt:g} pt")
            s_item.set_active(self.font_size == pt)
            s_item.connect("activate", lambda _, s=pt: self.set_font_size(s))
            size_submenu.append(s_item)
        size_item.set_submenu(size_submenu)
        props_sub.append(size_item)

        family_item = Gtk.MenuItem(label=self.tr("menu_font_family"))
        family_submenu = Gtk.Menu()

        sys_font_item = Gtk.CheckMenuItem(label=self.tr("menu_system_font"))
        sys_font_item.set_active(self.font_family == "")
        sys_font_item.connect("activate", lambda *_: self.set_font_family(""))
        family_submenu.append(sys_font_item)
        family_submenu.append(Gtk.SeparatorMenuItem())

        for fam_name in self.system_fonts:
            f_item = Gtk.CheckMenuItem(label=fam_name)
            f_item.set_active(self.font_family == fam_name)
            f_item.connect("activate", lambda _, fn=fam_name: self.set_font_family(fn))
            family_submenu.append(f_item)

        family_item.set_submenu(family_submenu)
        props_sub.append(family_item)

        lang_item = Gtk.MenuItem(label=self.tr("menu_language"))
        lang_submenu = Gtk.Menu()
        for mode_id, mode_key in (
            ("auto", "menu_lang_auto"),
            ("pl", "menu_lang_pl"),
            ("en", "menu_lang_en"),
        ):
            l_item = Gtk.CheckMenuItem(label=self.tr(mode_key))
            l_item.set_active(self.language_mode == mode_id)
            l_item.connect("activate", lambda _, m=mode_id: self.set_language_mode(m))
            lang_submenu.append(l_item)
        lang_item.set_submenu(lang_submenu)
        props_sub.append(lang_item)

        return props_sub

    def build_context_menu(self, _bar_id):
        menu = Gtk.Menu()

        for block_id in ALL_MENU_BLOCKS:
            title_lbl = self.title_labels_map.get(block_id)
            heading_txt = title_lbl.get_text() if title_lbl and title_lbl.get_text() else self.get_block_title(block_id)

            header_item = Gtk.MenuItem(label=f"▸ {heading_txt}")
            header_item.set_sensitive(False)
            menu.append(header_item)

            self._populate_block_actions(menu, block_id)
            menu.append(Gtk.SeparatorMenuItem())

        props_item = Gtk.MenuItem(label=self.tr("menu_properties"))
        props_item.set_submenu(self._build_properties_submenu())
        menu.append(props_item)

        menu.append(Gtk.SeparatorMenuItem())

        about_item = Gtk.MenuItem(label=self.tr("menu_about"))
        about_item.connect("activate", lambda *_: self.show_about_dialog())
        menu.append(about_item)

        menu.append(Gtk.SeparatorMenuItem())

        end_item = Gtk.MenuItem(label=self.tr("menu_end"))
        end_item.connect("activate", lambda *_: self.on_close())
        menu.append(end_item)

        menu.show_all()
        return menu

    def on_close(self, *_):
        save_json(WIDGET_NET_CACHE_FILE, self.net_cache)
        self.save_layout()
        Gtk.main_quit()

    def update_hw_user_bar(self):
        hostname = read_hostname()
        user = read_logged_user()
        plat = f"{platform.system().lower()} {platform.machine()}"
        distro = read_distribution()
        kernel = platform.release()
        cpu_model_line = read_cpu_model(self.tr("sys_cpu_model"))
        cores = os.cpu_count() or "n/a"
        speed = read_cpu_speed_ghz()

        banner_lbl = self.title_labels_map.get("banner_block")
        if banner_lbl:
            banner_lbl.set_text(self.get_block_title("banner_block", distro))

        self.hw_user_label.set_text(
            f"{self.tr('sys_hostname')}: {hostname}\n"
            f"{self.tr('sys_user')}: {user}\n"
            f"{self.tr('sys_platform')}: {plat}\n"
            f"{self.tr('sys_distro')}: {distro}\n"
            f"{self.tr('sys_kernel')}: {kernel}\n"
            f"{cpu_model_line}\n"
            f"{self.tr('sys_cores')}: {cores}\n"
            f"{self.tr('sys_speed')}: {speed}"
        )

    def update_cpu(self):
        cpu_title_lbl = self.title_labels_map.get("cpu_block")
        if cpu_title_lbl:
            cpu_title_lbl.set_text(self.get_block_title("cpu_block"))

        current = read_cpu_stats()
        line_specs = []

        overall = percent_delta(
            self.cpu_previous.get("cpu"),
            current.get("cpu"),
        )
        self.cpu_history.append(overall)
        max_pts = max(14, min(48, int(round(14 * max(1.0, self.global_scale))))) if self.global_resize_active else 14
        self.cpu_history = self.cpu_history[-max_pts:]

        bar_w = self.compute_bar_width(reserved_chars=15)
        spark_plain, spark_markup = make_sparkline_markup(self.cpu_history)
        if hasattr(self, "cpu_spark_label") and hasattr(self, "cpu_spark_box"):
            if spark_markup:
                target_w = self.get_cpu_graph_target_width()
                if self.global_resize_active:
                    target_w = max(120, int(target_w * self.global_scale))
                self.cpu_spark_box.set_size_request(target_w, -1)
                ani_pt = self.font_size * 2.0
                self.cpu_spark_label.set_markup(
                    f'<span size="{int(ani_pt * 1024)}">{spark_markup}</span>'
                )
                self.cpu_spark_box.set_visible("cpu_block" not in self.collapsed_blocks)
            else:
                self.cpu_spark_label.set_text("")
                self.cpu_spark_box.set_visible(False)

        all_plain, all_markup = self.format_percent_bar_line(
            f"{'ALL':<4} {overall:5.1f}%",
            overall,
            bar_w,
        )
        line_specs.append((all_plain, overall > ALERT_THRESHOLD_PERCENT, False, all_markup))

        core_names = [
            name for name in current
            if name.startswith("cpu") and name != "cpu"
        ]
        core_names.sort(
            key=lambda name: int(name[3:]) if name[3:].isdigit() else 0
        )

        for name in core_names:
            value = percent_delta(
                self.cpu_previous.get(name),
                current.get(name),
            )
            core_plain, core_markup = self.format_percent_bar_line(
                f"{name.upper():<4} {value:5.1f}%",
                value,
                bar_w,
            )
            line_specs.append((
                core_plain,
                value > ALERT_THRESHOLD_PERCENT,
                False,
                core_markup,
            ))

        self.set_colored_lines(self.cpu_label, line_specs)
        self.cpu_previous = current
        return current

    def update_memory(self):
        ram_title_lbl = self.title_labels_map.get("ram_block")
        if ram_title_lbl:
            ram_title_lbl.set_text(self.get_block_title("ram_block"))

        ram_used, ram_total, swap_used, swap_total = read_memory()

        ram_percent = 100.0 * ram_used / ram_total if ram_total else 0.0
        swap_percent = 100.0 * swap_used / swap_total if swap_total else 0.0
        bar_w = self.compute_bar_width(reserved_chars=13)

        ram_alert = ram_percent > ALERT_THRESHOLD_PERCENT
        swap_alert = swap_percent > ALERT_THRESHOLD_PERCENT

        ram_plain, ram_markup = self.format_percent_bar_line(
            f"RAM  {ram_percent:5.1f}%",
            ram_percent,
            bar_w,
        )
        swap_plain, swap_markup = self.format_percent_bar_line(
            f"SWAP {swap_percent:5.1f}%",
            swap_percent,
            bar_w,
        )

        line_specs = [
            (ram_plain, ram_alert, False, ram_markup),
            (f"     {format_bytes(ram_used)}/{format_bytes(ram_total)}", ram_alert, False, None),
            (swap_plain, swap_alert, False, swap_markup),
            (f"     {format_bytes(swap_used)}/{format_bytes(swap_total)}", swap_alert, False, None),
        ]
        self.set_colored_lines(self.ram_label, line_specs)

    def update_disks(self):
        disk_title_lbl = self.title_labels_map.get("disk_block")
        if disk_title_lbl:
            disk_title_lbl.set_text(self.get_block_title("disk_block"))

        entries = storage_entries()
        line_specs = [
            (line_txt, pct > ALERT_THRESHOLD_PERCENT, False, None)
            for line_txt, pct in entries
        ]
        self.set_colored_lines(self.disk_label, line_specs)

    def sync_network_state(self, rx_delta, tx_delta):
        today = datetime.date.today().strftime("%Y-%m-%d")
        month = datetime.date.today().strftime("%Y-%m")

        months_hist = self.net_cache.get("months_history")
        if not isinstance(months_hist, dict):
            months_hist = {}

        prev_month = self.net_cache.get("month_key")
        if prev_month and prev_month != month:
            prev_m_rx = int(self.net_cache.get("month_rx", 0) or 0)
            prev_m_tx = int(self.net_cache.get("month_tx", 0) or 0)
            if prev_m_rx > 0 or prev_m_tx > 0:
                months_hist[prev_month] = {"rx": prev_m_rx, "tx": prev_m_tx}
            self.net_cache["month_key"] = month
            self.net_cache["month_rx"] = 0
            self.net_cache["month_tx"] = 0

        if self.net_cache.get("day_key") != today:
            self.net_cache["day_key"] = today
            self.net_cache["day_rx"] = 0
            self.net_cache["day_tx"] = 0
            self.widget_session_rx = 0
            self.widget_session_tx = 0
            self.widget_session_start = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")

        self.widget_session_rx += rx_delta
        self.widget_session_tx += tx_delta

        cur_day_rx = int(self.net_cache.get("day_rx", 0) or 0) + rx_delta
        cur_day_tx = int(self.net_cache.get("day_tx", 0) or 0) + tx_delta
        cur_month_rx = int(self.net_cache.get("month_rx", 0) or 0) + rx_delta
        cur_month_tx = int(self.net_cache.get("month_tx", 0) or 0) + tx_delta

        usage = read_json(NET_STATE_FILE)
        app_cfg = read_json(CONFIG_FILE)

        quota_bytes = extract_quota_bytes(usage, app_cfg, self.net_cache)
        if quota_bytes > 0:
            self.net_cache["quota_bytes"] = quota_bytes
            self.net_cache["quota_gb"] = round(quota_bytes / (1000 ** 3), 4)

        # Synchronizuj z net_usage.json tylko jeśli zewnętrzny skrypt ma świeższe/wyższe liczniki z DZISIAJ / BIEŻĄCEGO MIESIĄCA
        if usage.get("day_key") == today:
            u_drx = int(usage.get("day_rx", 0) or 0)
            u_dtx = int(usage.get("day_tx", 0) or 0)
            if u_drx > cur_day_rx:
                cur_day_rx = u_drx
            if u_dtx > cur_day_tx:
                cur_day_tx = u_dtx

        if usage.get("month_key") == month:
            u_mrx = int(usage.get("month_rx", 0) or 0)
            u_mtx = int(usage.get("month_tx", 0) or 0)
            if u_mrx > cur_month_rx:
                cur_month_rx = u_mrx
            if u_mtx > cur_month_tx:
                cur_month_tx = u_mtx

        # Dzień nie może być większy niż miesiąc
        if cur_month_rx < cur_day_rx:
            cur_month_rx = cur_day_rx
        if cur_month_tx < cur_day_tx:
            cur_month_tx = cur_day_tx

        self.net_cache["day_rx"] = cur_day_rx
        self.net_cache["day_tx"] = cur_day_tx
        self.net_cache["month_rx"] = cur_month_rx
        self.net_cache["month_tx"] = cur_month_tx

        months_hist[month] = {
            "rx": cur_month_rx,
            "tx": cur_month_tx,
        }
        self.net_cache["months_history"] = months_hist

        if app_cfg.get("dns_profile"):
            self.net_cache["dns_profile"] = app_cfg.get("dns_profile")
        if app_cfg.get("ufw_profile"):
            self.net_cache["ufw_profile"] = app_cfg.get("ufw_profile")
        if app_cfg.get("custom_dns_profiles"):
            self.net_cache["custom_dns_profiles"] = app_cfg.get("custom_dns_profiles")
        if usage.get("country_code") or app_cfg.get("country_code"):
            self.net_cache["country_code"] = usage.get("country_code") or app_cfg.get("country_code")

        save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

        # Zapisz także do net_usage.json, aby po restarcie/wyłączeniu komputera stan dnia i miesiąca był zawsze aktualny
        updated_usage = dict(usage) if isinstance(usage, dict) else {}
        updated_usage["day_key"] = today
        updated_usage["month_key"] = month
        updated_usage["day_rx"] = cur_day_rx
        updated_usage["day_tx"] = cur_day_tx
        updated_usage["month_rx"] = cur_month_rx
        updated_usage["month_tx"] = cur_month_tx
        updated_usage["session_rx"] = self.widget_session_rx
        updated_usage["session_tx"] = self.widget_session_tx
        updated_usage["session_start"] = self.widget_session_start
        updated_usage["updated_at"] = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        save_json(NET_STATE_FILE, updated_usage)

        return updated_usage, app_cfg

    def update_network_combined(self, now):
        counters = read_network_counters()
        elapsed = max(0.1, now - self.network_time_previous)

        rx_delta = max(0, counters[0] - self.network_previous[0])
        tx_delta = max(0, counters[1] - self.network_previous[1])
        received_rate = rx_delta / elapsed
        sent_rate = tx_delta / elapsed

        self.network_previous = counters
        self.network_time_previous = now

        usage, app_cfg = self.sync_network_state(rx_delta, tx_delta)

        day_rx = int(self.net_cache.get("day_rx", 0) or 0)
        day_tx = int(self.net_cache.get("day_tx", 0) or 0)
        month_rx = int(self.net_cache.get("month_rx", 0) or 0)
        month_tx = int(self.net_cache.get("month_tx", 0) or 0)
        month_total = month_rx + month_tx
        quota_bytes = extract_quota_bytes(usage, app_cfg, self.net_cache)

        now_str = datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        time_part = f"{self.tr('net_time')}: {now_str}"

        day_part = (
            f"{self.tr('net_day')}: {format_bytes(day_rx + day_tx)} "
            f"(↓{format_bytes(day_rx)} ↑{format_bytes(day_tx)})"
        )
        month_part = (
            f"{self.tr('net_month')}: {format_bytes(month_total)} "
            f"(↓{format_bytes(month_rx)} ↑{format_bytes(month_tx)})"
        )

        if quota_bytes > 0:
            q_pct = 100.0 * month_total / quota_bytes
            quota_part = f"{self.tr('net_quota')}: {format_bytes(month_total)}/{format_bytes(quota_bytes)} ({q_pct:.0f}%)"
            quota_alert = q_pct > ALERT_THRESHOLD_PERCENT
        else:
            quota_part = f"{self.tr('net_quota')}: {self.tr('net_quota_none')}"
            quota_alert = False

        est_cost, curr, _ = self._estimate_cost_for_bytes(month_total)
        cost_part = f"{self.tr('net_cost')}: {est_cost:.2f} {curr}"

        hotspot_ssids = extract_hotspot_ssids(app_cfg, self.net_cache)
        active_ssid = detect_active_wifi_ssid() if hotspot_ssids else ""
        hotspot_part = ""
        if active_ssid and active_ssid in hotspot_ssids:
            act_word = "AKTYWNY" if self.active_lang() == "pl" else "ACTIVE"
            hotspot_part = f"{self.tr('net_hotspot')}: {active_ssid} ({act_word})"
        elif hotspot_ssids:
            hotspot_part = f"{self.tr('net_hotspot')}: {', '.join(hotspot_ssids)}"

        session_total = self.widget_session_rx + self.widget_session_tx
        session_part = (
            f"{self.tr('net_session')}: {format_bytes(session_total)} "
            f"(↓{format_bytes(self.widget_session_rx)} ↑{format_bytes(self.widget_session_tx)})"
        )

        dns_part = f"DNS: {detect_dns_profile(usage, app_cfg, self.net_cache)}"
        ufw_part = f"UFW: {detect_ufw_profile(usage, app_cfg, self.net_cache)}"

        self.current_vpn_txt, self.current_vpn_flag = detect_vpn_status_and_flag(
            usage, app_cfg, self.tr("net_vpn_none")
        )
        self.last_vpn_refresh = now

        vpn_is_up = self._is_vpn_tunnel_up()
        if vpn_is_up:
            act_list = self.get_active_vpn_profiles()
            if act_list:
                self.last_known_vpn_profile = act_list[0]
        if self.prev_vpn_connected is True and not vpn_is_up:
            if self._is_vpn_autorestart_enabled():
                self._trigger_vpn_tunnel_lost_autorestart()
        self.prev_vpn_connected = vpn_is_up

        vpn_txt = self.current_vpn_txt
        vpn_flag = self.current_vpn_flag

        net_title_lbl = self.title_labels_map.get("net_block")
        if net_title_lbl:
            net_title_lbl.set_text(self.get_block_title("net_block"))

        inline_vpn_msg = ""
        if self.vpn_status_banner_msg and now <= self.vpn_status_banner_until:
            inline_vpn_msg = self.vpn_status_banner_msg

        if inline_vpn_msg:
            vpn_part = f"VPN: {inline_vpn_msg}"
        else:
            vpn_part = f"VPN: {vpn_flag} {vpn_txt}" if vpn_flag else f"VPN: {vpn_txt}"

        ks_state = (self.tr("sec_on") if self._is_killswitch_enabled() else self.tr("sec_off"))
        ks_part = f"Kill switch (UFW): {ks_state}"

        lines = [
            f"{self.tr('net_traffic')}: ↓ {format_bytes(received_rate)}/s  |  ↑ {format_bytes(sent_rate)}/s",
            session_part,
            time_part,
            day_part,
            month_part,
            quota_part,
            cost_part,
        ]
        if hotspot_part:
            lines.append(hotspot_part)
        lines.extend([
            dns_part,
            ufw_part,
            vpn_part,
            ks_part,
        ])

        rendered_net = []
        for line in lines:
            if line == quota_part and quota_alert:
                rendered_net.append(f'<span foreground="{ALERT_COLOR}">{html.escape(line)}</span>')
            elif line == vpn_part and inline_vpn_msg:
                col_vpn = "#51e0ad" if "✓" in inline_vpn_msg else "#ffd166"
                rendered_net.append(f'<span foreground="{col_vpn}">{html.escape(line)}</span>')
            elif line == vpn_part and not vpn_is_up and self._is_vpn_autorestart_enabled():
                rendered_net.append(f'<span foreground="#ffd166">{html.escape(line)}</span>')
            else:
                rendered_net.append(html.escape(line))
        self.network_label.set_markup("\n".join(rendered_net))

    def update_security_block(self, force=False):
        sec_title_lbl = self.title_labels_map.get("security_block")
        if sec_title_lbl:
            sec_title_lbl.set_text(self.get_block_title("security_block"))

        now_ts = time.time()
        last_ts = parse_float_loose(self.security_snapshot.get("checked_ts", 0.0), 0.0)

        cfg_now = read_json(CONFIG_FILE)
        allowed_ports = extract_allowed_ports(cfg_now, self.net_cache)
        allowed_apps = extract_allowed_apps(cfg_now, self.net_cache)
        if force or not self.security_snapshot or (now_ts - last_ts) >= SECURITY_REFRESH_SECONDS:
            self.security_snapshot = run_readonly_security_check(
                self.tr,
                lang=self.active_lang(),
                prev_snapshot=self.security_snapshot,
                allowed_ports=allowed_ports,
                allowed_apps=allowed_apps,
            )
            self.net_cache["security_snapshot"] = self.security_snapshot
            save_json(WIDGET_NET_CACHE_FILE, self.net_cache)

        lang = self.active_lang()
        manual_txt = self.tr("sec_manual")
        snap = self.security_snapshot
        upd_red = bool(snap.get("updates_overdue_red"))
        lynis_red = bool(snap.get("lynis_stale_red"))

        raw_upd = str(snap.get("updates", manual_txt))
        sys_cnt = int(snap.get("updates_sys_count", 0) or 0)
        app_cnt = int(snap.get("updates_app_count", 0) or 0)
        tot_cnt = int(snap.get("updates_total_count", 0) or 0)

        m_full = re.search(r"(\d+)\s+(?:dostępne|available)\s*\((\d+)\s+system\s+(\d+)\s+(?:aplikacje|apps)\)", raw_upd)
        if m_full:
            tot_cnt = int(m_full.group(1))
            sys_cnt = int(m_full.group(2))
            app_cnt = int(m_full.group(3))

        if tot_cnt > 0:
            if lang == "pl":
                upd_val = f"{tot_cnt} dostępne ({sys_cnt} system {app_cnt} aplikacje)"
            else:
                upd_val = f"{tot_cnt} available ({sys_cnt} system {app_cnt} apps)"
        elif raw_upd.strip() == "0" or snap.get("updates_ok") is True:
            upd_val = "0"
        else:
            upd_val = manual_txt

        if "reboot_required" in snap:
            reboot_val = self.tr("sec_yes") if snap.get("reboot_required") else self.tr("sec_no")
        else:
            raw_reb = str(snap.get("reboot", "")).upper()
            if raw_reb in ("TAK", "YES"):
                reboot_val = self.tr("sec_yes")
            elif raw_reb in ("NIE", "NO"):
                reboot_val = self.tr("sec_no")
            else:
                reboot_val = manual_txt

        ufw_en = snap.get("ufw_enabled")
        if ufw_en is True:
            ufw_val = self.tr("sec_on")
        elif ufw_en is False:
            ufw_val = self.tr("sec_off")
        else:
            raw_ufw = str(snap.get("ufw", "")).upper()
            if raw_ufw in ("WŁĄCZONY", "ENABLED", "ON"):
                ufw_val = self.tr("sec_on")
            elif raw_ufw in ("WYŁĄCZONY", "DISABLED", "OFF"):
                ufw_val = self.tr("sec_off")
            else:
                ufw_val = manual_txt

        srv_cnt = snap.get("services_count")
        if srv_cnt is None:
            m_srv = re.search(r"(\d+)\s+(?:porty nasłuchujące|listening ports)", str(snap.get("services", "")))
            if m_srv:
                srv_cnt = int(m_srv.group(1))
        if srv_cnt is not None:
            services_val = f"{srv_cnt} porty nasłuchujące" if lang == "pl" else f"{srv_cnt} listening ports"
        else:
            services_val = manual_txt

        lynis_date = snap.get("lynis_date")
        lynis_score = snap.get("lynis_score")
        if not lynis_date:
            m_lyn = re.search(r"(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}).*?\((\d+)/100", str(snap.get("lynis", "")))
            if m_lyn:
                lynis_date = m_lyn.group(1)
                lynis_score = int(m_lyn.group(2))
        if lynis_date:
            score_s = f"{lynis_score}/100pkt" if lynis_score is not None else manual_txt
            lynis_val = f"ostatni audyt: {lynis_date} ({score_s})" if lang == "pl" else f"last audit: {lynis_date} ({score_s})"
        else:
            lynis_val = manual_txt

        upd_line_plain = f"{self.tr('sec_updates')}: {upd_val}"
        if upd_red:
            upd_line_markup = f'<span foreground="{ALERT_COLOR}">{html.escape(upd_line_plain)}</span>'
        elif sys_cnt > 0:
            escaped_line = html.escape(upd_line_plain)
            upd_line_markup = re.sub(
                r"(\d+\s+system)",
                rf'<span foreground="{ALERT_COLOR}">\1</span>',
                escaped_line,
                count=1,
            )
        else:
            upd_line_markup = html.escape(upd_line_plain)

        unexp_ports = [int(p) for p in (snap.get("unexpected_ports") or []) if str(p).isdigit()]
        unexp_red = bool(snap.get("unexpected_ports_red")) or (len(unexp_ports) > 0)

        row_specs = [
            (upd_line_markup, True),
            (f"{self.tr('sec_reboot')}: {reboot_val}", False, False),
            (f"{self.tr('sec_ufw')}: {ufw_val}", False, False),
            (f"{self.tr('sec_services')}: {services_val}", False, False),
        ]
        if unexp_ports:
            ports_str = ", ".join(str(p) for p in unexp_ports[:8])
            warn_lbl = (
                f"! Nieoczekiwane porty: {ports_str}"
                if lang == "pl"
                else f"! Unexpected ports: {ports_str}"
            )
            row_specs.append((warn_lbl, unexp_red, False))
        clam = snap.get("clamav")
        if not isinstance(clam, dict):
            clam = inspect_clamav_status(lang=lang)
        clam_plain = clam.get("line_plain") or f"ClamAV: {clam.get('sig_label', '')}"
        clam_plain = re.sub(r"(\b\d{1,2}\s+[A-Za-z]{3}\s+20\d)(?=\s|\|)", r"\g<1>6", clam_plain)
        clam_alert = bool(clam.get("needs_update_alert"))
        t_level = clam.get("threat_level", "none")
        threat_colors = {
            "none": "#51e0ad",
            "low": "#ffd166",
            "medium": "#ff9f43",
            "high": "#ff4d4d",
        }
        t_col = threat_colors.get(t_level, self.body_color)
        esc_clam = html.escape(clam_plain)
        if clam_alert:
            upd_badge = " [zaktualizuj]" if lang == "pl" else " [update]"
            esc_clam = f'<span foreground="{ALERT_COLOR}">{esc_clam}{html.escape(upd_badge)}</span>'
        elif " | " in esc_clam:
            head_part, _, tail_part = esc_clam.rpartition(" | ")
            esc_clam = f'{head_part} | <span foreground="{t_col}">{tail_part}</span>'
        row_specs.append((esc_clam, True))

        row_specs.extend([
            (f"{self.tr('sec_lynis')}: {lynis_val}", lynis_red, False),
            (f"{self.tr('sec_checked_at')}: {snap.get('checked_time', '--:--:--')}", False, False),
        ])
        rendered_rows = []
        for row in row_specs:
            if len(row) == 2 and row[1]:
                rendered_rows.append(row[0])
            else:
                txt, is_red, _ = row
                rendered_rows.append(
                    f'<span foreground="{ALERT_COLOR}">{html.escape(txt)}</span>'
                    if is_red
                    else html.escape(txt)
                )
        self.security_label.set_markup("\n".join(rendered_rows))
        if force:
            self.fit_size_to_content(force=True)

    def update_processes(self, cpu_stats):
        top_cpu_lbl = self.title_labels_map.get("top_cpu_block")
        if top_cpu_lbl:
            top_cpu_lbl.set_text(self.get_block_title("top_cpu_block"))

        top_ram_lbl = self.title_labels_map.get("top_ram_block")
        if top_ram_lbl:
            top_ram_lbl.set_text(self.get_block_title("top_ram_block"))

        current = read_process_snapshot()

        current_total = cpu_stats.get("cpu", (0, 0))[0]
        total_delta = max(1, current_total - self.process_cpu_total_previous)
        core_count = max(1, os.cpu_count() or 1)

        _, ram_total, _, _ = read_memory()

        for pid, process in current.items():
            previous = self.process_previous.get(pid)
            tick_delta = process["ticks"] - previous["ticks"] if previous else 0

            raw_cpu = tick_delta / total_delta * core_count * 100.0
            process["cpu_percent"] = max(0.0, raw_cpu)
            process["ram_percent"] = (
                max(0.0, min(100.0, 100.0 * process["rss"] / ram_total))
                if ram_total else 0.0
            )

        self.process_previous = current
        self.process_cpu_total_previous = current_total

        top_cpu = sorted(
            current.items(),
            key=lambda item: item[1]["cpu_percent"],
            reverse=True,
        )[:5]

        top_ram = sorted(
            current.items(),
            key=lambda item: item[1]["rss"],
            reverse=True,
        )[:5]

        name_col = self.tr("proc_name_col")

        def format_processes(items):
            lines = [f" PID  CPU%   RAM     {name_col}"]
            for pid, process in items:
                name = process["name"][:9]
                cpu_val = max(0.0, process["cpu_percent"])
                lines.append(
                    f"{pid:>4} "
                    f"{cpu_val:4.1f} "
                    f"{format_bytes(process['rss']):>7} "
                    f"{name}"
                )
            return "\n".join(lines)

        self.cpu_process_label.set_text(format_processes(top_cpu))
        self.ram_process_label.set_text(format_processes(top_ram))

    def refresh(self):
        if self.reads_paused:
            return True

        now = time.monotonic()

        self.update_network_combined(now)
        self.update_security_block(force=False)
        cpu_stats = self.update_cpu()
        self.update_memory()

        if now - self.last_disk_refresh >= DISK_REFRESH_SECONDS or not self.get_plain_text(self.disk_label):
            self.update_disks()
            self.last_disk_refresh = now

        if now - self.last_process_refresh >= PROCESS_REFRESH_SECONDS or not self.get_plain_text(self.cpu_process_label):
            self.update_processes(cpu_stats)
            self.last_process_refresh = now

        if now - self.last_json_refresh >= JSON_REFRESH_SECONDS:
            self.update_hw_user_bar()
            self.last_json_refresh = now

        self.update_top_status_strip()
        self.fit_size_to_content()
        return True


if __name__ == "__main__":
    import signal
    dashboard = Dashboard()
    dashboard.connect("destroy", dashboard.on_close)
    GLib.unix_signal_add(GLib.PRIORITY_HIGH, signal.SIGTERM, lambda *_: (dashboard.on_close(), False)[1])
    GLib.unix_signal_add(GLib.PRIORITY_HIGH, signal.SIGINT, lambda *_: (dashboard.on_close(), False)[1])
    dashboard.show_all()
    dashboard.refresh_outer_frame_visibility()
    dashboard.fit_size_to_content(force=True)
    Gtk.main()

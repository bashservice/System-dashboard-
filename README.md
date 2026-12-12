<div align="center">

<!-- Baner nagłówkowy (Capsule Render) -->
<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0f172a,50:1e3a8a,100:0284c7&height=170&section=header&text=System%20Dashboard&fontSize=42&fontColor=ffffff&animation=twinkling&desc=Lekki%20widget%20monitorowania%20zasob%C3%B3w%2C%20sieci%20i%20bezpiecze%C5%84stwa%20w%20GTK%203&descAlign=50&descAlignY=72" alt="System Dashboard Banner" />

<br />

<!-- Odznaki technologiczne (Shields.io) -->
![Linux](https://img.shields.io/badge/OS-Linux-FCC624?style=for-the-badge&logo=linux&logoColor=black)
![Python](https://img.shields.io/badge/Python-3.8%2B-3776AB?style=for-the-badge&logo=python&logoColor=white)
![GTK 3](https://img.shields.io/badge/GUI-GTK%203%20%2F%20PyGObject-4A86CF?style=for-the-badge&logo=gnome&logoColor=white)
![Go](https://img.shields.io/badge/TUI-Go%20%2F%20Bubble%20Tea-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Security](https://img.shields.io/badge/Security-UFW%20%7C%20Lynis%20%7C%20ClamAV-0F766E?style=for-the-badge)
![Network](https://img.shields.io/badge/Network-Traffic%20%26%20VPN-2563EB?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-16A34A?style=for-the-badge)

</div>

**System Dashboard** (`dashboard-gtk3-v48.py`) to lekki, zawsze widoczny na wierzchu (*always-on-top*), bezramkowy widget desktopowy stworzony w **Python 3** i **GTK 3** dla systemów Linux. Aplikacja dostarcza w czasie rzeczywistym najważniejszych informacji o sprzęcie, obciążeniu zasobów, ruchu sieciowym (wraz z limitami transferu, szacowaniem kosztów i statusem VPN) oraz stanie bezpieczeństwa systemu — bez obciążania środowiska graficznego.

[Główne funkcje](#główne-funkcje) •
[Odpowiednik CLI / TUI — `action-mc`](#odpowiednik-cli--tui--action-mc) •
[Wymagane pakiety i programy](#wymagane-pakiety-i-zewnętrzne-programy) •
[Interfejs i personalizacja](#interfejs-i-personalizacja) •
[Uruchamianie](#uruchamianie) •
[Konfiguracja i pliki stanu](#konfiguracja-i-pliki-stanu) •
[Licencja](#licencja)

## ✨ Główne funkcje

### 🖥️ Informacje o systemie i zasobach

* **Informacje o systemie:** nazwa hosta, zalogowany użytkownik, architektura, dystrybucja (`/etc/os-release` z ikoną), wersja jądra Linux, model procesora, liczba rdzeni oraz aktualne taktowanie w GHz.

* **Monitor CPU z historią na żywo:** łączne zużycie (`ALL`) oraz obciążenie każdego rdzenia osobno z 5-stopniową skalą kolorów (co 20%, alert powyżej `90%`) oraz wykresem iskrowym (*sparkline*) z ostatnich odczytów.

* **RAM / SWAP:** paski postępu i dokładne zużycie pamięci operacyjnej oraz wymiany z akcją szybkiego zwalniania SWAP (`swapoff -a && swapon -a`).

* **Top 5 CPU / Top 5 RAM:** dynamiczne zestawienie 5 najbardziej obciążających procesów pod kątem procesora oraz pamięci RSS (`PID`, `CPU%`, `RAM`, `NAZWA`).

* **Dyski / pamięć:** przegląd zamontowanych partycji (`/proc/mounts`) wraz z podglądem miejsca możliwego do odzyskania (pamięć podręczna APT, raporty awarii, logi, cache przeglądarek, Kosz — w trybie bezpiecznego podglądu bez usuwania plików).

### 🌐 Sieć — ruch, zużycie i koszty

* **Pomiar na żywo:** bieżąca prędkość pobierania i wysyłania (`↓` / `↑`), licznik sesji, zużycie dzienne oraz miesięczne.

* **Kwoty miesięczne i estymacja kosztów:** definiowanie miesięcznego limitu transferu (GB), ceny pakietu i waluty, wraz z raportami miesięcznymi oraz prognozą w skali rocznej.

* **Obsługa Hotspotów Wi-Fi:** oznaczanie bieżącej sieci SSID jako hotspot i sygnalizacja aktywnego połączenia.

* **Integracja sieciowa:** podgląd i szybkie przełączanie profili **UFW** (*Dom*, *Biuro*, *Publiczny*), profili **DNS** (*Quad9*, *Cloudflare*, *VPN auto/revert*), wykrywanie aktywnego połączenia **VPN** (z flagą kraju) oraz restart usług `systemd-resolved`, `NetworkManager` i ponowne łączenie Wi-Fi.

### 🛡️ Bezpieczeństwo i audyt

* **Aktualizacje systemowe:** zliczanie dostępnych aktualizacji (`APT`, `Snap`, `Flatpak`) z podziałem na pakiety systemowe i aplikacje oraz sygnalizacją zaległości powyżej 24 godzin.

* **Firewall UFW i restart systemu:** kontrola aktywności zapory sieciowej oraz wykrywanie flagi `/var/run/reboot-required`.

* **Monitorowanie otwartych portów (`ss`):** wykrywanie nasłuchujących gniazd TCP/UDP, obsługa listy dozwolonych portów i zaufanych procesów (np. `NetworkManager`, `dnsmasq`) oraz możliwość zablokowania nieoczekiwanych portów regułą `UFW deny`.

* **Integracja z Lynis:** odczyt najnowszego raportu HTML z audytu bezpieczeństwa (data audytu i *Hardening Index* w skali `/100 pkt`, alert gdy raport jest starszy niż 7 dni) oraz uruchamianie nowego audytu z poziomu menu.

* **Integracja z ClamAV / ClamTk:** sprawdzanie statusu usługi, wersji i daty bazy sygnatur (`sigtool` / `freshclam`), weryfikacja dostępności nowszych definicji oraz podgląd wyników ostatnich skanowań.

## 💻 Odpowiednik CLI / TUI — `action-mc`

`action-mc` to terminalowy (TUI) odpowiednik pulpitu System Dashboard napisany w Go (Bubble Tea + Lipgloss), zaprojektowany w układzie dwuokiennym inspirowanym Midnight Commanderem. Pozwala wygodnie monitorować system i uruchamiać te same akcje administracyjne z poziomu terminala lub połączenia SSH — bez konieczności używania środowiska graficznego.

### ✨ Najważniejsze funkcje action-mc

* **Widok dwuokienny z paskiem menu:**
  * **Lewe okno:** widżet na żywo (paski postępu CPU, RAM i SWAP, status systemu, dysków, sieci i bezpieczeństwa) lub kontekstowe formularze i okna potwierdzeń.
  * **Prawe okno:** wyniki wykonanych poleceń, raporty i logi z przewijaniem (`PgUp` / `PgDn`) oraz wskaźnikiem postępu podczas działania akcji.
  * **Rozwijane menu górne (`F9` / `m`):** kategorie **System**, **Sieć**, **Bezpieczeństwo** oraz **Opcje**.

* **System, procesy i czyszczenie:**
  * Podgląd informacji o systemie, zalogowanych użytkowników (`who`), szczegółów CPU i RAM/SWAP oraz szybkie zwalnianie pamięci SWAP.
  * Zestawienia najbardziej obciążających procesów (`Top procesy (CPU)` oraz `Top procesy (RAM)`).
  * Bezpieczny podgląd miejsc do wyczyszczenia (`Skanuj czyszczenie (podgląd)` — pamięć podręczna APT, raporty awarii, logi, cache przeglądarek, Kosz).

* **Sieć, VPN, DNS i zapora UFW:**
  * Raport zużycia transferu i kosztów (`Raport zużycia sieci i kosztów`) oparty o dane z `dashboard_net_cache.json` oraz formularz ustawiania kwoty miesięcznej i stawki pakietu.
  * Oznaczanie aktywnego SSID jako hotspot, ponowne łączenie Wi-Fi, restart usług NetworkManager i systemd-resolved oraz przeładowanie UFW.
  * **Kreator połączenia VPN (Wizard)** (rozłączenie aktywnego VPN/kill switcha → restart NetworkManager → ponowne połączenie VPN → zapis logu do `~/.config/vpn-country-indicator/vpn_wizard.log`) oraz wbudowany **Kill switch** (włączanie, wyłączanie i test wycieków IPv4/IPv6).
  * Okna podręczne (*popup*) i formularze do zarządzania profilami DNS (w tym `VPN (auto / revert)`), UFW oraz profilami połączeń NetworkManager (aktywacja/wyłączanie, podgląd szczegółów, przełączanie `autoconnect`, duplikowanie, eksport, import `.conf`/`.ovpn`, dodawanie Ethernet, backup, przywracanie kopii i usuwanie).

* **Bezpieczeństwo i personalizacja:**
  * Pełny podgląd bezpieczeństwa, sprawdzanie aktualizacji oraz uruchamianie ustawień aktualizacji i menedżera oprogramowania.
  * Lista otwartych portów (`ss`), formularz dozwolonych portów i zaufanych aplikacji oraz blokowanie nieoczekiwanych portów regułami `UFW deny`.
  * Aktualizacja baz ClamAV, uruchamianie ClamTk, podgląd raportów skanowania oraz audyt Lynis.
  * Włączanie/ukrywanie bloków widżetu w lewym oknie, tryb powiększania okien (`z`), ukrywanie do powłoki (`Ctrl+O`) oraz zapis konfiguracji w `~/.config/action-mc/tui.json`.

### 🚀 Kompilacja i skróty klawiszowe action-mc

Wymagany jest kompilator Go (`go`) oraz zależności modułu `bubbletea` i `lipgloss`:

```bash
go build -o action-mc .
./action-mc
```

| Klawisz / Skrót | Działanie |
| :--- | :--- |
| `F9` / `m` | Otwiera lub zamyka górne menu rozwijane |
| `←` / `→` | Zmienia kategorię w menu (`System`, `Sieć`, `Bezpieczeństwo`, `Opcje`) |
| `↑` / `↓` | Wybiera akcję w menu / pozycję na liście lub przewija lewe okno |
| `Enter` | Uruchamia wybraną akcję, otwiera opcje profilu lub zatwierdza formularz |
| `PgUp` / `PgDn` | Przewija wynik akcji w prawym oknie |
| `z` | Przełącza powiększenie okna (dwuokienny → lewe → prawe → ukrycie do powłoki) |
| `Ctrl+O` | Ukrywa/przywłaszcza widok TUI do powłoki |
| `q` / `F10` / `Ctrl+C` | Zapisuje konfigurację i kończy program |

## 📦 Wymagane pakiety i zewnętrzne programy

### 1. Wymagane do uruchomienia GUI (obowiązkowe)

* **Python `3.8+`**

* **PyGObject (`python3-gi`, `python3-gi-cairo`)** oraz **GTK 3 (`gir1.2-gtk-3.0`)**

Instalacja na Debian / Ubuntu:

```bash
sudo apt update
sudo apt install python3-gi python3-gi-cairo gir1.2-gtk-3.0
```

### 2. Zewnętrzne programy i narzędzia systemowe (zalecane)

Widget działa bez poniższych programów (wtedy niedostępne pozycje oznaczane są jako *„wymaga ręcznego sprawdzenia”*), natomiast ich zainstalowanie odblokowuje pełne funkcje modułów sieciowych i bezpieczeństwa:

| Program / Pakiet | Polecenia w systemie | Do czego jest używany w widgetcie |
| :--- | :--- | :--- |
| **Lynis** (`lynis`) | `lynis` | Lokalny audyt bezpieczeństwa systemu, odczyt *Hardening Index* oraz generowanie kolorowego raportu HTML |
| **ClamAV & ClamTk** (`clamav`, `clamav-freshclam`, `clamtk`) | `clamscan`, `freshclam`, `sigtool`, `clamtk` | Sprawdzanie statusu antywirusa, wersji i aktualności bazy sygnatur, aktualizacja baz oraz podgląd raportów skanowania |
| **UFW** (`ufw`) | `ufw` | Podgląd statusu zapory sieciowej, przełączanie profili (*Dom*, *Biuro*, *Publiczny*) i blokowanie nieoczekiwanych portów |
| **NetworkManager** (`network-manager`) | `nmcli` | Wykrywanie aktywnej sieci Wi-Fi (SSID), obsługa hotspotów, status połączeń VPN oraz ponowne łączenie Wi-Fi |
| **systemd-resolved** (`systemd`) | `resolvectl`, `systemctl` | Przełączanie profili DNS (*Quad9*, *Cloudflare*, *VPN*) oraz restart usług sieciowych |
| **iproute2** (`iproute2`) | `ss` | Wykrywanie otwartych/nasłuchujących portów TCP i UDP oraz przypisanych do nich procesów |
| **PolicyKit** (`policykit-1` / `pkexec`) | `pkexec` | Bezpieczne autoryzowanie operacji administracyjnych (zmiana reguł UFW, DNS, zwalnianie SWAP) z okna graficznego |
| **Narzędzia aktualizacji** (`update-notifier-common`, `gnome-software`, `snapd`, `flatpak`) | `apt-check`, `gnome-software`, `snap`, `flatpak` | Zliczanie dostępnych aktualizacji systemowych i aplikacji oraz otwieranie menedżera aktualizacji |

Szybka instalacja pakietów narzędziowych (Debian / Ubuntu):

```bash
sudo apt install lynis clamav clamav-freshclam clamtk ufw iproute2 network-manager
```

## 🎨 Interfejs i personalizacja

Widget działa jako przezroczyste okno przypięte do pulpitu (domyślnie w prawym górnym rogu ekranu) z pełną obsługą z poziomu menu kontekstowego (prawy przycisk myszy):

* **Tryb zmiany rozmiaru i układu (`zmien rozmiar`):**
  * Płynne skalowanie całego widgetu za pomocą 8 uchwytów narożnych i krawędziowych.
  * Zmiana kolejności poszczególnych sekcji strzałkami `↑` / `↓`.
  * Zwijanie i rozwijanie wybranych bloków kliknięciem w ich nagłówek.
  * Automatyczne wstrzymywanie odświeżania podczas zmiany rozmiaru lub najechania kursorem w trybie edycji.

* **Wygląd i typografia:** wybór koloru nagłówków i treści, rozmiaru czcionki (`8 pt` – `14 pt`) oraz kroju spośród wszystkich czcionek zainstalowanych w systemie.

* **Wielojęzyczność (`PL` / `EN`):** automatyczne wykrywanie języka środowiska lub ręczne przełączanie między językiem polskim i angielskim.

* **Automatyczne dopasowanie motywu okien dialogowych:** wykrywanie jasnego lub ciemnego motywu systemowego GNOME/GTK.

## 🚀 Uruchamianie

1. Sklonuj repozytorium lub pobierz plik `dashboard-gtk3-v48.py`:

```bash
git clone https://github.com/bashservice/<nazwa-repozytorium>.git
cd <nazwa-repozytorium>
```

2. Nadaj uprawnienia wykonywania i uruchom aplikację:

```bash
chmod +x dashboard-gtk3-v48.py
python3 dashboard-gtk3-v48.py
```

## ⚙️ Konfiguracja i pliki stanu

Widget przechowuje swoje ustawienia układu, liczniki ruchu sieciowego oraz pamięć podręczną audytów w katalogu użytkownika `~/.config/vpn-country-indicator/`:

| Plik | Przeznaczenie |
| :--- | :--- |
| `dashboard_layout.json` | Kolejność bloków, zwinięte sekcje, pozycja okna, skala, kolory i czcionki |
| `dashboard_net_cache.json` | Dzienne i miesięczne liczniki transferu, kwoty, stawki kosztów oraz wynik ostatniego sprawdzenia bezpieczeństwa |
| `config.json` | Współdzielona konfiguracja profili DNS/UFW, hotspotów SSID, dozwolonych portów i zaufanych aplikacji |

## 📄 Licencja

Kod samego interfejsu GUI (`dashboard-gtk3-v48.py`) w tym repozytorium jest udostępniany na licencji **MIT**.

Wykorzystywane biblioteki i opcjonalne narzędzia systemowe podlegają własnym licencjom i nie są dystrybuowane w ramach tego repozytorium:

* **Biblioteka standardowa Pythona** — *PSF License*
* **PyGObject (`gi`), GTK 3, GDK, GLib, Pango** — *LGPL-2.1+*
* **Zewnętrzne narzędzia systemowe** (m.in. *UFW*, *NetworkManager*, *systemd*, *Lynis*, *ClamAV* / *ClamTk*) — instalowane i używane przez użytkownika we własnym zakresie zgodnie z ich licencjami.

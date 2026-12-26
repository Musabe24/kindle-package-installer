# Wartung und Release-Abnahme

Gilt für den öffentlichen Quellstand dieses Branches. Das Add-on setzt einen kompatiblen Kindle mit KUAL voraus. Es installiert geprüfte App-Pakete, keine Firmware. Ein öffentlicher Quellstand oder ein gebautes Archiv ist noch kein freigegebenes Update.

## Orientierung

- [Build und Gerät](../README.md) beschreibt Abhängigkeiten, Tests und Ersteinrichtung.
- [Paketformat 1](kual-package-format.md) definiert Katalog, Assets, Firmware-Kompatibilität, Signatur und Paketlayout.
- [installer/](../installer/) enthält Go-Logik für Katalog, GitHub-Download, Paketprüfung und Transaktion. `profile_manga_reader.go` beschreibt das erste Profil; weitere Apps sind getrennte, explizite Profile.
- [transaction.go](../installer/transaction.go) trennt Staging, aktiven Stand und Rückfallversion durch ein Journal. Alte App-Dateien bleiben für die Wiederherstellung erhalten. Benutzerdaten der App liegen außerhalb des zu ersetzenden Erweiterungsordners.

## Abnahme vor Veröffentlichung

1. `(cd installer && go test ./... && go vet ./...)` und `./build.sh` durchführen.
2. Paket und Manifest aus einem festgehaltenen App-Commit bauen. Das Manifest mit einem bereits eingerichteten, vertrauenswürdigen Minisign-Publisher-Schlüssel signieren; den privaten Schlüssel nie in Repository, Build-Artefakt oder auf das Gerät kopieren. Keine Testschlüssel als Produktions-Vertrauenskette verwenden.
3. Richtigen Kanal, Zielgerät, Firmware, Dateinamen, Pflichtdateien, Größen/Prüfsumme und Lizenzunterlagen prüfen. GitHubs automatisch erzeugte Quellarchive sind keine installierbaren Pakete.
4. Vor Freigabe mit Testdaten: gültiges Update, Ablehnung bei falscher Signatur/inkompatibler Firmware/ungültigem Archiv, Abbruch beim Download und Wiederaufnahme nach unterbrochener Aktivierung prüfen. Auf tatsächlicher Hardware zusätzlich UI, Starttest, freier Platz und Rückkehr zur vorherigen Version abnehmen.
5. Veröffentlichte Versionen und Prüfstatus getrennt vom Entwicklungsstand festhalten. Ein Emulator-Test oder ein lokales Paket ist kein Nachweis für ein verfügbares Stable-Release.

## Wenn ein Update abbricht

Betroffenes Paket zunächst erneut im Installer öffnen, damit dessen vorhandenes Transaktionsjournal ausgewertet werden kann. Keine parallelen Änderungen am gleichen App-Ordner durchführen, keine temporären Transaktionsordner oder die vorherige Version manuell löschen, solange der Zustand unklar ist. Bei Diagnose die betroffene Version, Firmware sowie Fehlermeldung notieren; Schlüssel und private Gerätedaten nicht teilen.

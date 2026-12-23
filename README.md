# Kindle Package Installer

Ein separates KUAL-Add-on für signierte Paket-Updates von GitHub Releases.
Der Installer zeigt freigegebene Pakete, installierte Version, Stable/Beta und
Downloadgröße. Er installiert erst nach einer ausdrücklichen Bestätigung.

**Status:** Entwicklungsstand 0.1.0. ARM-Build und Emulator geprüft;
noch keine Freigabe am echten Gerät. Voraussetzung: ein Kindle Paperwhite 4
mit bereits funktionierendem KUAL. Kein Firmware-Installer und kein
Jailbreak-Werkzeug.

## Paketkatalog

Jedes Paket hat ein eigenes, lokal festgelegtes Profil:
Paket-ID, öffentlicher Anzeigename, GitHub-Repository, KUAL-Erweiterungsordner,
Pflichtdateien und Starttest. Der Installer verwendet pro Paket einen vorab
vertrauenswürdig hinterlegten öffentlichen Schlüssel. Eine URL lässt sich
nicht frei als Installationsquelle eingeben.

- **Manga Reader**: erstes freigegebenes Profil im Code.
- Weitere, unabhängige Apps können als eigene Profile hinzugefügt werden.
  Für öffentliche Leser sind noch keine signierten Update-Dateien verfügbar.

## Bauen

Benötigt einen Linux-Rechner, Go ab 1.24, ARM-Hard-Float-GNU-Cross-Compiler,
Make, curl und tar. `./build.sh` lädt die geprüfte FBInk-Version und baut
das Add-on unabhängig vom Manga Reader.

```sh
./build.sh
(cd installer && go test ./... && go vet ./...)
```

Der lokale Build liegt unter `build/kindle-package-installer-0.1.0.tar.gz`.
Für einen späteren Gerätetest siehe
[Ersteinrichtung und Paketformat](docs/kual-package-format.md).

## Sicherheit

GitHub liefert die Dateien über HTTPS. Der Installer prüft zusätzlich die
Minisign-Signatur des Manifests, die exakte Firmware-Freigabe, die Prüfsumme
und den sicheren Archivaufbau. Es gibt keine Installationsskripte aus
fremden Paketen. Ein fehlgeschlagener Starttest stellt die vorherige
App-Version wieder her. Mehrere Pakete haben getrennte Update-Zustände.

Quellcode unter [GPL-3.0](LICENSE).

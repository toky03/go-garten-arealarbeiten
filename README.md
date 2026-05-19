# Garten Letter

Link auf Github Projekt: https://github.com/toky03/go-garten-arealarbeiten

Mahnbriefe versenden, basierend auf Mitgliederliste und Konfiguration

## Build für Windows (.exe)

### Aus Linux/macOS (Cross-Compile)

```bash
GOOS=windows GOARCH=amd64 go build -o areal_aufgebot.exe .
```

### Direkt unter Windows

```powershell
go build -o areal_aufgebot.exe .
```

### Ausführen unter Windows

- `areal_aufgebot.exe` zusammen mit den Ordnern `data`, `xml` und `output` im gleichen Projektverzeichnis verwenden.
- Danach `areal_aufgebot.exe` starten.

## Vorgehen
1. Ordner `data` erstellen

2. arealarbeit_aufgebot_configuration.xlsx erstellen
3. In der Datei drei Arbeitsblätter anlegen:
	- de: Spalten `key`, `value` mit den Schlüsseln `aufgebot`, `title`, `date_init`, `date`, `time_init`, `time`, `where_init`, `where`, `excuses`, `comitee`
	- fr: gleiche Struktur wie `de`
	- renter: Spalten `parzelle`, `kuendigung`, `letzter_grund`, `letzte_mahnung`
4. Mitgliederliste hinzufügen
5. main.go ausführen
6. Die Word Dateien befinden sich im Ordner output
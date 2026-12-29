# fikrimdir

[English](../README.md) · [Türkçe](README.tr.md) · **Deutsch** · [Русский](README.ru.md) · [العربية](README.ar.md) · [中文](README.zh.md)

Eine Blockchain für Ideen. Ein erlaubnisfreies Proof-of-Work-UTXO-Ledger: Ideen aus Text, Bild, Audio und Kurzvideo werden öffentlich oder verschlüsselt geschrieben, bleiben unter den Schlüsseln ihres Inhabers und sind frei übertragbar.

- Website & Live-Explorer: <https://fikrimdir.com/de/>
- Netzwerk: **fikir**, Hauptcoin: **telif** (`TELIF`), zweiter Coin: **patent** (`PATENT`). Dies sind reine Protokolleinheiten; sie ersetzen weder Urheberrecht noch Patentanmeldung und sind keine Anlageberatung.
- Whitepapers (mathematisch): [`docs/`](.) und <https://fikrimdir.com/de/whitepaper.html>
- Downloads & Mining-Anleitung: <https://fikrimdir.com/de/indir.html> (Prüfsummen sind mit `ed25519` signiert)

## Repository-Struktur

| Verzeichnis | Inhalt |
|---|---|
| `chain/` | Go-Chain-Bibliothek: Konsens, UTXO- & Ideenzustand, Node (`fkmd`), Wallet & CLI (`fkm`), Browser-Wallet (`WASM`) |
| `backend/` | FastAPI: öffentliche `/api/v1`-API, Wallet-RPC-Proxy, Bitcoin-Verankerung (`OpenTimestamps`) |
| `frontend/` | Statische Website, Explorer und Browser-Wallet |
| `docs/` | Whitepaper-Quellen (Markdown + KaTeX) und Build-Werkzeuge |
| `deploy/` | Referenzkonfigurationen für Betrieb, Nginx, systemd und Monitoring |

## Bauen und testen

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Node / Miner starten:

```bash
./fkmd -net mainnet -data ./data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./data/checkpoints.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <fkm1… Adresse>
```

Die Konsensregeln stehen in [`docs/whitepaper.de.md`](whitepaper.de.md) (maßgeblicher Originaltext auf Türkisch: [`docs/whitepaper.tr.md`](whitepaper.tr.md)). Jede Änderung am Konsenscode erfordert Testvektoren und erfolgt per Hard Fork.

## Sicherheit

Schwachstellen bitte über [security.txt](https://fikrimdir.com/.well-known/security.txt) oder an `iletisim@fikrimdir.com` zuerst privat melden.

## Lizenz

MIT — siehe [LICENSE](../LICENSE).

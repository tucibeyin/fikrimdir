# fikrimdir

**English** · [Türkçe](docs/README.tr.md) · [Deutsch](docs/README.de.md) · [Русский](docs/README.ru.md) · [العربية](docs/README.ar.md) · [中文](docs/README.zh.md)

A blockchain for ideas. A permissionless, proof-of-work UTXO ledger: text, image, audio, and short video ideas are written publicly or encrypted, held under the owner's keys, and transferable without intermediaries.

- Website & live explorer: <https://fikrimdir.com/en/>
- Network: **fikir**, native coin: **telif** (`TELIF`), second coin: **patent** (`PATENT`). These are protocol unit names only; they do not grant legal copyright or patent registration and are not investment advice.
- Whitepapers (mathematical): [`docs/`](docs) and <https://fikrimdir.com/en/whitepaper.html>
- Downloads & mining guide: <https://fikrimdir.com/en/indir.html> (checksums are signed with `ed25519`)

## Repository layout

| Directory | Contents |
|---|---|
| `chain/` | Go chain library: consensus, UTXO & idea state, node (`fkmd`), wallet & CLI (`fkm`), browser wallet (`WASM`) |
| `backend/` | FastAPI: public `/api/v1`, wallet RPC proxy, Bitcoin anchoring (`OpenTimestamps`) |
| `frontend/` | Static website, explorer, and browser wallet |
| `docs/` | Whitepaper sources (Markdown + KaTeX) and static site build tools |
| `deploy/` | Reference deployment, nginx, systemd, and monitoring configs |

## Build and test

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Run a node / miner:

```bash
./fkmd -net mainnet -data ./data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./data/checkpoints.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <fkm1… address>
```

Consensus rules are specified in [`docs/whitepaper.en.md`](docs/whitepaper.en.md) (authoritative Turkish text: [`docs/whitepaper.tr.md`](docs/whitepaper.tr.md)). Any change touching consensus code requires test vectors and follows hard-fork rules.

## Security

To report a vulnerability, see [security.txt](https://fikrimdir.com/.well-known/security.txt) or email `iletisim@fikrimdir.com`. Please report privately first.

## License

MIT — see [LICENSE](LICENSE).

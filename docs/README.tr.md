# fikrimdir

[English](../README.md) · **Türkçe** · [Deutsch](README.de.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [中文](README.zh.md)

Fikirler için bir zincir. İzinsiz, proof-of-work tabanlı bir UTXO defteri: metin, görüntü, ses ve kısa video fikirler açık ya da şifreli yazılır, sahibinin anahtarında durur, devredilebilir.

- Site ve canlı gezgin: <https://fikrimdir.com>
- Ağ **fikir**, coin **telif** (`TELIF`), ikinci coin **patent** (`PATENT`). Bunlar yalnızca birim adlarıdır; yasal telif hakkı ya da patent tescili vermez, yatırım tavsiyesi değildir.
- Whitepaper'lar (matematiksel): [`docs/`](.) ve <https://fikrimdir.com/whitepaper.html>
- Yazılımı indirmek ve madenciliğe başlamak: <https://fikrimdir.com/indir.html> (özetler `ed25519` ile imzalıdır)

## Depo düzeni

| Klasör | İçerik |
|---|---|
| `chain/` | Go zincir kütüphanesi: konsensüs, UTXO ve fikir durumu, düğüm (`fkmd`), cüzdan ve komut satırı (`fkm`), tarayıcı cüzdanı (`WASM`) |
| `backend/` | FastAPI: herkese açık `/api/v1`, cüzdan RPC vekili, Bitcoin çıpası (`OpenTimestamps`) |
| `frontend/` | Statik site, gezgin ve tarayıcı cüzdanı |
| `docs/` | Whitepaper kaynakları (Markdown + KaTeX) ve site derleme araçları |
| `deploy/` | Kurulum, nginx, systemd ve izleme yapılandırmaları (referans) |

## Derleme ve test

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Düğüm / madenci:

```bash
./fkmd -net mainnet -data ./veri \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <fkm1… adresi>
```

Konsensüs kuralları [`docs/whitepaper.tr.md`](whitepaper.tr.md) içindedir. Konsensüs koduna dokunan her değişiklik test vektörü ister ve sert çatal usulüyle yapılır.

## Güvenlik

Zafiyet bildirimi için [security.txt](https://fikrimdir.com/.well-known/security.txt) ya da `iletisim@fikrimdir.com`. Lütfen önce özel bildirin.

## Lisans

MIT — bkz. [LICENSE](../LICENSE).

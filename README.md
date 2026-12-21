# fikrimdir

**fikrimdir.com**: fikirlerin (yazı, ses, görüntü) bir zincire yazıldığı, sahibinin anahtarında durduğu ve el değiştirebildiği, izinsiz (permissionless) bir kayıt defteri. Ağın adı **fikir**'dir. Ağda iki coin vardır: **telif** (sembol `TELIF`; eser fikirlerin serbest dolaşan birimi, ücret ve ödeme) ve **patent** (sembol `PATENT`; buluş türü fikirlerin başvuru harcı birimi). İkisinin de arzı sınırsızdır (kuyruk emisyonu: ödül yarılanır, telifte 100, patentte 10 coin/blokta sabitlenir). Kurucu payı genesis'te sabit miktarda kilitlidir (telif 1,05 milyar, patent 105 milyon; başlangıç arzının ≈ %5'i, arz büyüdükçe oranı düşer). Yazar takma adı **Fuli**.

Sistem **kayıtlı sahiplik ve zaman kaydı** üretir; yasal koruma, telif veya patent iddiası taşımaz.

## Bir fikir nedir?
Bir A4 metin (≤10 KiB) + isteğe bağlı ≈1 dk ses (≤1 MiB) + isteğe bağlı görsel ya da ≈1 dk 1080p klip (≤12 MiB), en çok 16 başka fikre başvuru (`refs`: film, dizi, derleme). PRIVATE (şifreli, varsayılan) ya da PUBLIC. Her fikrin zincirde tutulan bir sayacı vardır (devir/güncelleme/açma ile +1).

## Depo
| Dizin | İçerik |
|---|---|
| `chain/` | Go: zincir (`fkmd` düğümü, `fkm` CLI cüzdanı, `fkmwasm` tarayıcı cüzdanı) |
| `backend/` | FastAPI: `/api/v1` genel API, `/api/rpc/*` cüzdan geçidi, kanıt paketi |
| `frontend/` | Statik site: ana sayfa, gezgin, tarayıcı cüzdanı (WASM) |
| `docs/` | `whitepaper.tr.md` (protokol), `whitepaper-telif.tr.md`, `whitepaper-patent.tr.md` (formüller KaTeX ile, grafikler `docs/tools/charts.py` ile derlenir), `kurucu-fikir.tr.md` |
| `deploy/scale/V1.0/` | **`01_architecture.md`** (tek mimari belge; protokol spesifikasyonu §6), **`CLAUDE.md`** (çalışma kılavuzu, değişmezler, durum ve devam rehberi), node yapılandırması, scriptler |

## Nereden devam edilir?
1. `deploy/scale/V1.0/CLAUDE.md` → "Durum ve Devam Rehberi" (canlı durum, açık işler, komutlar).
2. `deploy/scale/V1.0/01_architecture.md` → ayrıntılı mimari, protokol, node rolleri, yedek, deploy.
3. Geliştirme lokalde yapılır, `git push`, node'larda `git pull`. Go testleri yalnız nodeD'de; backend: `pytest`, `ruff`.

## Ağa katılmak (dışarıdan)
Zincir izinsizdir: herkes bir düğüm çalıştırabilir. Halka açık seed'ler: `31.56.7.48:7717` (nodeDE) ve `62.105.221.41:7717` (nodeM).
```
fkmd -net mainnet -data ./veri -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717
# madencilik için ekle: -mine -miner <fkm1… ödül adresi>   (özel anahtar düğümde bulunmaz)
```
Cüzdan: `fkm new` (24 kelime; ekrana yazılır, kimseyle paylaşmayın) ve tarayıcıda `wallet.html`. Fikir yazmak ücret istemez (küçük iş kanıtı yeter; 64 KiB üstü işlem ücret öder).

## Altyapı (özet)
nodeDE (site, API, seed1) · node102 (seed2, arşiv, yedek) · nodeD (madenci, tek çekirdek) · **nodeM (dış madenci + seed3, WG'ye tek yönlü bağlı)** · nodeMonitor (izleme + Telegram bildirimi `fikrimdir-agent`) · node2 (offsite yedek). Ayrıntı: `deploy/scale/V1.0/01_architecture.md`.

Secret'lar (cüzdan, restic parolaları) repoda yoktur; yerelde `deploy/scale/V1.0/secrets.env` (git'e girmez).

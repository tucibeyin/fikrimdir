# fikrimdir.com — Sistem Mimarisi (V1.0 · taslak)

**Durum:** Tasarım kararları verildi (WG peer'i, node2 için append-only rest-server, fikir başına 1 görsel). Repo şablonları ve scriptler hazır, **canlıda henüz uygulanmadı**. Bu doküman hedef mimariyi ve 2026-12-18'de nodeDE, node102 ve node2 üzerinde salt okunur SSH ile doğrulanmış mevcut durumu birlikte anlatır.
**İşaretler:** ✅ doğrulanmış mevcut durum · 🔲 planlanan (henüz canlıda yok) · ❓ onay bekleyen karar

---

## 1. Amaç ve Kapsam

fikrimdir, kullanıcıların fikirlerini paylaştığı ve fikirlerin **blockchain ile zaman damgalı** saklandığı bir platformdur.

- Kullanıcı fikrini (**metin ve bir görsel**) cüzdanıyla imzalayıp zincire yazar; her şey işlemin içindedir, biz ayrıca medya barındırmayız ve medya URL'si tutmayız.
- Tek istisna: **fikir başına bir adet** Full HD görsel biz saklarız (bkz. §7).
- Fikir metni ve görselin SHA-256 hash'i, sıfırdan yazılmış **özel bir zincire** eklenir. Zincirin başı dış dünyaya (OpenTimestamps ve RFC 3161) çıpalanır (bkz. §6).
- Sistem **varlık ve zaman kanıtı** üretir. Yasal patent tescili değildir. Site ve arayüz metinleri bu ayrımı bozacak şekilde yazılmamalıdır.

**Kapsam dışı:** Medya barındırma, video ve ses işleme, madencilik veya token ekonomisi, herkese açık çok düğümlü konsensüs.

---

## 2. Node Envanteri

| Node | WG IP | Public IP | Sağlayıcı | Donanım | fikrimdir'deki rolü |
|------|-------|-----------|-----------|---------|---------------------|
| **nodeDE** | 10.10.0.21 | 31.56.7.48 | Almanya | 3 vCPU, 3.8 GB RAM, 59 GB disk | Ön yüz ve uygulama (Cloudflare'ın baktığı tek origin) |
| **node102** | 10.10.0.102 | 195.206.234.5 | DELUXHOST NL | 2 vCPU, 2.9 GB RAM, 1 TB HDD (`/mnt/data`) | `fkmd` seed2 (zincirin tam kopyası), tier-1 yedek (ortak altyapı) |
| **node2** | 10.10.0.2 | 135.125.223.43 | OVH Saarbrücken | 8 çekirdek, 31 GB RAM, 2×3.6 TB HDD RAID-1 | Tier-2 offsite yedek (teqlif'in prod node'u, paylaşımlı) |
| **nodeD** | 10.10.0.104 ✅ | 5.181.177.32 | nodeDE/node102 ile aynı sağlayıcı (DELUXHOST) | 3 vCPU Xeon Gold 6122, 4 GB RAM + 2 GB swap, 59 GB NVMe, Debian 13, KVM | **Eski madenci (2027-01-02 kapatıldı ve temizlendi — DeluxHost PoW yasağı).** `fkmd` servisi, `/usr/local/bin/fkmd`, `/etc/fikrimdir` ve `/project/fikrimdir` kaldırıldı; yalnız Go derleme ortamı ve ortak servisler (`nginx`, `crowdsec`, `node_exporter`) durur. |
| nodeMonitor | 10.10.0.99 | 94.16.105.135 | Netcup | — | Prometheus, Loki, Uptime Kuma |
| **node5** ✅ | 10.10.0.5 (teqlif mesh; fikrimdir WG'ye bağlı değil) | 45.146.252.165 | — | 4 vCPU, 8 GB RAM, 50 GB disk; **teqlif ile paylaşımlı** | **Bağımsız halka açık düğüm + madenci (seed).** `fkmd -mine -miner <node5 ödül adresi> -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717`, `CPUQuota=100%` (4 vCPU'nun 1'i, kullanıcı kararı), `MemoryMax=1G`; veri `/project/fikrimdir/data`; ödül cüzdanı `FKM_NODE5_*`. Yalnız eklemeli değişiklik (kendi unit'i, tek ufw kuralı 7717/tcp). Kurulum `node5/node5_fkmd.sh`. |
| **node6** ✅ | 10.10.0.6 (teqlif mesh; fikrimdir WG'ye bağlı değil) | 5.249.165.10 | — | 4 vCPU, 4 GB RAM, 50 GB disk; **teqlif ile paylaşımlı** | **Bağımsız halka açık düğüm + madenci (üçüncü halka açık seed).** `fkmd -mine -miner <node6 ödül adresi> -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717`, `CPUQuota=100%` (4 vCPU'nun 1'i, kullanıcı kararı; ödül cüzdanı `FKM_NODE6_*` ayrı), `MemoryMax=1G`; veri `/project/fikrimdir/data`; yalnız eklemeli değişiklik (kendi unit'i, tek ufw kuralı 7717/tcp). Kurulum `node6/node6_fkmd.sh`. |
| **nodeM** ✅ | 10.10.0.110 (WG spoke, yalnız nodeMonitor peer'i) | 62.105.221.41 | DELUXHOST | 3 vCPU Xeon Gold 6122, 1 GB RAM + 3 GB swap (toplam 4 GB bellek), 20 GB disk, Debian 13, KVM | **İkinci halka açık pasif seed (2027-01-02 madencilik kapatıldı — DeluxHost PoW yasağı).** `fkmd -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717` (`-mine` kapalı), `MemoryMax=600M`. Güvenlik nodeDE kalıbı; **nodeMonitor nodeM'e erişir, nodeM nodeMonitor'e erişemez** (§18.4). Kod `/www/fikrimdir`, veri `/fikrimdir/{data,config,logs}`. Ayrıntı §6.10 ve §18.4. |
| 2gAI | — | — | — | — | WG üzerinden node'lara erişen yönetim ajanı |

**Paylaşım gerçeği (✅):**
- nodeDE 7 projeyi barındırır (nazar, vetaris, yonned, mottosoft, tucibeyin, asiridusuksorgu ve fikrimdir). PG 17, Redis 8 ve nginx ortaktır.
- node102 nodeDE'nin tüm projelerinin tier-1 offsite deposudur.
- node2 teqlif'in prod node'udur (mail, PG standby, Redis DR, teqlif yedekleri). `/project/2g/backups/` altında 2gai, 2gvault ve thevetaris yedekleri durur.
- node101 **teqlif'e aittir** ve fikrimdir ile ilgisi yoktur.

**WG topolojisi (✅, 2026-12-18 ölçümü):** Aynı `10.10.0.0/24` içinde **iki ayrı alan** vardır: (1) teqlif'in tam mesh'i (node1–6, nodeData, nodeMonitor ve kısmi node101), (2) nodeMonitor'un merkezde olduğu yıldız (nodeDE, nodeEU, nodeUSA, nodeAMS, node102, node103; her biri yalnızca nodeMonitor ile eşli). nodeDE ↔ node102 arasında tünel yoktur. Ayrıntı ve tek mesh değerlendirmesi §18'dedir. nodeDE'den node102'ye mevcut yedek yolu kısıtlı bir SSH tünelidir (§8).

---

## 3. Trafik ve Veri Akışı

```
Kullanıcı ──HTTPS──▶ Cloudflare ──▶ nodeDE :443 (nginx)
                                      │  statik web  (/var/www/fikrimdir.com/frontend)
                                      │  /api/*  ──▶ 127.0.0.1:8210  FastAPI (backend/, durumsuz) ──▶ fkmd RPC 127.0.0.1:7718
                                      │
                                      ├── PostgreSQL 17   db=fikrimdir  role=fikrimdir     (127.0.0.1)
                                      ├── Redis (özel)    unix socket   ACL user=fikrimdir
                                      ├── fkmd (zincir node'u, seed1, :7717 herkese açık, RPC localhost) — §6
                                      └── çıpa işi (OpenTimestamps, 36 blokta bir)
                                               │ ✅ WG: 10.10.0.21 ⇄ 10.10.0.102 doğrudan peer; her ikisi de WG ile node2'ye
                                               ▼
                                      node102  fkmd seed2 (WG IP'sinde), zincirin tam kopyası (§6.10)
                                               tier-1 restic (append-only, mevcut)
                                               │ günlük restic (WG, rest-server 10.10.0.2:8200, append-only)
                                               ▼
                                      node2    /project/2g/backups/fikrimdir-restic   (RAID-1, tier-2)
```

Kural: **node102 ve node2 internete açık servis çalıştırmaz.** Kullanıcıya her şey nodeDE üzerinden gider. Zincirdeki içerik değişmez olduğundan API yanıtları kısa süre cache'lenebilir.

---

## 4. Kimlik ve İsimlendirme Kuralı

**İşletim sistemi düzeyinde her şey `tucibeyin` kullanıcısıyla** çalışır ve yönetilir. **Yazılım düzeyinde (PG, Redis, uygulama) kimlik `fikrimdir`'dir.**

| Bileşen | İsim | Not |
|---|---|---|
| OS kullanıcısı | `tucibeyin` | systemd `User=tucibeyin`. nodeDE'deki diğer servislerle aynı kalıp |
| PostgreSQL rolü | `fikrimdir` | LOGIN, superuser değil, createdb yok. `scram-sha-256`, sadece 127.0.0.1 |
| PostgreSQL veritabanı | `fikrimdir` | Sahibi `fikrimdir`. `PUBLIC`'ten CONNECT kaldırılır. Pool küçük tutulur (`max_connections=100` ortak) |
| Redis | özel örnek `redis-fikrimdir` | Unix socket (`port 0`), `default` kullanıcı kapalı, ACL kullanıcısı `fikrimdir` |
| nginx | `sites-available/fikrimdir.com` | Mevcut, certbot yönetiminde |
| systemd | `fikrimdir-api`, `fkmd` (zincir node'u, §6), `redis-fikrimdir` | `fikrimdir-api` ✅ (§19), `fkmd` ✅. `worker`, `ledger` ve `witness` kullanılmaz, unit dosyaları kaldırıldı |
| Uygulama dizini | `/var/www/fikrimdir.com` | Git checkout, `backend/` altında kod, `venv/` |
| Secret dizini | `/etc/fikrimdir/` (`tucibeyin:tucibeyin`, 700) | `fikrimdir.env` (systemd `EnvironmentFile`), `*.pass`, `redis.acl`. Git'e girmez, webroot'ta secret tutulmaz |
| Zincir imza anahtarı | **Yok.** İzinsiz ağda yazıcı anahtarı yoktur; kullanıcılar kendi Ed25519 anahtarlarıyla imzalar (§6.7). `ledger_ed25519` ve `witness_ed25519` dosyaları eski tasarımdan kalmadır, kullanılmaz | Repoda asla yer almaz |

**Neden özel Redis?** nodeDE'deki ortak Redis'te `default` kullanıcı parolasızdır ve yonned bunu kullanıyor. Ona ACL koymak diğer projeyi bozar. Küçük bir özel örnek (≈64 MB) hem gerçek bir `fikrimdir` kullanıcısı verir hem de izolasyon sağlar.

**Güvenlik notu:** `tucibeyin` şifresiz sudo yetkilidir (`/etc/sudoers.d/90-nopasswd`). Bu yüzden fikrimdir servisleri `NoNewPrivileges=true`, `ProtectSystem=strict`, `ProtectHome=true`, `PrivateTmp=true` ve açık `ReadWritePaths` ile çalıştırılır. Böylece servis içinde bir açık çıksa bile sudo ile yükselme yolu kapanır.

---

## 5. nodeDE (Ön Yüz ve Uygulama)

**Mevcut (✅):** nginx 1.26 (Cloudflare real-ip yapılandırılmış), PG 17.12 (`wal_level=replica`, sadece localhost), Redis 8.0.2 (ortak, 256 MB, localhost), Python 3.13.5, crowdsec (nginx, sshd, pgsql koleksiyonları), `fikrimdir-restart` (şimdilik statik GitOps). Boş portlardan `127.0.0.1:8210` fikrimdir API'sine ayrılmıştır. 8000, 8014, 8080, 8801, 6060, 6092 ve 9080 doludur.

**Kaynak bütçesi (🔲):** nodeDE ortak ve yaklaşık 2.7 GB RAM boştur. crowdsec tek başına ~360 MB kullanır.

| Servis | `MemoryMax` |
|---|---|
| fikrimdir-api (1 worker) | 300 MB |
| fkmd | 300 MB |
| redis-fikrimdir | 96 MB |

**nginx (✅):** Kök `frontend/` klasörüdür, `/api/` 127.0.0.1:8210'a proxy edilir (`limit_req`, gövde sınırı; bkz. §19). Cloudflare dışı IP'lerden gelen 80/443 trafiği ufw ile kapatılır. Gerçek origin IP'sinin açık kalması Cloudflare korumasını atlatır.

**Deploy (✅ 2026-12-19):** `git push` → nodeDE'de `fikrimdir-restart` (git işlemleri `2gai` anahtarıyla). `fikrimdir-restart` mevcut commit'i kaydeder, `fetch` + `reset --hard origin/main` yapar, venv'i günceller, varsa Alembic migration'ı çalıştırır, `fikrimdir-api`'yi yeniden başlatır, `/api/health` ile doğrular, başarısızlıkta önceki commit'e **otomatik geri alır**, sonra `nginx -t` ve reload yapar. İlk kurulum `scripts/setup_api_nodeDE.sh` iledir.

---

## 6. Zincir Protokolü (fikrimdir zinciri, v2)

**Vizyon:** Patent ile fikri buluşturan, BTC'ye benzeyen bir yapı. **telif**, zincirin yerel coinidir (madenci ödülü ve ücret birimi, piyasada değerini kendisi bulur). **Fikir** (A4 metin + ≈1 dk ses + ≈1 dk 1080p görüntü; ayrıca başka fikirlere `refs` ile bağlanabilir: film, dizi, derleme) bir telif çıktısının üzerinde taşınan "değerli kağıt"tır (Bitcoin Ordinals'ın yerel zincirdeki karşılığı): fikir, onu taşıyan çıktıyla birlikte el değiştirir. Zaman damgalı **öncelik kaydı** zincirde herkesçe doğrulanır; içeriğin gizli mi açık mı olacağına sahibi karar verir.

**Karar:** Zincir izinsiz (permissionless), dağınık, PoW tabanlı, **UTXO modelli** bir defterdir. fikrimdir.com bu ağın ilk node'u, ilk madencisi, web cüzdanı ve gezginidir; ağın sahibi değildir. Kullanıcı isterse kendi bilgisayarında node, cüzdan ve madenci çalıştırır. Uygulama dili **Go** (tek çalıştırılabilir dosya), site tarafı FastAPI. Fork yerine sıfırdan yazıldı: güvenlik koddan değil hash gücünden gelir, fork bunu taşımaz ve veri yapımız (metin, private şifreleme, görsel) konsensüs katmanını zaten değiştirir.

**Dürüst sınırlar:**
- **Küçük ağda PoW zayıftır:** birkaç madenci varsa biri çoğunluğu alıp geçmişi yeniden yazabilir; telif değer kazandıkça çifte harcama riski gerçekleşir. Önlemler: 144 bloktan derin reorg reddi ve günlük **Bitcoin çıpası** (§6.9), alıcılar için 6+ onay beklemek. Çıpasız zincir tek başına güçlü zaman kanıtı sayılmaz.
- **Zaman:** blok zamanı madenci beyanıdır (BTC'deki gibi gevşek). Güçlü zaman kanıtı Bitcoin çıpasından gelir.
- **telif'nın değeri garanti değildir:** piyasa belirler. Kullanıcı coine değer yazmaz, protokol hiçbir beyana (USD dahil) güvenmez.
- **Gizlilik varsayılan, seçimli:** her fikir sürümü **PRIVATE** (şifreli, varsayılan) veya **PUBLIC** yazılır. PRIVATE'ta zincirde yalnızca şifreli veri, taahhüt ve sahibine sarılı anahtar vardır. Açık not isteğe bağlıdır. `REVEAL` ile kalıcı açıklanır.
- **Kalıcılık:** yazılan metin ve görsel zincirde kalıcıdır, kaldırma uygulanmaz. Ayrı blob deposu yoktur, görsel işlemin içindedir.
- **Fikir kıt değildir:** devirden sonra satıcı fikri bilmeye devam eder. Devredilen şey **zincirdeki kayıtlı hak ve öncelik tarihidir**; yasal patent, telif veya mülkiyet devri değildir ("zincirde kayıtlı sahip").

### 6.1 Parametreler (sürüm 2)

| Parametre | Değer |
|---|---|
| Ağ, magic | ağ adı **fikir** (5 bayt, kısaltmasız): mainnet `fikir`, testnet `ftest`. P2P çerçeve başlığında ve imza alan ayrımında kullanılır. Eski `FKMD`/`FKMT` kimlikleri 2026-12-21 genesis yenilemesiyle bırakıldı |
| P2P portu | TCP **7717** (node RPC: yalnızca `127.0.0.1:7718`) |
| Özet / imza | SHA-256 (alan ayrımlı etiketler) / Ed25519 (katı) |
| Blok PoW | **Argon2id** (t=1, m=16 MiB, p=1, tuz `fikrimdir-pow-v1`), CPU ve bellek dostu |
| Blok süresi / zorluk | 600 sn; 144 blokta bir, ×4/÷4 sınırlı; durma kuralı (v2, genesis'ten: 24×600 sn → o bloğa hedef 2× kolay, sonraki bloğa taşınmaz) |
| Başlangıç zorluğu | ≈ **63.000 hash/blok** (nodeD 3 vCPU ≈ 105 H/s); genesis'te sabitlenir, yeniden ayarlanır |
| Blok gövdesi | **16 MiB** (uyarlanabilir sınır önerisi: medyan×2, taban 16 MiB, tavan 128 MiB; henüz uygulanmadı) |
| telif | birim 10⁸ tane; blok ödülü **47.500 TELIF**, her **210.000** blokta yarılanma (ilk 9 dönemde blok ödülüyle çıkan ≈ 19,91 milyar; sonra **kuyruk ödülü 100 TELIF/blok sonsuza kadar**); **kurucu payı 1,05 milyar (≈ %5)** genesis'te dört kilitli çıktı (her biri 262,5 milyon; 52.500, 105.000, 157.500 ve 210.000. blokta harcanabilir; adres genesis özetine girer); **sabit arz sınırı yok** (kuyruk emisyonu; enflasyon sıfıra yaklaşır; tutar gösterimi sınırı `MaxMoney`≈ 92 milyar, ≈ 13.000 yıl) |
| patent | ikinci varlık (`asset=1`, sembol PATENT), birim 10⁸ tane; blok ödülü telifin 1/10'u (**4.750**, aynı yarılanma, kuyruk **10**/blok, sabit arz sınırı yok); her blokta coinbase iki çıktı (telif + patent); **kurucu payı 105 milyon**, aynı dört dilim; varlık korunumu varlık başına ayrı (telif ücreti yalnız telifle); fikir `class` alanı: buluş (`1`) her yeni fikirde `PatentFilingFee`=1 PATENT yakar (girdisiz serbest mint buluş olamaz), 20 yıllık süre işareti `PatentTermBlocks`=1.051.200 blok (yalnız işaret, yasal süre değil) |
| COINBASE olgunlaşma | **100 blok** |
| Metin | **≤ 10 KiB** düz UTF-8 (tam dolu A4, 8 pt monospace); PRIVATE'ta +72 bayt. Açık not ≤ 512 bayt |
| Görsel / klip | **≤ 12 MiB ham bayt** (PRIVATE'ta şifreli +40 dahil); zincir ne olduğuna bakmaz, çözmez. Cüzdan düzeyinde bu alan bir **görüntü** (WebP/JPEG/PNG/GIF) veya ≈1 dk'lık **WebM klip** (AV1/VP9 + Opus) taşır |
| Ses | isteğe bağlı, **≤ 1 MiB ham bayt** (≈1 dk kaliteli Opus; PRIVATE'ta +40 dahil); zincir biçime bakmaz. Cüzdan yalnız **Ogg/Opus** ve **WAV** kabul eder |
| Başvurular (`refs`) | NEW/UPDATE kaydında en çok **16** mevcut fikir kimliği; yinelenen, sıfır, kendine ve zincirde olmayan fikre başvuru geçersizdir (bir film/dizi, birçok fikrin bileşimi olabilir) |
| Zincir sayacı | Her fikirde `counter` (uint64): NEW'de 0; KEEP/REVEAL ile  konsensüs tarafından +1 (doyar). Kullanıcı yazamaz; görüntüleme/dinleme sayılmaz |
| İşlem sınırı | ≤ 12 MiB + 1 MiB + 96 KiB, ≤ 128 girdi, ≤ 64 çıktı, COINBASE mesajı ≤ 256 bayt |
| Spam kuralı | ≤ 64 KiB işlem: **Hashcash VEYA ücret** (boyuta göre 20–24 bit, ya da ücret ≥ 1 tane × bayt); **64 KiB üstü işlem yalnız ücretle** (hashcash yetmez). Küçük fikir telif'siz yazılabilir, ses/video bayta göre ücret öder |
| Onay | 1 = bloğa girdi, **6 = kesin** (devir ve ödeme için önerilen) |
| Reorg politikası | 144 bloktan derin reorg reddedilir (node politikası) |

### 6.2 İşlem biçimi

Tüm tamsayılar büyük-endian. `H(etiket, ...)` = `SHA-256(etiket || ...)`. Her çıktı **değer + sahip + isteğe bağlı fikir kaydı** taşır.

```
tx:
  version u8 = 4 | kind u8 (1 normal, 2 coinbase)
  [coinbase] height u32 | msg_len u16 | msg (≤256, UTF-8)
  n_in u16 | girdiler: (prev_txid 32, prev_idx u16)
  n_out u16 | çıktılar: value u64 | asset u8 (0=telif) | scheme u8 (0=Ed25519) | owner 32 | rec_kind u8 | kayıt
  nonce u64 (hashcash; ücret yeterliyse 0)
  imzalar: her girdi için 64 bayt (girdisiz serbest mint'te 0. çıktının sahibinden tek imza); coinbase'te yok

kayıt (rec_kind):
  0 yok
  1 NEW    : mode u8 | content_hash 32 | wrapped_key 104 | note_len u16 | content_len u32 | image_len u32 | audio_len u32 | n_refs u8 | refs 32×n | not‖içerik‖görsel‖ses
  2 KEEP   : fikir_id 32 | wrapped_key 104
  3 UPDATE : fikir_id 32 | mode u8 | content_hash 32 | wrapped_key 104 | note_len | content_len | image_len | audio_len | n_refs u8 | refs 32×n | not‖içerik‖görsel‖ses
  4 REVEAL : fikir_id 32 | note_len u16 | content_len u32 | not‖K(32)‖salt(32)‖metin

txid      = H("FKM-TX-1", gövde)                 # gövde: nonce ve imzalar hariç
work      = H("FKM-POW-1", txid || nonce)        # baştan `bits` bit sıfır (§6.1)
imza_i    = Ed25519(sahip_priv, H("FKM-SIG-2", ağ_magic || txid || nonce || i))   # ağ kimliği replay'i engeller
leaf      = H(0x00 || txid || nonce || imzalar)
fikir_id   = H("FKM-FIKIR-1", txid || çıktı_idx)   # NEW çıktısında türetilir, fikrin ömrü boyunca sabittir
```

**Fikir içeriği**

| Mod | `content` | `content_hash` | `wrapped_key` |
|---|---|---|---|
| **PUBLIC** | UTF-8 metin | `SHA-256(content)` | sıfır |
| **PRIVATE** | `nonce(24) \|\| XChaCha20-Poly1305(K, nonce, salt(32) \|\| metin, AAD="FKM-CT-1" \|\| content_hash)` | `H("FKM-COMMIT-1", salt \|\| metin)` | `sar(K, sahip)` |

`image` PUBLIC'te dosyanın kendisi, PRIVATE'ta `nonce(24) || AEAD(K_img, görsel)` (`K_img = HKDF(K, "FKM-IMG-1")`). `audio` de aynı biçimdedir: PUBLIC'te dosyanın kendisi, PRIVATE'ta `nonce(24) || AEAD(K_aud, ses)` (`K_aud = HKDF(K, "FKM-AUD-1")`; görsel ve ses ayrı anahtar alır). **Anahtar sarma** `sar(K, alıcı)`: Ed25519→X25519, tek kullanımlık `eph`, HKDF-SHA256 (`FKM-WRAP-1`), XChaCha20-Poly1305; 104 bayt. Açık not PRIVATE'ta da açıktır (alıcıya fikrin ne olduğunu içeriği açmadan göstermek için).

**Doğrulama kuralları**
1. **Girdiler:** her girdi var ve harcanmamış olmalı (çifte harcama = aynı çıktıyı iki kez harcama), COINBASE çıktıları 100 blok olgunlaşır, her girdi çıktının sahibi tarafından imzalanır. Aynı işlemde aynı girdi iki kez olamaz.
2. **Değer:** Σçıktı ≤ Σgirdi; fark **ücrettir** (madenciye). Değeri 0 olan çıktı yalnızca fikir taşıyorsa geçerlidir. Her değer ≤ 21 milyon telif.
3. **Spam:** hashcash yeterli **veya** ücret ≥ `MinFee(boyut)`.
4. **Fikir korunumu:** girdilerdeki her fikir tam bir çıktıda `KEEP`/`UPDATE`/`REVEAL` ile devam eder; bir fikir yok edilemez ve iki çıktıya bölünemez.
5. **NEW:** içerik zorunlu; PUBLIC'te `content_hash = SHA256(content)`, UTF-8, `wrapped_key` sıfır; PRIVATE'ta `content_len ≥ 113`, `wrapped_key` sıfır değil. Aynı `fikir_id` ikinci kez yaratılamaz (girdisiz işlemin tekrar oynatılmasını engeller).
6. **KEEP:** içerik değişmez. Sahip aynıysa `wrapped_key` sıfır; sahip değişiyorsa PRIVATE'ta alıcı için `wrapped_key` zorunlu, PUBLIC'te sıfır.
7. **UPDATE (blok `MainnetUpdateOffHeight`=1'den, yani genesis'ten sonra KAPALI; kullanıcı kararı 2026-12-21: "bir fikir bir kez yazılır, kalır"):** önceki bloklardaki UPDATE'ler geçerli kalır (sahip değişmez; yeni sürüm içeriği). 140 ve sonrasında UPDATE içeren işlem geçersizdir (`State.NoUpdateFrom`, `Params.UpdateOffHeight`; 0 = kapatma yok, yalnız testler). Düzeltme/genişletme için yeni fikir yazılır ve `refs` ile eskisine başvurulur.
8. **REVEAL:** yalnızca sahibin açıklanmamış PRIVATE fikri; düğüm `H("FKM-COMMIT-1", salt||metin) = content_hash` ve AEAD ile şifreli içeriğin `K` ile açıldığını doğrular. Başarılıysa `revealed` olur.
9. **Serbest mint:** girdisiz işlem tek çıktıdan (değer 0, NEW) oluşur, çıktının sahibi imzalar, hashcash zorunludur (ücret 0). telif'sı olmayan kullanıcının yolu budur.
10. **Atomik alışveriş:** bir işlem birden çok sahibin girdilerini birleştirebilir (satıcının fikir çıktısı + alıcının telif çıktıları); her sahip kendi girdisini imzalar. Ya tüm işlem geçer ya hiçbiri: fikir devri ve ödeme aynı anda gerçekleşir (cüzdan akışı §6.7).

**Dürüst sınır (PRIVATE):** düğümler şifreli içeriğin taahhütle eşleştiğini doğrulayamaz. Alıcı devirden sonra K'yı açıp taahhüdü kontrol eder; cüzdan satıştan önce bunu otomatik doğrular.

**Blok kuralı (COINBASE):** bloğun ilk işlemi COINBASE'tir (tek); tek çıktısı madenci adresine `Subsidy(height) + Σücret` değerindedir; `msg` madencinin kalıcı mesajıdır (BTC manşeti gibi). Genesis'te coinbase yoktur.

**Durum (UTXO):** `(txid,idx) → {değer, sahip, doğum yüksekliği, coinbase?, [fikir: id, mod, content_hash, içeriğin işlemi/yüksekliği, güncel wrapped_key, revealed]}` + `fikir_id → çıktı` ve `sahip → çıktılar` haritaları (hepsi çıktıdan türetilir). Reorg'da 144 blokluk geri alma günlüğü kullanılır.

### 6.3 Gövde / hash

Kaldırma uygulanmaz ve yapılmaz. `txid` gövdenin tamamını (içerik ve görsel dahil) bağlar; aktarıcı içeriği değiştiremez. İmzalar `txid`'e dahil değildir (SegWit mantığı: kimlik oynatılamaz).

### 6.4 Blok

```
header (92 bayt):
  version u32 = 1 | height u32 | prev_id 32 | merkle_root 32 | time u64 | bits u32 | nonce u64
block_id = SHA-256(header)
pow      = Argon2id(header, tuz="fikrimdir-pow-v1", t=1, m=16MiB, p=1) ≤ hedef(bits)
body:    işlem sayısı u32, işlemler (ilki COINBASE)
merkle   = RFC 6962/9162: yaprak = Tx.Leaf (0x00 önekli), düğüm H(0x01||sol||sağ); tek düğüm çoğaltılmaz
```

**Blok kuralları:** `height = parent.height+1`; `bits` zorluk kuralına uygun; PoW geçerli; `time > son 11 blok medyanı`, `time ≤ ağ saati + 2 saat`; gövde ≤ 2 MiB; COINBASE kuralı; tüm işlemler §6.2'ye göre sırayla uygulanabilir. **En iyi zincir:** en çok kümülatif iş.

### 6.5 Genesis

`version, height=0, prev_id=0, time, bits` + **mesaj** (UTF-8 ≤ 256 bayt) + **Bitcoin referansı** (yükseklik ve blok hash'i). `merkle_root = H("FKM-GEN-1", mesaj || btc_yüksekliği || btc_hash || kurucu_adresi)`; kurucu adresi, kurucu payının (1,05 milyar TELIF) sahibidir ve genesis durumunda dört kilitli çıktı yaratır. Olay içermez, PoW aranmaz. Mesaj ve Bitcoin referansı lansman günü belirlenir: 🔲 ✅ belirlendi (2026-12-19, v2): zaman 1797686716, Bitcoin 980800 (`…81946f9e07170e4be595c861e9ebcff4dd60c4690fde`), genesis kimliği `69b4282e…238e`, mesaj `chain/mainnet.go`'dadır. Bitcoin hash'i önceden bilinemeyeceği için zincirin o tarihten önce kurulmadığının kanıtıdır. (2026-12-19: ses alanı (sürüm 4) ve ardından v2 için, kimse kullanmadan genesis iki kez yenilendi; eski zincirler yalnız coinbase bloklarından ibaretti.)

### 6.6 Ağ (P2P)

- **Çerçeve:** `magic(4) | komut(12) | uzunluk u32 | sağlama(4: SHA-256 çift, ilk 4 bayt) | yük`. Düz TCP; içerik zaten herkese açıktır.
- **Komutlar:** `version`, `verack`, `ping`, `pong`, `getaddr`, `addr`, `inv`, `getdata`, `getblocks`, `tx`, `block`; **headers-first:** `sendhdrs` (destek bildirimi), `getheaders`, `headers`.
- **Headers-first eşitleme (2026-12-21):** iki eş de `sendhdrs` gönderdiyse eşitleme şöyle işler: (1) `getheaders` (en iyi *başlık* zincirinden locator) → en çok 500 başlık (92 B); her başlık kurallar, hedef (ASERT/retarget) ve Argon2id PoW ile doğrulanıp gövdesiz kaydedilir (`Chain.AddHeader`); (2) en çok işli başlık zincirinin eksik gövdeleri sırayla, pencere 16, her blok tek eşten (`inflight`) istenir (`Chain.MissingBodies`); (3) gövde ebeveyninden önce işlenmez (`ErrOrphan`), düşük işli çatallar için gövde istenmez. Bir eş `sendhdrs` göndermezse (eski sürüm) eski `getblocks` akışı kullanılır (uyumluluk testli). Yeni blok duyuruları (`inv`→`getdata`) aynen sürer. `syncLoop` takılan eşitlemeyi 15 sn'de bir canlandırır.
- **Keşif:** kodda sabit seed adları (`seed1.fikrimdir.com`, `seed2.fikrimdir.com`) ve `addr` söylentisi. Giden bağlantı 8, gelen en çok 64. **Halka açık seed'ler (mainnet, 2026-12-20):** `31.56.7.48:7717` (nodeDE), `62.105.221.41:7717` (nodeM) ve `5.249.165.10:7717` (node5); dışarıdan katılan düğüm `-seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717` ile bağlanır. node102 ve nodeD yalnız WG içinden bağlanır.
- **Savunma:** önce ucuz kontrol, sonra pahalı. İşlem için hashcash/ücret ve imza; blok için başlık ve Argon2id PoW (~50 ms) gövdeden önce. Geçersiz veri için ceza puanı ve yasaklama. Mesaj boyutu üst sınırları (blok ≤ 2 MiB + başlık, işlem ≤ ~1,1 MiB).
- **Mempool:** aynı çıktıyı harcayan ilk işlem tutulur; onaylanmamış çıktıyı harcayan işlem bir sonraki bloğa kadar kabul edilmez. 5000 işlem / 128 MiB sınırı, bayt başına ücrete göre sıralı (tam sayı karşılaştırma); doluysa yalnız daha yüksek ücretli yenisi için iki aşamalı tahliye; ücretsiz (yalnız hashcash'li) işlemler havuzun %10'u ile sınırlı.
- **Durum ve depo:** `bMain`/`bIDs` (ana zincir) asıl kaynaktır; `bContent` (REVEAL içerikleri) **türevdir**: açılışta sıfırlanır ve zincirin tekrar oynatılmasıyla birebir kurulur (çökme artığı ve yetim dal kalıntısı kalmaz); içeriksiz bloklar depoya yazmaz (hızlı açılış, açılış süresi günlüğe yazılır). Uç geçişi önce diske yazılır (`OnTip` hata verirse geri alınır). Yasaklı IP'ler ve eş adresleri `peers.json`'da kalıcıdır. Ağ kimliği artık küresel değil: `State.Magic` ve cüzdanın `Magic`'i. Kontrol noktaları: `fkmd -checkpoints` (§6.9). Reorg derinliği varsayılan 144, `fkmd -maxreorg N` ile operatör tarafından artırılabilir (uzun ağ bölünmesinden sonra birleşme için; bellek harcar).
- **Hafif istemci:** yalnızca başlıklar (92 bayt, günde ≈ 13 KB) ve işlem için Merkle yolu. fikrimdir.com API'sinden alınan veri bu yolla bağımsız doğrulanır.

### 6.7 Cüzdan

- **Anahtar:** Ed25519; **24 kelimelik BIP-39 kurtarma ifadesi**, SLIP-0010 türetme `m/7717'/0'/i'` (i = 0..19 taranır). Şifreleme için X25519 aynı anahtardan türetilir. İfade kaybolursa fikirler ve telif kurtarılamaz.
- **Adres:** Bech32m, ön ek `fkm` (kontrol toplamı dahil). **Anahtar dosyası:** parolayla Argon2id + XChaCha20-Poly1305.
- **Kurtarma zincirden:** fikrin güncel `wrapped_key`'i çıktıda durur, şifreli içerik zincirdedir. 24 kelimeyle node'a sorulup (`/owner/<adres>`) tüm bakiye ve fikirler bulunur; dosya kaybolsa bile hiçbir şey kaybolmaz.
- **İşlemler (`fkm`):** `mint` (ücret verilmezse girdisiz + hashcash, telif gerekmez; 64 KiB üstü için `-fee` zorunlu), `transfer` (fikir değeriyle birlikte gider), `reveal`, `pay`, `balance`, `list`, `show`. `-fee X` ücret koyar; ücret ≥ asgari ise hashcash çözülmez.
- **Atomik satış:** alıcı `swap-bid <fikir> <fiyat>` ile teklif üretir (kendi paralarını ve adresini koyar) → satıcı `swap-accept` ile işlemi kurar, kendi fikir girdisini imzalar (PRIVATE'ta anahtarı alıcıya sarar) → alıcı `swap-finish` ile işlemi kendi teklifine göre denetler (alıcı dışına fiyattan fazla ödeme yok, ücret teklifi aşmıyor, fikir alıcıya geliyor), kendi girdilerini imzalar ve yayar. Alıcı imzalamadan işlem geçerli olmaz; satıcı da ödenmeden fikri vermiş olmaz.
- **Sınırlar:** cüzdan metni ≤ 10 KiB, görsel/klibi ≤ 12 MiB, sesi ≤ 1 MiB kontrol eder ve 1080p WebP/AV1 önerir (sıkıştırma kullanıcının aracıyla, örn. `cwebp`). Bayraklar komuttan sonra, konumsal argümanlardan önce yazılır.

### 6.8 Görsel, klip ve ses

Görsel **zincirdedir** (işlemin içinde, kayıt payload'ında); ayrı blob deposu yoktur. Konsensüs yalnızca uzunluğa bakar (görsel/klip ≤ 12 MiB, ses ≤ 1 MiB), çözmez (decoder saldırı yüzeyi yok). PRIVATE'ta ortam `K`'dan türetilen anahtarlarla şifrelenir; REVEAL sonrası herkes çözebilir. Biçim cüzdan/site politikasıdır: görsel alanı WebP/JPEG/PNG/GIF veya WebM (MP4/H.264 lisans nedeniyle yok; SVG ve betik taşıyan biçimler reddedilir); ses Ogg/Opus veya WAV. Tarayıcı klibi ve sesi otomatik oynatmaz. **Sığma:** tipik bir tam fikir ≈ 12 MB (AV1 1080p ≈ 1,5 Mbps ≈ 11 MB + ses ≈ 0,6 MB), 16 MiB bloğa en çok 1 sığar. **Depolama:** en kötü durum ≈ 840 GB/yıl (günde ≈ 2,3 GB); transferler (KEEP) ≈ 300 bayt olduğundan ucuzdur; büyümeyi bayta göre ücret sınırlar.

### 6.9 Bitcoin çıpası (güvenlik katmanı, uygulama: §19)

Her **36 blokta** bir (≈ 6 saatte bir) çıpalama işi `block_id`'yi **OpenTimestamps**'e gönderir. Kanıt (`.ots`) önce bekleyen, sonra Bitcoin'e sabitlenmiş olur ve `/anchors/<height>.ots` olarak yayımlanır, cüzdan paketlerine girer. Node'lar **kontrol noktası** uygular (✅, `chain/checkpoint.go`; `fkmd -checkpoints <dosya>`): dosyadaki `yükseklik blokKimliği` satırlarıyla çelişen blok/başlık `ErrCheckpoint` ile reddedilir ve kontrol noktasını geri alacak reorg (çatal yüksekliği noktanın altında) yapılmaz; daha ağır olsa bile. Konsensüs değil node politikasıdır. Dosyayı nodeDE'deki çıpa işi üretir (`CHECKPOINT_FILE`, varsayılan `/var/lib/fikrimdir/checkpoints.txt`): **yalnız Bitcoin'de onaylanmış (`confirmed`)** çıpalar, uçtan en az `CHECKPOINT_DEPTH`=100 blok geride ve çıpadaki kimliği şu anki en iyi zincirdeki bloğa EŞİT olanlar yazılır (damgalama sonrası reorg ile değişen blok noktaya girmez); dosya atomik yazılır. Dosya `GET /api/v1/anchors/checkpoints` ile de yayımlanır; nodeDE dışındaki düğümler `fkmd -checkpoints <veri dizini>/checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints` ile kaynağı **10 dakikada bir kendileri çeker** (timer ve ssh anahtarı gerekmez): yalnız https, ≤64 KiB, biçim doğrulanır, tablo **yalnız büyüyebilir** (mevcut nokta kalkamaz/değişemez; kaynak ele geçse bile eski nokta silinmez) ve zincirle çelişen nokta reddedilir; sonuç yerel dosyaya atomik yazılır (yeniden başlatmada önbellek). fkmd dosyayı dakikada bir okur, zincirle çelişen dosyayı reddeder (açılışta çelişki hata verir). **Sertleştirme (dış analiz sonrası, 2026-12-21):** (1) dışarıdan çekilen tabloda yalnız kendi en iyi zincirimizdeki bir bloğa ve uçtan en az 6 blok geride olan YENİ noktalar uygulanır (`FilterNewCheckpoints`); gelecek/yeterince derin olmayanlar yok sayılır (yeni katılan düğüm eşitlendikçe kademeli alır, sahte gelecek noktası ağı kilitleyemez), bildiğimiz yükseklikte çelişen ya da mevcut noktayı değiştiren kaynak tümden reddedilir; (2) kaynak yalnız https (yönlendirme de https olmalı); (3) çıpa işi Bitcoin onayını takvim sunucusuna bırakmaz: kanıttaki merkle kökü, en az 2 bağımsız Esplora kaynağındaki (varsayılan 3 kaynaktan 2: mempool.space, blockstream.info, mempool.emzy.de; `BTC_HEADER_SOURCES`, `BTC_HEADER_QUORUM`) gerçek Bitcoin başlığıyla eşleşmedikçe çıpa `pending` kalır (tam güven için kendi Bitcoin düğümünüzle `ots verify`); (4) üretilen dosya yalnız büyür (yazılmış satır düşmez). Tablo imzası (çevrimdışı M-of-N) ve kendi bitcoind'den doğrulama sonraki adımdır. Bu, çıpalı geçmişin fiilen Bitcoin kadar sağlam olmasını sağlar; son çıpadan sonraki bloklar yine yalnız PoW ile korunur. Ek isteğe bağlı bağımsız zaman otoritesi: RFC 3161 TSA.

**Kanıt paketi (`fkm-bundle-1`, ✅):** bir fikir kaydının *kayıtlı sahiplik ve zaman kaydını* düğüme güvenmeden doğrulatan tek JSON dosyasıdır. İçerik: `chain` (`fkm-proof-1`: kaydı taşıyan ham işlem, bloktaki sırası/yaprak sayısı, RFC 6962 Merkle denetim yolu, işlem bloğundan çıpa bloğuna kadar 92 baytlık başlıklar) ve `anchor` (çıpa yüksekliği, blok kimliği, durum, Bitcoin yüksekliği, `.ots` base64; çıpa yoksa `null`). Doğrulama (`fkm verify-proof paket.json` veya tarayıcı cüzdanı `verifyBundle`, ağ gerekmez): (1) işlem fikri gerçekten taşıyor (NEW: kimlik türetilir; UPDATE/KEEP/REVEAL: kayıttaki kimlik), (2) Merkle yolu ilk başlığın köküne varıyor, (3) başlıklar ardışık, `prev` bağlı ve her biri Argon2id PoW'u kendi hedefine göre sağlıyor, (4) `.ots` dosyasının damgaladığı özet çıpa bloğunun kimliğine eşit. Bitcoin onayının kendisi `ots verify` ile (kendi Bitcoin düğümünüz) bağımsız doğrulanır; paket onay beklerken `pending` gelir ve sonra yeniden indirilir. **Sınır:** PoW başlığın beyan ettiği hedefe göre denetlenir; zorluk kurallarına uygunluğu Bitcoin'e bağlanan blok kimliği güvenceye alır. Üretim: RPC `/proof/<fikir>?height=B&to=H` (H−B ≤ 144) ve `GET /api/v1/fikirler/{id}/proof[?height=B]` (backend en yakın çıpayı seçer ve çıpa kimliğinin son başlıkla tutarlılığını denetler). `height` verilmezse güncel sürümün bloğu; ilk yazımın (`NEW`) önceliği için o bloğun yüksekliği verilir (cüzdan `list` çıktısı/gezgin).

### 6.10 fikrimdir.com altyapı rolleri

| Node | Rol |
|---|---|
| nodeDE | `fkmd` seed1 (herkese açık 7717, madencilik **kapalı**), site API, gezgin, web cüzdanı. RPC yalnızca localhost. |
| node102 | `fkmd` seed2 (madencilik **kapalı**), WG IP'sinde dinler, zincir arşivi |
| node2 | Zincir veri dizininin restic yedeği (mevcut B' kanalı) |
| **nodeD** (3 vCPU, 4 GB RAM + 2 GB swap, 59 GB NVMe) | **Tek madenci (compute slave).** `fkmd -mine -miner <fkm1… ödül adresi>` (özel anahtar nodeD'de değildir, ödül adresi ayrı bir cüzdandadır). 7717'yi dinlemez, seed'lere WG üzerinden (`10.10.0.21:7717`, `10.10.0.102:7717`) giden bağlantı kurar. Anahtar, cüzdan ve secret tutmaz. Düşerse blok üretilmez, durma kuralı zorluğu kolaylaştırır ve seed'lerden biri geçici olarak madenciliğe alınabilir. |
| **nodeM** (3 vCPU, ≈1 GB RAM + 3 GB swap, 20 GB disk; **WG dışı sağlayıcı**) | **İkinci madenci ve ikinci halka açık seed.** `fkmd -mine -miner <nodeM ödül adresi> -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717` (halka açık tek port 7717/tcp + ssh anahtarlı 22). `CPUQuota=200%` (3 vCPU'nun 2'si; üçüncü çekirdek sisteme ve sağlayıcının dikkatini çekmemek için boş), `Nice=10`, `MemoryMax=600M` (madenci ≈120 MB kullanır; Argon2id 16 MiB/iş parçacığı sabit olduğu için RAM artışı hash hızını artırmaz). Ödül adresi nodeM'e özel ayrı cüzdandır (`FKM_NODEM_*`). Düşerse nodeD ve seed'ler zinciri sürdürür; nodeDE düşerse dışarıdan giriş nodeM'dedir. |

Eski tasarımın `ledger`, `witness`, `blob` bileşenleri ve anahtarları **kaldırıldı** (repodan ve canlıdan silindi: `ledger`/`witness` anahtarları, `blob_token`, node102'deki offsite parolaları, ufw 8211/8300 kuralları ve boş dizinler; 2026-12-19).

### 6.12 Güvenlik önlemleri ve hafiflik ilkesi

**İlke:** Yalnızca kanıtlanmış, ucuz önlemler. Ek indeks, ek veritabanı, ek ağaç yapısı yok. Her önlemin maliyeti sabit bayt veya sabit hesaptır, zincir büyüdükçe büyümez.

| Tehdit | Önlem (kaynak) | Maliyet |
|---|---|---|
| Ağlar arası imza tekrarı (replay) | İmza, ağ magic'ini kapsar (Ethereum EIP-155) | 4 bayt |
| İşlem kimliği oynatma (malleability) | `txid` imzayı içermez, Ed25519 katı doğrulama (Bitcoin SegWit mantığı) | 0 |
| Merkle çoğaltma ve yaprak/düğüm karışıklığı | RFC 6962: alan ayrımlı yaprak ve düğüm, tek düğüm çoğaltılmaz (CVE-2012-2459 dersi) | 0 |
| Şifreli içeriğin yolda değiştirilmesi | Payload işlem kimliğine dahildir (txid gövdeyi kapsar), AEAD'de `content_hash` AAD | 0 |
| Zaman damgası oyunları | Son 11 bloğun medyanı (MTP) ve +2 saat sınırı (Bitcoin) | 0 |
| Time-warp saldırısı | Pencere tam 144 blok (143 aralık) ve pencere başında zaman ≥ ebeveyn−600 sn (Bitcoin BIP-94) | 0 |
| Zorluk salınımı | Ayar ×4 / ÷4 ile sınırlı (Bitcoin), durma kuralı yalnızca kolaylaştırır ve genesis hedefini aşamaz; **v2 (blok `MainnetStallFixHeight`=85 ve sonrası):** aralık 24×600 sn (> `MaxFutureSeconds` 2 sa; madenci zaman damgasıyla kolaylaştıramaz) ve kolaylaşma yalnız o bloğa uygulanır, taban hedef (`cnode.base`) çocuğa taşınır (kademeli zorluk düşürme saldırısı kapalı). Önceki bloklar v1 kuralıyla doğrulanır (geçmiş geçerli kalır). Tüm düğümler 85'ten önce güncellenmelidir | 0 |
| Zorluk ve spam sertleştirmesi (`MainnetHardenHeight`=2; yeni genesis'ten beri baştan) | **Blok 2'den itibaren:** (1) zorluk her blokta **ASERT** (`Params.AsertBits`, yarım ömür `ASERTHalfLife`=14400 sn (4 saat; MaxFutureSeconds 2 sa ile birlikte zaman damgası kaldıracı ≤ √2), çıpa = 399. blok; tamsayı/sabit nokta, 144'lük pencere, ×4 sınırı ve durma kuralı kalkar); (2) blokta ücret ödemeyen (yalnız hashcash'li) işlem ≤ `MaxFreeTxsPerBlock`=32 (aday blok da uyar); (3) çıktı ve COINBASE sahibi `ValidOwnerKey`: kanonik, eğri üzerinde, küçük mertebesiz Ed25519 anahtarı. Önceki bloklar eski kurallarla geçerli kalır. Tüm düğümler 400'den ÖNCE güncellenmelidir. Node tarafı (çatalsız): mempool'da ücrete göre iki aşamalı tahliye (reddedilen işlem hiçbir şey silmez) ve ücretsiz kota (havuzun %10'u), Argon2id doğrulaması semaforla sınırlı (en çok max(2,CPU) eşzamanlı), `getdata` yolda-blok takibi, PoW doğrulaması kilit dışında, madenci nonce başlangıcı rastgele, disk yazılamazsa uç geçişi geri alınır (`OnTip` hata döner), adres defteri tried/fresh + `peers.json`, giden bağlantıda /16 çeşitliliği | 0 |
| Ücretsiz işlem yığılması (kota dolu spam; dördüncü sert çatal `MainnetAdaptiveHeight`=300) | **Blok 300'den itibaren:** ücret yerine hashcash ile giren işlem, son `AdaptiveWindow`=144 bloktaki ücretsiz işlem toplamı S'ye göre `TxBits(boyut) + WorkExtra(S)` bit ister. `WorkExtra(S)` = 0 (S ≤ 1152, yani blok başına ortalama 8) ya da `ceil((S−1152)/288)`, en çok 12 (kota dolu pencere: 32·144=4608 → +12 bit, küçük işlemde ≈2³² özet ≈ birkaç CPU dakikası). Ücret ≥ `MinFee` ödeyen işlem ve buluş kaydı (1 PATENT yakar) etkilenmez, ek bit yalnız ücretsiz yola uygulanır; taban hashcash'i sağlayıp ek biti sağlamayan işlem `ErrAdaptiveWork` ile reddedilir ve bu ret eşe ceza yazdırmaz (`benignReject`: basamak geçişinde bloğu geç alan dürüst eş banlanmaz); cüzdan düğümün bildirdiği ek biti `[0, 12]` aralığına sıkıştırır (1 KiB için ≈0,00001 TELIF), yani yoğunlukta bile yazmanın ucuz yolu hep açıktır. Ek bit ebeveyn zincirinden hesaplanır (`cnode.freeTxs`; yeniden başlatmada oynatma aynı sonucu verir), blok ve aday blok uyar, `CheckTx` bir sonraki blok için denetler; `/status` `free_bits_extra` verir, cüzdan bunu okuyup `MineExtra` ile kazar. Yük kalkınca ek bit kendiliğinden 0'a iner. Önceki bloklar eski kuralla geçerli kalır; tüm düğümler 300'den ÖNCE güncellenmelidir. İçerik filtresi yoktur (kasıtlı) | 0 |
| Başlık seliyle DoS | Önce ucuz kontroller (sürüm, yükseklik, zaman, bits, boyut, Merkle), pahalı Argon2id sonra (Bitcoin headers-first) | 0 |
| Derin yeniden yazma | Node politikası: 144 bloktan derin reorg reddedilir; Bitcoin'de onaylı çıpalı blok **kontrol noktası** (✅ `fkmd -checkpoints`; Zcash/Komodo dPoW fikri) | 0 |
| Politika dışı yan dallar | **Başlık aşamasında** reddedilir: `MaxReorg`'dan derin ya da kontrol noktasını geri alacak dal (`branchPolicyLocked`, `cnode.forkH`) hiç kaydedilmez; politika dışı çıkan dal geçersiz işaretlenir, gövdesi bellekten atılır; MaxReorg'dan çok eski yan dallar 32 blokta bir bellekten temizlenir; yeni kontrol noktası çelişen yan dalları geçersiz kılar | 0 |
| Taşma ve ücretsiz kota | Girdi/çıktı/ücret toplamları `bits.Add64` ile taşmaya karşı denetlenir; ödül (`Subsidy+ücret`) `MaxMoney`'yi aşamaz; çıktı toplamı sınırı varlık başınadır; **buluş kaydı (patent yakan işlem) ücretsiz (hashcash) kotasına sayılmaz** (`IsFreeTx`, blok ve mempool) | 0 |
| Spam | Boyutla artan hashcash (20–24 bit, ≤ 64 KiB) **veya** ücret ≥ 1 tane/bayt (Bitcoin asgari ücret mantığı); blok ≤ 16 MiB; 64 KiB üstü yalnız ücretle | 0 |
| Mempool ve P2P DoS | Mempool bellek/işlem üst sınırı, eş başına oran sınırı, ceza puanı, öksüz blok üst sınırı (100) (Bitcoin Core) | sabit |
| Eclipse / Sybil | En az 2 seed, farklı sağlayıcılar, /16 başına en çok 2 eş, 8 giden bağlantı (Bitcoin addrman'in hafif hâli) | sabit |
| Anahtar hırsızlığı | BIP-39 + SLIP-0010, Argon2id parolalı anahtar dosyası, özel anahtar sunucuya gitmez | 0 |
| Zayıf PoW (küçük ağ) | Günlük Bitcoin çıpası (§6.9), çıpalı blok kontrol noktası | günde 1 istek |

**Hafiflik (bilinçli tasarım):**
- **Durum:** UTXO tablosu + `fikir_id → çıktı` ve `sahip → çıktılar` indeksleri (bellekte; fikir içeriği ayrı, bbolt'ta). Tek dosyalı gömülü anahtar-değer deposu (bbolt) yeter.
- **Geri alma günlüğü:** yalnızca son 144 blok için tutulur, eskileri bırakılır. Reorg tüm zinciri baştan oynatmaz.
- **İndeks yok:** işlem ve adres indeksi yok, gezgin için gerekirse ayrı ve atılabilir bir önbellek (zincir düğümünün parçası değil).
- **Hafif istemci:** yalnızca başlıklar (92 bayt, günde ≈ 13 KB) ve Merkle yolu.
- **Blok sınırı 16 MiB**, işlem ≤ ~13,1 MiB; en kötü durum büyümesi ≈ 840 GB/yıl (her blok dolu, her işlem bayta göre ücret öder), gerçekçi kullanımda çok daha az. node102 `/mnt/data` (≈ 934 GB) ve node2 (≈ 3,4 TB) arşivi taşır.

**Ölçülen değerler (nodeD, Xeon Gold 6122 1,8 GHz, 1 çekirdek, Go 1.24, 2026-12-18):**
- Argon2id PoW (16 MiB): **≈ 28 ms/hash ≈ 35 hash/sn** (çekirdek başına).
- İşlem hashcash 20 bit: **≈ 0,9 sn**. 22 bit ≈ 3–4 sn.
- İlk zorluk: 3 vCPU ≈ 105 hash/sn × 600 sn ≈ **63.000 hash** → mainnet `GenesisBits = 2²⁵⁶/63000` (ölçüm: 2026-12-19; tek çekirdekle ≈ 38 H/s, bkz. nodeD kotası).
- Tüm testler (`go test -race`) nodeD'de geçti. Test vektörleri `chain/testdata/vectors.json`.

### 6.11 Uygulama planı (Go)

| Aşama | İçerik |
|---|---|
| 0 | Bu spesifikasyon, test vektörleri (işlem, blok, Merkle, PoW) |
| 1 | `chain/` Go kütüphanesi: serileştirme, doğrulama, durum tablosu, PoW, zorluk, reorg. Testnet |
| 2 | `fkmd` node: P2P, mempool, depolama (yerel dizin), RPC, madencilik |
| 3 | `fkm` cüzdan/madenci CLI; tarayıcı cüzdanı (WASM) |
| 4 | Site: gezgin, kanıt paketi indirme, FastAPI ile `fkmd` RPC entegrasyonu |
| 5 | Mainnet genesis (lansman günü), OTS çıpa işi, seed node'lar |

**Durum (2026-12-21, yeni genesis; telif):** Coin adı telif (sembol TELIF) olurken genesis yenilendi (kimlik `77de00a7…`, Bitcoin 981060; eski zincir ve çıpaları atıldı, kimse kullanmıyordu). Aşağıdaki 2026-12-19 anlatısı tarihsel olup kimlik/yükseklikler eskidir. **Önceki durum (2026-12-19, v2):** Zincir (`chain/`: çekirdek, `node` bbolt/mempool/P2P/madenci/RPC `127.0.0.1:7718`, `fkmd`, `fkm`, tarayıcı WASM cüzdanı) tamam; testler nodeD'de `go test ./... -race` ile geçer. **Mainnet v2 2026-12-19 13:25 UTC'de başladı:** genesis `chain/mainnet.go` (kimlik `69b4282e…238e`, Bitcoin 980800 [eski genesis, atıldı]), telif, 16 MiB blok, 12 MiB görsel/klip, 1 MiB ses, `refs`, zincir sayacı, kilitli kurucu payı. Önceki iki genesis (sürüm 4 ve v2 öncesi) kimse kullanmadan atıldı; eski veri her node'da `chain-mainnet-old-20261219*` altındadır. Roller: nodeDE ön yüz + API + seed1; node102 seed2 + arşiv veri (`/mnt/data/fikrimdir/chain`) + günlük node2 yedeği; nodeD madenci (`CPUQuota=100%`, `Nice=10`: tek çekirdek, **kalıcı karar**; blok süresi 5–35 dk dalgalanır); node2 offsite restic. İlk kayıt: **kurucu fikir** (PUBLIC, 4. blok; kimlik `6b6de156…dadc6`, metin `docs/kurucu-fikir.tr.md`). **Cüzdan istemcileri mainnet ağ kimliğiyle (`FKMD`) imza atar** (`wallet.UseMainnet()`; `FKM_NET=testnet` ile test ağı). **Açık/planlı:** uyarlanabilir blok sınırı (karar bekliyor; hard fork), nodeDE PG/Redis için gerçek bir kullanım (arama dizini vb.), gezginde sayaç ve fikir araması, whitepaper'ın ekonomi/kullanım senaryosu/saldırı bölümleri. **2026-12-20:** mainnet 35. blokta; **fikrimdir-agent** (Telegram bildirimi) nodeMonitor'de; **nodeM** dış madenci + ikinci halka açık seed (§6.10, §18.4); ilk harici hesap runik metinli bir PUBLIC fikir yazdı (blok 35) ve bildirim hattı gerçek olayla doğrulandı; `GET /api/v1/fikirler/{id}/text` (PUBLIC düz metin) ve ses/görsel adresleri tarayıcıda doğrudan oynar (CSP `media-src 'self'; img-src 'self'`); kurucu fikir sesli (UPDATE, sayaç 1). Kurucu fikrin takma adı **Fuli** olarak kalır (Fuli denemesi geri alındı; zincir sıfırlanmadı).

**Boyut (kaba):** işlem ≈ 100–200 B çerçeve + not + içerik + ortam. Metin ağırlıklı 10.000 fikir ≈ 3 GB; tam medyalı (≈12 MB) fikir başına 12 MB. Büyümeyi ücret ve 16 MiB blok sınırı kısıtlar.

---

## 7. Görsel Politikası

Görsel işlemin içindedir (§6.8), ayrı depo yoktur. Politika cüzdan/site katmanındadır, konsensüs değildir.

| Parametre | Değer |
|---|---|
| Hak | Fikir başına en çok 1 görsel |
| Zincir sınırı | Görsel/klip ≤ 12 MiB ham bayt, ses ≤ 1 MiB (PRIVATE'ta şifreleme payı dahil). Konsensüs ortamı çözmez |
| Önerilen biçim | 1080p WebP (JPEG/PNG de olur), tipik 100–400 KB. Dönüştürme istemcide |
| Gizlilik | EXIF silinmesi cüzdan/site tarafından önerilir; PRIVATE'ta görsel şifrelidir |
| Servis | Site, zincirden okunan baytı sunar (`/content/<id>`); ayrıca depo yoktur |

---

## 8. Yedekleme ve Felaket Kurtarma

### Mevcut durum (✅)
- **Tier-1 (node102):** `nodeDE-backup.timer` günde 4 kez (6 saatte bir) çalışır. Proje başına ayrı append-only restic repo'su, `/etc/nodeDE-backup/projects.conf` manifestinden okunur. Kanal: `noded-tunnel` kullanıcısıyla (kısıtlı) SSH tüneli → node102 `127.0.0.1:8000` rest-server. Bakım: node102'de her Pazar 04:30 UTC `forget --prune` (48s / 14 gün / 8 hafta / 6 ay) ve `check --read-data-subset=10%`. fikrimdir repo'su var ama **sadece statik dosyaları** içerir (`db_type=none`).
- **Tier-2 (node2):** thevetaris `/project/2g/backups/thevetaris-restic` altına restic over SFTP ile (port 2222) yedeklenir. **Kalıp:** `/project/2g/backups/<proje>-restic`.

### Tier-2 yedek (✅ canlıda, 2026-12-19)

| Veri | Tier-2 node2 | Not |
|---|---|---|
| Bitcoin çıpa kanıtları (`/var/lib/fikrimdir/anchors`, etiket `anchors`) | günlük, nodeDE'den (`fikrimdir-backup-tier2.timer`, 03:20 UTC) | başka yerden üretilemez, **asla silinmez** |
| Zincir veritabanı (`chain.db`, etiket `chain`) | günlük, nodeDE'den (tier-2 betiği içinde; kaynak `fikrimdir-chain-snapshot.sh`: fkmd RPC `/snapshot` tutarlı bbolt kopyası, düğüm durmaz) | **SINIRSIZ saklanır.** Zincir yalnız eklendiği için restic yinelenen parçaları tekrar saklamaz; `--skip-if-unchanged` ile değişmemişse yeni anlık görüntü üretilmez. İlk node102 kaynaklı anlık görüntüler (host `node102`) kalır, **node102'nin günlük `chain.db` işi 2026-12-20'de kaldırıldı** (nodeDE akışıyla yineleniyordu; node102 yalnız canlı seed olarak zincirin tam kopyasını tutar, `/mnt/data/fikrimdir/chain`) |
| Yapılandırma ve secret'lar (`/etc/fikrimdir`, etiket `config`) | günlük, aynı iş | restic şifreler; 14g/8h/12a/5y saklama |
| PostgreSQL | şimdilik yok | API PG kullanmıyor; kullanılmaya başlayınca `pg_dump` adımı `fikrimdir-backup-tier2.sh`'ye eklenir |

**node2 notu:** `restic-rest-server` 0.13 `apr1` htpasswd özetini kabul etmez ("Invalid htpasswd entry"), `{SHA}` kullanılır.

### Yedek sırası ve saklama politikası (✅ 2026-12-20, kullanıcı kararı)

**Sıra:** nodeDE (kaynak) → **tier-1 node102 HDD** (`/mnt/data/projects/fikrimdir`, proje bazlı append-only restic deposu) → **tier-2 node2 offsite** (`/project/2g/backups/fikrimdir-restic`, proje bazlı). nodeDE'de `fikrimdir-chain-snapshot.timer` (00/06/12/18:30 UTC) tutarlı `chain.db` kopyasını `/var/lib/fikrimdir/backup`'a alır; tier-1 (`nodeDE-backup.timer`, :45) `projects.conf`'taki **yalnız fikrimdir satırına** eklenen yollarla (`/var/lib/fikrimdir/anchors`, `/var/lib/fikrimdir/backup`) kodla birlikte node102 HDD'ye alır; tier-2 (03:20) aynı dosyaları node2'ye gönderir. Tier-1 ilk çalışmada 39,8 MiB'i okudu, depoya yalnız 558 KiB yeni veri yazdı (yinelenenler saklanmıyor).

| Etiket | Saklama | Neden |
|---|---|---|
| `anchors` | **sınırsız** | Bitcoin çıpa kanıtları başka yerden üretilemez |
| `chain` | **sınırsız** | Zincir append-only; restic yinelenen/değişmemiş parçaları saklamaz, anlık görüntüler `--skip-if-unchanged` ile yalnız değişince oluşur |
| `config` | 14 gün / 8 hafta / 12 ay / 5 yıl | küçük, restic şifreli secret'lar |
| `pg`, `redis` | **30 gün** (`--keep-within 30d`) | fikrimdir'de henüz kullanılmıyor; etiketler gelince politika hazır (tam yedek alınır, değişiklikler restic ile artımlı) |

Politikanın **tek yeri** `node2/systemd/fikrimdir-offsite-maint.service` (Pazar 05:15 UTC; `config`/`pg`/`redis` budanır, `anchors` ve `chain` asla, ardından `check --read-data-subset=5%`). node102'deki ortak tier-1 bakımı (48s/14g/8h/6a) tüm projeler için ortaktır, fikrimdir'e özel değiştirilmedi. Not: diğer projelerin PG/Redis yedeklerinin 30 gün sınırı bu ortak altyapıyı etkiler ve o projelerin kararıdır, bu yüzden dokunulmadı.

Doğrulandı: ilk yedek alındı, geri yükleme tatbikatı (`restore latest` → `fikrimdir.env` özdeş) geçti, nodeDE'den `restic forget` reddedildi (append-only), node2 bakımı (`check`) hatasız. `projects.conf`'taki `fikrimdir` satırı güncellendi ✅ (2026-12-20; yalnız o satır, yedek `projects.conf.bak.fikrimdir.<zaman>`).

**node2 kanalı: B' seçildi ✅ (karar verildi).** WG peer'leri kurulunca (§18) node2'de `restic-rest-server` **WG IP'sinde** dinler: `10.10.0.2:8200`, `--append-only`, htpasswd kullanıcısı `fikrimdir`, repo `/project/2g/backups/fikrimdir-restic` (mod 700, `tucibeyin` sahipli). Yeni SSH anahtarı ve tünel yoktur, teqlif prod'unun `tucibeyin` hesabına dokunulmaz. WG kaynağı doğrular ve şifreler. nodeDE ve node102 aynı repoya kendi `--host` ve etiketleriyle yazar.
- **node2 ufw:** blanket kural `[2] Anywhere on wg0 ALLOW 10.10.0.0/24` nedeniyle her yeni peer için sırayla `ufw insert 1 allow in on wg0 from <peer> to any port 8200 proto tcp` ve `ufw insert 2 deny in on wg0 from <peer>` eklenir (peer yalnızca 8200'e erişir, diğer servislere ulaşamaz). Bu kurallar `wg_mesh_sync.sh` içindedir.
- **Bakım:** prune ve check node2'de `tucibeyin` timer'ıyla yerelde yapılır, nodeDE ve node102'nin silme yetkisi yoktur. **Ödünleşim:** prune için restic parolasının bir kopyası node2'de (`/etc/fikrimdir-offsite/restic.pass`) durur, yani node2 yedeklerin içeriğini okuyabilir. node2 yönetici hesabınızın kontrolündedir. Hassasiyet arttığında ayrı bakım anahtarı (`restic key add`) kullanılabilir.
- **rest-server herkese açık değildir ama** teqlif peer'leri blanket kural nedeniyle 8200'e ulaşabilir. htpasswd kimlik doğrulaması ve append-only bunu telafi eder.

**Saklama:** `config` etiketi 14 gün günlük / 8 hafta / 12 ay / 5 yıl. `anchors` (Bitcoin çıpa kanıtları) **asla silinmez**.

**Felaket senaryoları:**

| Kayıp | Kurtarma | Tahmini RTO |
|---|---|---|
| nodeDE | Repo + `fkmd` ağdan senkronlanır (node102/nodeD/herkes) + node2'den `config` ve çıpa kanıtları | birkaç saat |
| node102 | `fkmd` yeniden kurulur ve ağdan senkronlanır (zincir kayıp değildir) | birkaç saat |
| nodeDE + node102 | node2 restic reposu (parola ayrıca saklanır) | yarım gün |
| nodeDE + node102 + node2 | Çıpalı zincir başlıkları dışarıda doğrulanabilir, içerik kaybolur | — |

---

## 9. Güvenlik Sınırları

1. node102 ve node2'ye kullanıcı trafiği hiç ulaşmaz. nodeDE tek giriş noktasıdır.
2. nodeDE'de 80/443 sadece Cloudflare aralıklarına açılır (origin koruması).
3. Kullanıcıdan gelen URL'yi çeken kod (henüz yok) **SSRF'e karşı kısıtlı olacaktır**: sadece http/https, özel ve WG aralıkları (`10.0.0.0/8`, `127.0.0.0/8`, `169.254.0.0/16` vb.) engelli, yönlendirme sınırı, boyut ve süre limiti.
4. Görsel dönüştürme istemcide yapılır (§6.8); API görseli çözmez ve dönüştürmez, yalnızca baytı tür imzasına göre `nosniff` ve `CSP: default-src 'none'` ile sunar.
5. Tüm secret'lar chmod 600, repoda yok. `.env` ve imza anahtarı yalnızca yedeğin restic şifrelemesiyle dışarı çıkar.
6. SSH key-only. Yeni anahtarlar `from=` ve `restrict` ile sınırlandırılır.
7. **Webroot:** nginx kökü yalnızca `/var/www/fikrimdir.com/frontend` klasörüdür. Repo bir git checkout'u olduğundan `backend/`, `chain/`, `deploy/`, `.git` ve `*.md` kökün dışında kalır, internetten okunamaz. Ek olarak nginx yalnızca bilinen yolları sunar (`/`, `/index.html`, `/favicon.svg`, `/robots.txt`, `/sitemap.xml`, `/assets/`, `/api/`), gerisi 404'tür (`nginx-fikrimdir.conf`). `fikrimdir-restart.sh` canlı nginx'te `fikrimdir-frontend-v1` işaretçisi yoksa dağıtımı reddeder.

8. **nodeM (dış VPS) sertleştirmesi (nodeDE kalıbı):** root ve parola ile ssh kapalı (`/etc/ssh/sshd_config.d/00-0-nodeM.conf`: `PermitRootLogin no`, `PasswordAuthentication no`, `AllowUsers tucibeyin 2gai`, root parolası kilitli); ufw varsayılan reddet, halka açık yalnız 22/tcp ve 7717/tcp; yerel crowdsec 1.8.3 (`sshd`, `linux` koleksiyonları, yerel LAPI `127.0.0.1:8080`) + nftables bouncer; LLMNR/mDNS kapalı. `tucibeyin` ve `2gai` şifresiz tam sudo (kullanıcı kararı).
9. **WG yön kuralı (nodeM):** nodeM nodeMonitor'e erişemez, nodeMonitor nodeM'e erişir (§18.4). Gerekçe: nodeM internete açık bir VPS'tir; ele geçirilirse nodeMonitor'ün blanket `10.10.0.0/24` ufw kuralı nodeMonitor servislerine erişim anlamına gelirdi.

---

## 10. İzleme

nodeMonitor mevcut kalıpla izler: node_exporter, promtail, Uptime Kuma (`https://fikrimdir.com`).

**fikrimdir-agent (✅ 2026-12-20, nodeMonitor):** zinciri DIŞARIDAN, genel API'den (`https://fikrimdir.com/api/v1`) 60 sn'de bir okuyup Telegram botuna (`@fikrimdir_bot`) bildirir. Bekçi izlediği makinede durmasın diye nodeMonitor'dedir (teqlif-agent kalıbı; ona dokunmaz). Bildirimler: blok 60 dk gelmezse erken uyarı, 3 saat gelmezse kritik uyarı ve düzelme; nodeDE ≤1 eşe 10 ölçüm bağlıysa uyarı; işlem 45 dk mempool'da kalırsa uyarı; Bitcoin çıpası 24 saattir onay beklerse uyarı; ana sayfa 2 ardışık denetimde açılmazsa uyarı (çıpa ve site 5 dk'da bir bakılır; eşikler `FKM_STALL_WARN_S`, `FKM_MEMPOOL_WAIT_S`, `FKM_ANCHOR_WAIT_S`, `FKM_SLOW_S` ortam değişkenleriyle); API erişilemez (3 ardışık hata); nodeDE eşsiz (5 ölçüm); yük. geri gitme; her zincire giren transfer; yeni fikir, güncelleme, devir, açma; ilk kez görünen adres ("yeni cüzdan" zincirde gözlenemez: cüzdan yerelde üretilir). Kaynak: `deploy/scale/V1.0/nodeMonitor/` (`agent.py` yalnız standart kütüphane, `fikrimdir-agent.service`, `install.sh`). Kurulu yer: `/opt/fikrimdir-agent/`, durum `/var/lib/fikrimdir-agent/state.json`, sır `/etc/fikrimdir-agent/env` (0640 root:fikrimdir-agent; `FKM_TG_BOT_TOKEN`, `FKM_TG_CHAT_ID`; repoda yok, yerelde `secrets.env`). nodeMonitor'de sudo parola ister: kurulum `install.sh` ile kullanıcı tarafından yapılır. **Ek alarmlar (2026-12-22):** ücretsiz işlem hashcash'i yükselirse (`free_bits_extra` ≥ 1, olası spam), ön yüz (`fikrimdir.com:443`) ve posta (`mail.fikrimdir.com:993`) TLS sertifikası bitişine 14 günden az kalırsa (otomatik yenileme çalışmamıştır), tier-2 yedek 36 saatten eskiyse (`/api/backup`; nodeDE tier-2 betiği başarıyla bitince `/var/lib/fikrimdir/backup-ok` dosyasına dokunur). Metrikler: `fikrimdir_free_bits_extra`, `fikrimdir_site_cert_days`, `fikrimdir_mail_cert_days`, `fikrimdir_backup_age_seconds`. Yeniden kurulum: dosyaları `~/fikrimdir-agent-install/` içine kopyala + `env` ekle, `sudo bash install.sh`.

**Proje başına ayrı izleme yığını (✅ 2026-12-20):** nodeMonitor birden çok projeyi izler; projeler birbirine KARIŞMAZ. Kural: her projenin kendi Prometheus + Alertmanager + Telegram botu vardır (teqlif: `teqlif-prometheus` `10.10.0.99:9090`, `teqlif-alertmanager`; yapılandırma teqlif reposunda). fikrimdir bu kalıba uyar ve teqlif yığınlarına DOKUNMAZ (include, etiketle yönlendirme veya ortak alıcı yok):
- **Merkezi makine botu (`nodemonitor-hub`, ✅ 2026-12-20):** TÜM makinelerin DURUMU (proje sorunları değil) tek botta. `nodemonitor-hub-prometheus` (`127.0.0.1:9092`, 15 gün/1 GB, 17 makine: node1-6, nodeData, nodeDE, nodeEU, nodeUSA, nodeAMS, nodeMonitor, node101-103, nodeD, nodeM) + `nodemonitor-hub-alertmanager` (`127.0.0.1:9096`, yalnız merkezi bot). Alarmlar: `NodeDown`, `HighCPU` (madenciler `miner="true"` etiketiyle muaf), `HighMemory`, `DiskSpaceLow`. Kaynak `nodeMonitor/hub/`, kurulum `install_hub.sh`, kurulu yer `/etc/nodemonitor-hub/`. Proje yığınları (teqlif, fikrimdir) yalnız PROJE alarmı taşır; teqlif'e dokunulmaz. Not: teqlif makineleri hem teqlif botuna (teqlif alarmları) hem merkezi bota (makine durumu) görünür; bu bilinçli.
- **`fikrimdir-prometheus`** (`127.0.0.1:9091`, 30 gün/2 GB, `external_labels: project=fikrimdir`) hedefleri: `node_exporter` nodeDE `.21`, node102 `.102`, nodeD `.104`, nodeM `.110` (:9100) ve ajanın zincir metrikleri `127.0.0.1:9477`. Alarm (`monitor/alert_rules.yml`): yalnız `AgentStale` (makine alarmları merkezi hub'a taşındı); zincir alarmları (blok durması, API, eş) ajandadır, tekrarlanmaz.
- **`fikrimdir-alertmanager`** (`127.0.0.1:9095`, kümeleme kapalı) tek alıcıyla yalnız `@fikrimdir_bot`'a yazar (`bot_token_file`; şablondaki `__CHAT_ID__` kurulumda doldurulur, kalırsa kurulum durur).
- Kaynak `deploy/scale/V1.0/nodeMonitor/monitor/`, kurulum `install_monitor.sh` (kullanıcı `sudo` ile; `promtool`/`amtool` doğrulaması sonrası etkinleşir). Kurulu yer `/etc/fikrimdir-monitor/` (0750 root:fikrimdir-agent), durum `/var/lib/fikrimdir-monitor/`, kullanıcı `fikrimdir-agent`.
- **Ajan `/metrics`** (`127.0.0.1:9477`, `metrics.py`): `fikrimdir_api_up`, `chain_height`, `fikir_count`, `utxo_count`, `mempool_txs`, `peers`, `last_block_age_seconds`, `chain_stalled`, `known_addresses`, `events_total{kind}`, `telegram_send_failures_total`, `agent_last_poll_timestamp_seconds`. Sayılar tam hassasiyetle yazılır (`%g` unix zamanını kısaltıp sahte `AgentStale` ateşlemişti; regresyon testi var).
- **Loki** (`10.10.0.99:3100`) tek kiracılıdır (`auth_enabled: false`, başlık yok sayılır): ayrım `project`/`node` etiketleriyle yapılır. promtail nodeDE ve nodeD'de journal'ı iter.
- **Not (teqlif'in sorunu, dokunulmadı):** diskteki `/project/teqlif/config/alertmanager.yml` geçersizdir (`2gai` alıcısında doldurulmamış `__2GAI_...` yer tutucusu); çalışan Alertmanager eski geçerli yapılandırmayı bellekte tutar, yeniden başlatma/yükleme başarısız olur. Sahibi gerçek değerlerle düzeltmelidir. Ayrıca teqlif Prometheus'u nodeDE/node102/nodeD'yi zaten kazır; o genel alarmlar teqlif botuna gider (önceden vardı, ayrıca karar verilecek).
- **nodeM → Loki: yalnız HATA seviyesi.** `nodeM/promtail.yml` (Grafana apt deposu, promtail 3.6.11, kullanıcı `promtail` + `systemd-journal`/`adm` grupları): journal'dan yalnız öncelik 0–3 (`prio` etiketi: emerg/alert/crit/err) ve fkmd düz metin log'unda hata kelime kalıbı (`hata|error|panic|fatal|fail|başarısız|geçersiz|reddedil|yasak|ceza|zaman aşımı|timeout`) gider; gerisi düşürülür (`logentry_dropped_lines_total`). Etiketler `node=nodeM`, `project=fikrimdir`, `unit`, `prio`. Sorgu: `{node="nodeM"}` (Loki tek kiracılı, başlık gerekmez). Doğrulandı: `prio 3` test satırı Loki'de, `info` test satırı yok. Not: promtail 3.6'da anahtar kelime etiketi (`__journal_priority_keyword`) oluşmadı, bu yüzden sayısal `__journal_priority` kullanılır.
- nodeMonitor ssh ile `10.10.0.110:22` (2gai) üzerinden de bakabilir.

fikrimdir için ek metrikler (🔲):
- Son başarılı yedek zamanı (tier-1, tier-2)
- Damga kuyruğu uzunluğu ve en eski bekleyen kayıt yaşı
- nodeDE ve node102 `fkmd` arasındaki blok yüksekliği farkı (height gap), eş sayısı, mempool boyutu
- Son OpenTimestamps onay zamanı
- node102 `/mnt/data` doluluk oranı

---

## 11. Bilinen Riskler ve Mevcut Durumdan Notlar

- nodeDE'deki diğer servisler `tucibeyin` ile çalışır ve bu hesap şifresiz sudo'ya sahiptir. Biri ele geçirilirse sunucu root'a düşer (fikrimdir bu riski §4'teki sertleştirmeyle azaltır, diğer projelere dokunmayız).
- node102 80/443 portları açık ama yalnızca nginx varsayılan sayfasını sunuyor. Kullanılmıyorsa kapatılabilir.
- node2'deki thevetaris SFTP anahtarının `from=` kısıtı yok ve append-only değil (§8-A). fikrimdir kapsamında değil, ayrıca ele alınmalı.
- **Kapatıldı (2026-12-18):** `/deploy/*` dosyaları internetten okunabiliyordu (`cluster.yaml` origin IP'yi ifşa ediyordu). Canlı nginx'e izin listesi eklendi, bu yollar artık 404, `.git` 403. Yedek: nodeDE `/var/backups/fikrimdir-nginx/`. **Dikkat:** `nodeDE-provision-site` fikrimdir için yeniden çalıştırılırsa dosya yeniden üretilir ve izin listesi kaybolabilir, işaretçi `fikrimdir-allowlist-v1` kontrol edilmelidir. Canlı dosyanın `/api/` bloğu backend yayına girince eklenir.
- nodeDE'de `/var/www/fikrimdir.com` sahibi `2gai`. Uygulama `tucibeyin` ile çalışacağı için sahiplik ve grup izinleri düzenlenmeli ❓.

---

## 12. Açık Kararlar

| # | Karar | Önerim |
|---|---|---|
| 1 | Zincirde yalnız hash mi, metin de mi? | **Verildi:** metin zincirde, herkese açık, kalıcı (§6). Gövde/hash ayrımı korunur, kaldırma uygulanmaz |
| 2 | Görsel hakkı | **Verildi:** fikir başına 1 |
| 3 | nodeDE ↔ node102 kanalı | **Verildi:** yeni WG peer'i (`scripts/wg_mesh_sync.sh`) |
| 4 | node2 kanalı | **Verildi:** B' (WG IP'sinde append-only rest-server, SSH anahtarı yok) |
| 5 | Kayıtta medya URL'sinin içerik hash'i alınsın mı? | Evet (aksi halde damga sadece URL metnini kanıtlar) |
| 6 | RFC 3161 için hangi TSA'lar, çıpa sıklığı | OpenTimestamps + 1 TSA, günlük |
| 7 | Webroot sahipliği | `tucibeyin:2gai`, grup yazma (`bootstrap_nodeDE.sh` ayarlar, onayınızla) |
| 8 | Yedek sıklığı | PG ve yapılandırma saatlik |
| 9 | WG topolojisi | **Verildi:** A (gruplar + iki köprü: nodeMonitor, node2), §18 |
| 10 | Veri modeli | **Verildi:** fikir varlık defteri, MINT/UPDATE/TRANSFER, UTXO benzeri (§6.2) |
| 11 | Kullanıcı anahtarı | **Verildi:** ilk sürümde Ed25519, 24 kelimelik BIP-39 kurtarma (§6.7) |
| 12 | Cüzdan dosyası | **Verildi:** tek dosya, çevrimdışı doğrulanır, sahiplik zincirden belirlenir |
| 13 | İçerik denetimi ve kaldırma | **Verildi:** yok (serbest ortam), kaldırma uygulanmaz |
| 14 | Ağ modeli | **Verildi:** izinsiz, dağınık, PoW (Argon2id), ödülsüz; fikrimdir.com ilk node ve seed (§6) |
| 15 | Uygulama dili | **Verildi:** Go (node, cüzdan, madenci), site FastAPI |
| 16 | Metin sınırı | **10 KiB UTF-8** (A4, 8 pt tek aralıklı; verildi); PRIVATE'ta +72 bayt |
| 17 | Ortam sınırı | **görsel/klip ≤ 12 MiB, ses ≤ 1 MiB, işlemin içinde**; biçim cüzdan/site politikası (verildi) |
| 18 | Genesis mesajı ve Bitcoin referansı | ❓ lansman günü (§6.5) |
| 19 | Ledger VPS | **Gerekmez** (tek yazıcı kalktı). İsteğe bağlı 3. seed/madenci |
| 20 | Gizlilik modeli | **Verildi:** PRIVATE varsayılan, kullanıcı sürüm başına PUBLIC seçebilir; REVEAL ile kalıcı açıklama; açık not isteğe bağlı (§6.2) |

---

## 13. Uygulama Sırası ve Hazır Dosyalar

| # | Adım | Dosya | Durum |
|---|---|---|---|
| 1 | Repo şablonları, unit'ler, scriptler | bu dizin | ✅ hazır ve commit'li |
| 1b | **nodeDE nginx** (ÖNCE, `git pull`'dan önce): `nginx-fikrimdir.conf` canlıya uygulanır, `nginx -t` ve reload | `nginx-fikrimdir.conf` | ✅ canlıda uygulandı (2026-12-18); canlı dosyaya yalnızca son `location /` bloğu değiştirilerek yama yapıldı, `/api/` henüz yok |
| 2 | nodeDE: dizinler, secret'lar, PG rolü ve db, `redis-fikrimdir`, unit kurulumu | `scripts/bootstrap_nodeDE.sh` | ✅ canlıda (2026-12-18): PG rol/db, `redis-fikrimdir` (ACL doğrulandı), unit'ler kurulu ama enable değil |
| 3 | WG peer'leri nodeDE ↔ node102, nodeDE ↔ node2, node102 ↔ node2 (+ufw P2P 7717, node2 `insert` 8200; eski 8211/8300 kuralları artık kullanılmaz) | `scripts/wg_mesh_sync.sh` | ✅ canlıda (2026-12-18): 3 çift eşleşti, nodeMonitor `.99:3100` probu geçti, node2 `deny` kuralları `insert` ile önde |
| 4 | node102: yalnızca `fkmd` seed'i (`deploy_fkmd.sh`); bootstrap scripti ve witness/blob/media bileşenleri kaldırıldı | `scripts/deploy_fkmd.sh` | ✅ canlıda |
| 5 | Secret aktarımı (boru) | `scripts/push_secrets_local.sh`, `sync_secrets.sh` | ✅ node2 `restic.pass` (bakım) aktarıldı |
| 6 | node2: WG IP'sinde append-only rest-server, htpasswd, unit'ler (SSH anahtarı yok) | `scripts/setup_node2_offsite.sh` | ✅ canlıda (2026-12-18): rest-server `10.10.0.2:8200`, kimliksiz 401 (nodeDE ve node102); bakım timer'ı ilk yedekten sonra |
| 7 | Go zincir kütüphanesi ve node (`chain/`, `fkmd`, `fkm`) | `chain/` | ✅ mainnet canlı (2026-12-19) |
| 7b | FastAPI `/api/v1` (zincir okuma ve işlem aktarımı) + nginx `/api/` bloğu + `frontend/` kökü | `backend/`, `frontend/`, `nginx-fikrimdir.conf` | ✅ bkz. §19 |
| 8 | Çıpa işi (OpenTimestamps, 36 blokta bir) | `backend/app/anchor.py`, `nodeDE/systemd/fikrimdir-anchor.*` | ✅ kod ve timer (ilk çıpa blok 144'te); tarayıcıda doğrulama 🔲 |
| 9 | Yedek: nodeDE zincir anlık görüntüsü, tier-1 (node102 HDD), tier-2 timer (nodeDE → node2), node2 bakım/saklama politikası, restore tatbikatı | `nodeDE/systemd/fikrimdir-chain-snapshot.*`, `fikrimdir-backup-tier2.*`, `node2/systemd` | ✅ canlıda (2026-12-19); `projects.conf` tier-1 satırı 🔲 |
| 10 | **fikrimdir-agent** (Telegram zincir izleyici, nodeMonitor; §10) | `nodeMonitor/agent.py`, `fikrimdir-agent.service`, `install.sh` | ✅ canlıda (2026-12-20); "yeni fikir" ve "ilk kez görünen adres" bildirimleri gerçek olayla doğrulandı |
| 11 | **nodeM** dış VPS: ilk kurulum (hostname, kullanıcılar, 3 GB swap, btop/curl, `/fikrimdir`, ufw), WG + crowdsec + node_exporter + yön kuralı, madenci + halka açık seed, `/www/fikrimdir` klonu (salt okunur deploy key) | `nodeM/nodeM_firstboot.sh`, `nodeM_secure.sh`, `nodeM_miner.sh`; nodeMonitor tarafı `nodeMonitor_add_nodeM.sh` | ✅ canlıda (2026-12-20). Kurulum sırası: firstboot (root, VPS) → sshd sertleştirme → secure → nodeMonitor'de `sudo bash ~/nodeMonitor_add_nodeM.sh` (kullanıcı) → miner |
| 12 | İlk harici hesap: ayrı cüzdan (`FKM_USER1_*`), runik metinli PUBLIC fikir (blok 35) | `fkm mint` | ✅ doğrulandı (2026-12-20) |

**Çalıştırma sırası:** 2 → 3 → 5 → 6 (3, node2'nin WG ve ufw'sini hazırlar; 6 öncesi 5 htpasswd için gerekli).

**Scriptlerin ortak kuralı:** hepsi varsayılan olarak **dry-run**'dır (ne yapacağını yazar, hiçbir şeyi değiştirmez), `--apply` ile uygular. `bootstrap_*` scriptleri node üzerinde (`sudo bash`), `wg_add_*`, `sync_secrets` ve `setup_node2_offsite` yerelden (ssh ile) çalışır.

**node2'de repo klonu yoktur** (prod node, deploy key yok). Bu yüzden `node2/systemd/*` unit'leri `setup_node2_offsite.sh` tarafından, **commit edilmiş halleriyle** ssh stdin'inden kurulur (script commit edilmemiş değişiklik varsa durur). Bu, "scp yasak" kuralının tek ve bilinçli istisnasıdır.

**Ön koşullar:**
- node102'de `/var/www/fikrimdir.com` klonu vardır (`git pull`); fkmd için gerekmez, script ve doküman için tutulur.
- `restic-rest-server` node2'de kurulu değilse `apt` ile kurulur (teqlif prod'a eklemeli paket).

Canlı sunuculara dokunan her adım ayrı onayla yapılır.

---

## 14. Yığın ve Bağımlılıklar

| Katman | Sürüm | Not |
|---|---|---|
| OS | Debian 13 (trixie), kernel 6.12 | nodeDE, node102, node2 |
| Python | 3.13.5 | venv `/var/www/fikrimdir.com/venv` |
| API | FastAPI + uvicorn (pydantic-settings) | `127.0.0.1:8210`, 1 worker, sürüm kilidi `backend/requirements.txt` ile; test: pytest, ruff (`requirements-dev.txt`) |
| PostgreSQL | 17.12 | ortak sunucu, `fikrimdir` rolü ve veritabanı |
| Redis | 8.0.2 | özel örnek `redis-fikrimdir` (unix socket) |
| nginx | 1.26.3 | certbot yönetimli TLS, Cloudflare real-ip |
| Yedek | restic 0.18.0, restic-rest-server 0.13.0 | node102 ve node2'de mevcut |
| Güvenlik | crowdsec (nginx, sshd, pgsql), ufw | nodeDE'de mevcut |
| HTTP istemcisi | httpx | `fkmd` RPC'sine (async) |
| Kriptografi | `cryptography` (Ed25519), `hashlib` (SHA-256) | zincir imzası ve hash |
| Çıpalama | OpenTimestamps istemcisi, RFC 3161 TSA | 🔲 |

Bağımlılıklar `requirements.txt` ile sabitlenir. Güncellemeden önce nodeDE'nin ortak RAM bütçesi (§5) kontrol edilir.

---

## 15. Ortam Değişkenleri ve Secret'lar

`/etc/fikrimdir/fikrimdir.env` (`tucibeyin`, chmod 600, git'e girmez, systemd `EnvironmentFile=`). Repoda yalnızca `nodeDE/resources/fikrimdir.env.template` bulunur. `bootstrap_nodeDE.sh` bu dosyayı rastgele üretilmiş secret'larla doldurur.

| Anahtar | Açıklama |
|---|---|
| `ENVIRONMENT` | `production` |
| `SECRET_KEY` | Oturum ve token imzası |
| `DATABASE_URL` | `postgresql+asyncpg://fikrimdir:***@127.0.0.1:5432/fikrimdir` |
| `REDIS_URL` | `unix:///run/redis-fikrimdir/redis.sock` (ACL kullanıcısı `fikrimdir`). Henüz kullanılmıyor |
| `FKMD_RPC_URL` | `http://127.0.0.1:7718` (API'nin tek bağımlılığı) |
| `RATE_READ_PER_S`, `RATE_READ_BURST`, `RATE_WRITE_PER_S`, `RATE_WRITE_BURST` | İstemci IP başına uygulama içi hız sınırı (varsayılanlar 10/40 ve 0,5/5) |
| `OTS_CALENDARS`, `TSA_URL` | Çıpalama uçları |

Diğer secret'lar: restic parolaları (`/etc/nodeDE-backup/secrets.env` mevcut, fikrimdir için node2 repo parolası ayrıca), node2 SSH anahtarı. Restic parolaları kaybolursa yedekler okunamaz, bu yüzden parola kopyası kullanıcının parola yöneticisinde ayrıca saklanır. **Yerel kopya:** `deploy/scale/V1.0/secrets.env` (chmod 600) tüm fikrimdir secret'larının yedek kopyasıdır. `.gitignore`'dadır ve GitHub'a gitmez. Şablonu `secrets.env.template` (commit edilir, değerler boş). `scripts/pull_secrets_local.sh --apply` node'lardaki canlı değerleri bu dosyaya yazar, ekrana basmaz. Canlı kaynak her zaman node'lardaki `/etc/fikrimdir/`'dir. Diskte şifrelenmemiş bir kopya olduğu için makinenin disk şifrelemesi (FileVault) açık olmalıdır.

**Yerel `secrets.env` (git'e girmez) 2026-12-20 itibarıyla ayrıca:** `FKM_WALLET_*` (kurucu cüzdan), `FKM_TG_BOT_TOKEN` ve `FKM_TG_CHAT_ID` (Telegram botu `@fikrimdir_bot`; nodeMonitor'de `/etc/fikrimdir-agent/env`, 0640 root:fikrimdir-agent), `FKM_NODEM_ADDRESS`/`FKM_NODEM_PASSPHRASE`/`FKM_NODEM_SECRET_MNEMONIC` (nodeM madenci ödül cüzdanı, dosya `~/.fkm/nodeM-wallet.json`), `FKM_USER1_*` (ilk harici hesap, dosya `~/.fkm/user1-wallet.json`). nodeM'de GitHub deploy anahtarı yalnız nodeM'de durur (`~/.ssh/github_fikrimdir`, salt okunur); nodeM'in ssh anahtarı yerelde `~/.ssh/nodeM`. Şablon: `secrets.env.template`.

Secret'lar `scp` ile taşınmaz ve dosya olarak diske inmez: `scripts/sync_secrets.sh` değerleri ssh borusuyla taşır, ekrana yazmaz.

---

## 16. Deploy ve Geri Alma

1. Lokalde değişiklik ve test (`pytest`, `ruff`), `git push`, nodeDE'de `fikrimdir-restart`.
2. `fikrimdir-restart` (✅): mevcut commit'i kaydeder, `git fetch` ve `reset --hard origin/main` (`2gai` anahtarıyla), `pip install -r requirements.txt`, migration, `nginx -t`, servis restart, `/api/health` kontrolü.
3. Sağlık kontrolü başarısız olursa kaydedilen commit'e **otomatik geri alınır**, venv ve servis eski haline döner, hata loglanır.
4. Migration geriye uyumlu (expand/contract) yazılır, geri alma veritabanını bozmaz. Geri alınamaz migration öncesi `pg_dump` alınır.
5. Yerel değişiklik varsa script durur. Yalnızca `--force` ile sıfırlar (takip edilmeyen dosyalar dahil temizlenmez, bilinçli).
6. Statik (frontend/) değişiklikler aynı akıştadır; nginx yapılandırması değiştiyse `nginx-fikrimdir.conf` ayrıca canlıya yansıtılır (yedek, `nginx -t`, reload).

**Zincir verisi geri alınmaz.** Deploy veya rollback, zincir veri dizinine (`/project/fikrimdir/data/chain`) ve çıpa kanıtlarına dokunmaz.

---

## 17. systemd ve Yeniden Başlatma

- Tüm servisler `User=tucibeyin`, `Restart=always`, `RestartSec=3` ve §4'teki sertleştirme ayarlarıyla çalışır.
- Başlangıç sırası: `fkmd` → `fikrimdir-api` (`After=`/`Wants=`). API durumsuzdur; `redis-fikrimdir` ve PostgreSQL kurulu ama API tarafından henüz kullanılmaz.
- `fkmd` bir makinede **tek örnek** çalışır (veri dizini kilidi). Ağda sınırsız örnek olabilir, bu tasarımın parçasıdır.
- Restart: `fikrimdir-restart` yalnızca `fikrimdir-api`'yi yeniden başlatır. `fkmd` ayrı yaşam döngüsündedir (`scripts/deploy_fkmd.sh`). API durumsuz olduğundan `fkmd` yeniden başlarken `/api/ready` kısa süre 503 verir, `/api/health` etkilenmez.
- Timer'lar: fikrimdir yedeği (saatlik), damga çıpalama (günlük), node102 tanığı (≈10 dakikada bir çekme).
- Restart yetkisi `tucibeyin` sudo'sundadır. Servisler içeriden `systemctl` çağıramaz (`NoNewPrivileges`).


---

## 18. WireGuard Topolojisi ve Köprü Node'lar (karar verildi: A + B')

**Gereksinimler (kullanıcı kararları):**
- **G1:** nodeMonitor üzerindeki 2gAI servisi WG üzerinden **her node'a** erişebilmelidir. Hiçbir değişiklik bunu kesmemelidir.
- **G2:** node2, **tüm projelerin** offsite yedek node'udur. nodeMonitor ve node2 tüm mesh'lerle eşli ve onlardan erişilebilir olmalıdır.
- **G3:** Tek WG arayüzü, tek adres alanı ve tek araç yeterlidir (ayrı WG arayüzleri veya ayrı adres alanları istenmiyor). teqlif ayrı bir projedir.

### Ölçülen durum (2026-12-18, salt okunur)

| Alan | Node'lar | WG IP | Maske / MTU | Peer sayısı |
|---|---|---|---|---|
| teqlif mesh | node1–6, nodeData | .1–.6, .10 | /24, 1420 | 7–8 (neredeyse tam mesh) |
| teqlif, kısmi | node101 | .101 | /24, 1420 | 3 (node2, nodeData, nodeMonitor) |
| yıldız (spoke) | nodeDE, nodeEU, nodeUSA, nodeAMS, node102, node103 | .21, .22, .23, .24, .102, .103 | /32, 1380 | 1 (yalnız nodeMonitor) |
| hub | nodeMonitor | .99 | — | tümü (sudo parolalı olduğu için içi incelenemedi) |
| WG yok | nodeX | — | — | `wg0` mevcut değil |

Diğer bulgular:
- **node1 ve node2'de blanket kural var:** `Anywhere on wg0 ALLOW 10.10.0.0/24`. node1'de bu PG (5432), pgbouncer (6432), Redis (6379), MinIO (9000) ve exporter'lara, node2'de Redis, mail ve diğer servislere **her WG peer'inin** erişmesi demektir. node3, node4, node5'te `/24`'e açık port bazlı kurallar var (LiveKit 7880/7881, 8000/8001, metrikler).
- Yıldız node'ların `51820/udp` kuralı yalnızca nodeMonitor IP'sine açık. teqlif node'larında ise "Anywhere". node5 WG portu **443**.
- Streaming havuzu `.20–.50` olarak ayrılmış, ancak `.21–.24` zaten bu aralıkta kullanımda ve teqlif reposu bu adresleri bilmiyor. `add_streaming_node.sh` IP'yi elle alır (otomatik atama yok), yani çakışma insan hatasına bağlı.
- node6'da `10.10.0.7/32` peer'i var ve sahibi belirsiz (artık kullanılmayan peer olabilir).
- Mevcut mesh scripti (`wg_mesh_apply.sh`) 9 node'u koda gömülü tutar ve pubkey'leri `secrets.env` + `sed` ile yerleştirir. 15 node için ölçeklenmez.

### nodeMonitor'un ve node2'nin fiili konumu (ölçülen)

**nodeMonitor (10.10.0.99, 2 vCPU, 1.9 GB RAM; kullanıcının verdiği `wg`, `wg0.conf`, ufw çıktısıyla doğrulandı):**
- `wg0` adresi `10.10.0.99/24`. Tüm node'larla **/32 AllowedIPs** ile eşli (node1–6, nodeData, node101, node102, node103, nodeDE, nodeEU, nodeUSA, nodeAMS). Hepsinin el sıkışması taze. `net.ipv4.ip_forward = 0`, yani nodeMonitor trafik **yönlendirmez**, grupları birbirine taşımaz.
- Yıldız node'ların (.21, .22, .23, .24) nodeMonitor tarafındaki peer'inde **Endpoint ve keepalive yoktur**: bağlantıyı spoke başlatır (spoke tarafında `PersistentKeepalive = 25`) ve nodeMonitor endpoint'i öğrenir. Sonuç: **spoke'taki `.99` peer'inin keepalive ayarı değiştirilmemeli**, aksi halde nodeMonitor → spoke (2gAI SSH) bir süre sonra kopar.
- ufw: `[2] Anywhere on wg0 ALLOW 10.10.0.0/24` (blanket), `[3] 8080/tcp from /24 (crowdsec-lapi)`, `[1] 51820/udp`. Yani **mevcut her WG peer'i nodeMonitor'un tüm servislerine** (Prometheus 9090, Loki 3100, Uptime Kuma 3001, Alertmanager, crowdsec LAPI 8080, gossip 19100) erişebilir. Bu bugünkü durumdur, fikrimdir değişiklikleri bunu genişletmez.
- 2gAI: `2gAI.service` (`/opt/2gAI`, `User=2gai`, `NoNewPrivileges`, `ProtectSystem=strict`, `MemoryMax=750M`, `CPUQuota=50%`, `OOMScoreAdjust=500`, yani RAM sıkışınca ilk feda edilen). Node'lara `/home/2gai/.ssh/ssh_2gAI_key` ile ve **doğrudan WG IP'leriyle** bağlanır (kodunda `.1`, `.2`, `.5`, `.10`, `.21`, `.22`, `.101`, `.102`, `.103` ve `10.10.0.2:2222`, `10.10.0.99:3100`, `:9090` referansları var). Bu yüzden WG IP'lerinin ve spoke ufw'sindeki "22 from 10.10.0.99" kurallarının değişmemesi şarttır. 2gAI'nin kendi ssh config'i yoktur, nodeMonitor'daki `tucibeyin` ssh config'indeki eski `nodeDE 31.56.7.19` kaydı 2gAI'yi etkilemez.
- Tahmin ettiğim gibi nodeMonitor'da fikrimdir için **hiçbir değişiklik gerekmiyor**: peer'leri (.21, .102) zaten var, ufw'si blanket, `wg0.conf`'una dokunulmaz.
- Kozmetik/temizlik: `.21` etiketi hâlâ "nodeD" ve "Web Hosting", `2gAI` kodunda `10.10.0.20` referansları var (karşılığı bir peer yok), node6'daki belirsiz `10.10.0.7` peer'i ve nodeX'te WG olmaması.

**node2 (10.10.0.2, 8 çekirdek, 31 GB, RAID-1):**
- teqlif mesh'inde ve nodeMonitor, nodeData, node101 ile eşli. nodeDE, node102 ve diğer yıldız node'larla **eşli değil**. Bu yüzden nodeDE'nin node2'ye yedeği (vetaris) şu an public IP'den `2222` SFTP ile gidiyor.
- ufw sırası: `[1] 51820/udp Anywhere`, **`[2] Anywhere on wg0 ALLOW 10.10.0.0/24`** (blanket), `[3] 2222`, mail portları, `[10] 9200 /24`. ufw ilk eşleşen kuralı uygular. Yani node2'ye eklenecek her yeni peer, [2] nedeniyle node2'nin **tüm** servislerine (Redis 6379, 8080, 9200, mail) ulaşır.

### Değerlendirme

**G1 ve G2, tek mesh'e ihtiyaç duymadan ve teqlif'e dokunmadan karşılanabilir.** nodeMonitor zaten tüm node'larla eşli. node2'nin eksiği yalnızca yıldız node'lardan gelen peer'ler. Güvenlik sınırı WG değil ufw'dir. Bu yüzden iki köprü node için şu kural geçerli: **WG ile görünür olmak, ufw ile erişilebilir olmak demek değildir.**

| | A. Segmentli mesh + iki köprü (önerim) | B. Tek tam mesh (15 node) |
|---|---|---|
| Yapı | Aynı `wg0`, aynı /24. Peer matrisi gruplara bölünür: **teqlif grubu** (node1–6, nodeData, node101) ve **diğer projeler grubu** (nodeDE, node102, node103, nodeEU, nodeUSA, nodeAMS) kendi içinde tam mesh. **nodeMonitor ve node2 her iki grupla eşli** | Herkes herkesle eşli |
| teqlif'e dokunma | **Gerekmez.** teqlif node'ları nodeMonitor ve node2 ile zaten eşli | node1/node2 blanket kuralları sıkılaştırılmadan eklenemez |
| G1 (nodeMonitor → tüm node'lar) | Korunur (mevcut hub aynen kalır) | Korunur |
| G2 (node2 ← tüm projeler) | Sağlanır, node2'ye yalnızca yedek portu açılır | Sağlanır |
| Blast radius | nodeDE ele geçirilirse WG'den teqlif'e yol yoktur | nodeDE'den teqlif PG/Redis'e yol açılır (blanket kurallar yüzünden) |
| Maliyet | 6 node: 15 bağlantı + 6 × node2 + (nodeMonitor zaten var) | 105 bağlantı, teqlif prod değişikliği |

G3 ile uyum: A seçeneği de **tek arayüz, tek adres alanı, tek envanter ve tek araçtır**. Fark yalnızca hangi çiftlerin peer olduğudur. İleride teqlif ile birleştirmek istenirse (B), gruplar tek satırla birleştirilir, ön koşul teqlif prod'unun ufw sıkılaştırması olur.

### node2'ye yedek kanalı: B' (karar verildi)

WG peer'leri kurulduktan sonra fikrimdir'in node2 kanalı SSH tünelinden sadeleşir:
- ~~B~~ (vazgeçildi): SSH forward-only anahtarlar, teqlif prod'unun `tucibeyin` hesabına anahtar eklemeyi gerektiriyordu.
- **B' (seçildi):** `restic-rest-server` node2'de WG IP'sinde dinler (`10.10.0.2:8200`, `--append-only`, htpasswd kullanıcısı `fikrimdir`). Yeni SSH anahtarı ve tünel yok. WG zaten şifreler ve kaynağı doğrular.
- node2 ufw'ye **eklemeli ve sıralı**: `ufw insert 1 allow from 10.10.0.21 to any port 8200 proto tcp` (ve `.102` için), ardından aynı peer için `ufw insert 2 deny in on wg0 from 10.10.0.21`. Böylece blanket kural [2] bu peer'e hiç ulaşmaz, teqlif trafiğine dokunulmaz.
- Uygulama: `fikrimdir-offsite-rest.service` `--listen 10.10.0.2:8200` ve `After=wg-quick@wg0.service`, `tier2-lib.sh` doğrudan `rest:http://10.10.0.2:8200/` kullanır, `setup_node2_offsite.sh` anahtar/tünel adımları olmadan çalışır.

### G1'i koruyan değişmezler (tüm scriptler için)

1. **nodeMonitor'a hiç dokunulmaz:** bu işlerde nodeMonitor'un `wg0.conf` ve ufw'si değişmez (peer'ler zaten var). Spoke'lardaki `.99` peer'inin `PersistentKeepalive`'i ve `22/9100 from 10.10.0.99`, `51820/udp from 94.16.105.135` kuralları korunur.
2. **Ekleme yok, silme yok:** mevcut peer'ler ve ufw kuralları (özellikle `10.10.0.99`'a ait olanlar) değiştirilmez, kaldırılmaz.
3. **AllowedIPs yalnızca /32:** `/24` gibi geniş bir aralık `.99` yönlendirmesini ezer. Peer eklerken `wg set ... allowed-ips X/32` kullanılır, mevcut peer'in listesi yeniden yazılmaz.
4. **Önce WG, sonra ufw, her adımda nodeMonitor probu:** değişiklikten önce ve sonra `10.10.0.99:3100`'e TCP probu (node'ların zaten kullandığı yol). Başarısız olursa eklenen peer silinir ve `wg0.conf` yedekten döner. `wg_mesh_sync.sh` bu güvenceyi içerir.
5. **Spoke ufw'sinde `51820/udp from 94.16.105.135` ve `22, 9100 from 10.10.0.99` kuralları kalır.** Yeni peer'ler için yeni kural eklenir.
6. **WG endpoint'i:** node5 portu 443'tür, diğerleri 51820. Peer eklerken endpoint portu envanterden alınır.
7. nodeMonitor'un RAM'i kısıtlı olduğu için fikrimdir metrik ve log yükü küçük tutulur (log seviyesi, etiket sayısı).

### 18.4 nodeM: dış VPS, WG spoke ve tek yönlü erişim (✅ 2026-12-20)

nodeM (62.105.221.41, WG `10.10.0.110/32`) fikrimdir'in **dış** düğümüdür: madenci, ikinci halka açık seed ve ilk harici hesap. Kararlar ve uygulama:

- **WG:** spoke kalıbı (nodeD gibi): `Address 10.10.0.110/32`, `MTU 1380`, `ListenPort 51820`, **tek peer: nodeMonitor** (`AllowedIPs 10.10.0.99/32`, `Endpoint 94.16.105.135:51820`, `PersistentKeepalive 25`). Özel anahtar yalnız nodeM'de üretilir. Başka hiçbir node ile eşleşmez.
- **nodeMonitor tarafı:** nodeM peer'i `AllowedIPs 10.10.0.110/32`, **Endpoint yok** (bağlantıyı nodeM başlatır; diğer spoke'larla aynı). Eklemeyi `nodeM/nodeMonitor_add_nodeM.sh` yapar: nodeMonitor'de sudo parolalı olduğundan **kullanıcı çalıştırır**; IP çakışırsa durur, öncesinde `wg0.conf` yedeği alır (`wg0.conf.bak.<zaman>`), ön/son probe (`10.10.0.99:3100`) yapar, başarısızsa geri alır. nodeMonitor'deki mevcut peer ve ufw kurallarına dokunulmadı. `10.10.0.110` adresi seçildi: nodeMonitor'deki peer listesi sudo parolalı olduğu için okunamadı, bu yüzden `.105` gibi olası kullanımdaki sıralı adresler yerine daha uzak bir adres alındı ve script çakışmada durur; streaming havuzu `.20–.50` dışında.
- **Yön kuralı (kullanıcı kararı), iki katmanlı:** nodeMonitor → nodeM **evet** (ssh 22, node_exporter 9100; nodeM ufw `22/tcp` ve `9100/tcp on wg0 from 10.10.0.99`). nodeM → nodeMonitor **yalnız Loki push**: (1) nodeM tarafı: `ufw deny out on wg0` (v4 ve v6) + tek istisna `ufw allow out on wg0 to 10.10.0.99 port 3100/tcp`; (2) **nodeMonitor tarafı** (nodeM'de root ele geçirilirse nodeM'in kendi kuralı silinebileceği için asıl koruma): `ufw insert 1 allow in on wg0 from 10.10.0.110 to any port 3100/tcp`, `ufw insert 2 deny in on wg0 from 10.10.0.110`, ikisi de blanket `10.10.0.0/24 ALLOW` kuralından ÖNCE (node2'deki kalıp; kullanıcı bir kez uyguladı, kurallar canlıdır ve burada tanımlıdır; tek seferlik betik repodan kaldırıldı). Yanıt trafiği conntrack ile geçer (ufw `before.rules` ESTABLISHED,RELATED ilk sıradadır); WG'nin kendi taşıma paketleri `eth0` üzerinden gider ve engellenmez. Doğrulama (2026-12-20): nodeM'den `10.10.0.99:3100` kurulur; `:9090`, `:22`, `:3001` kurulamaz; nodeMonitor'den `10.10.0.110:22` ve `:9100` kurulur.
- **ufw:** `51820/udp` yalnız `94.16.105.135`'ten (nodeMonitor), ssh 22 herkese (anahtar zorunlu), `7717/tcp` herkese (halka açık seed), geri kalanı reddedilir.
- **Kurulum scriptleri** (hepsi `nodeM/` altında, nodeM'de root çalışır; tekrar çalıştırılabilir): `nodeM_firstboot.sh` (dry-run varsayılan; sshd sertleştirmesi bilerek içermez, anahtar girişi doğrulandıktan sonra ayrı adımda uygulanır), `nodeM_secure.sh` (WG, ufw, node_exporter, crowdsec; crowdsec deposu `packagecloud.io/crowdsec/crowdsec`, anahtar `/etc/apt/keyrings/crowdsec_crowdsec-archive-keyring.gpg`), `nodeM_miner.sh` (fkmd ikilisi, `/etc/fikrimdir/fkmd.env`, `fkmd.service`, ufw 7717).
- **fkmd ikilisi** nodeD'de derlenmiş canlı node'larla aynı sürümdür (`sha256 d0c77f58…`), nodeD'den borulanıp sha256 ile doğrulanarak kurulur. Veri `/fikrimdir/data/chain`, kod `/www/fikrimdir` (GitHub deploy key, **salt okunur**, `git@github-fikrimdir:tucibeyin/fikrimdir.git`; yalnız `git pull`).
- **2gai:** nodeM'de `2gai` kullanıcısı nodeMonitor'ün `2gai-cluster` anahtarıyla tanımlıdır (WG üzerinden nodeMonitor'den ulaşım için); şifresiz tam sudo (kullanıcı kararı).

### Sonraki adımlar (A + B' için)

1. **İlk artış (hazır, çalıştırılmadı):** `scripts/wg_mesh_sync.sh` nodeDE ↔ node102, nodeDE ↔ node2, node102 ↔ node2 peer'lerini ekler. Ekleyicidir, dry-run varsayılandır, her node'da nodeMonitor probu ve otomatik geri alma içerir, node2'de `ufw insert` kurallarını uygular. node2 için probe, `10.10.0.99` el sıkışmasının ≤300 sn tazeliğidir.
2. Diğer yıldız node'lar (node103, nodeEU, nodeUSA, nodeAMS) `wg_mesh_sync.sh`'deki `NODES/PAIRS` satırlarıyla sonra eklenir.
3. Adres planı kaydı: `.21–.24`, `.102`, `.103` teqlif'in streaming havuzundan ayrılır, node6'daki belirsiz `10.10.0.7` peer'i araştırılır, nodeMonitor'daki eski `nodeDE` adresi düzeltilir.
4. **Sertleştirme adayı (şimdilik kapsam dışı):** nodeMonitor ve node1/node2'deki blanket `allow in on wg0 from 10.10.0.0/24` kuralları port bazlıya çevrilebilir. nodeMonitor'da tüm node'lar yalnızca Loki 3100 ve gossip 19100'e, 2gAI ise nodeMonitor'dan çıkışa ihtiyaç duyar. Bu, 2gAI/teqlif'in bağımlılık haritası çıkarılarak yapılmalıdır.

---

### 18.6 Posta: iletisim@fikrimdir.com (✅ 2026-12-22)

fikrimdir.com e-postası node2'deki paylaşımlı **Stalwart** (`/project/mail`, kullanıcı `tucibeyin`, **v1.3.2**: kullanıcı 2026-12-21 akşamı 0.11.8'den yükseltti; yönetim artık JMAP tabanlıdır (`POST http://10.10.0.2:8080/jmap/`, `using: [core, urn:stalwart:jmap]`, `x:Domain|Account|DkimSignature/get|set|query`), yönetici girişi `/project/mail/config/.env.mail` içindeki `STALWART_RECOVERY_ADMIN`dır) üzerinde kendi alan adı ve kendi posta adıyla çalışır; teqlif'in alan adına, hesaplarına, `config.toml`'una ve ACME ayarına dokunulmamıştır (ekleme yalnız yönetim API'siyle, `10.10.0.2:8080`, yalnız WG).
- **Dizin:** alan adı `fikrimdir.com`, tek hesap `iletisim@fikrimdir.com` (parola yerel `secrets.env`, `FKM_MAIL_ILETISIM_*`). DKIM: seçici `mail`, RSA anahtarı Stalwart'ın DB'sinde (yükseltmede taşınmadı; yerel yedekten `x:DkimSignature/set` ile yeniden eklendi, `fikrimdir.com` için otomatik üretilen `v1-*` anahtarları silindi, yalnız `mail` imzalar), açık anahtar DNS'te; özel anahtar yedeği `secrets.env` (`FKM_MAIL_DKIM_PRIVATE_KEY_B64`).
- **Kiracı ayrımı (2026-12-22):** fikrimdir nesneleri Stalwart'ta ayrı kiracıdadır (`x:Tenant` `fikrimdir`; alan adları `fikrimdir.com`, `mail.fikrimdir.com`, hesap `iletisim`, DKIM `mail` `memberTenantId` ile ona bağlı). teqlif nesneleri kiracısız kalır; bir kiracı yöneticisi (rol `Tenant Administrator`) açılırsa teqlif'i göremez. Sunucu adı (EHLO/başlıklar) tek IP ve PTR nedeniyle ortak `mail.teqlif.com` kalır, bilinçli: değiştirmek teslim edilebilirliği bozar.
- **Sertifika:** `mail.fikrimdir.com` için ayrı ACME sağlayıcısı `acme.fikrimdir` (Let's Encrypt, `tls-alpn-01` 443 üzerinden, `renew-before=30d`, kalıcı DB ayarı); Stalwart kendisi yeniler. Koşul: `mail` A kaydı DNS-only kalır, node2'de 443 açık kalır. Teqlif sertifikası (`mail.teqlif.com`) ayrıdır, SNI ile seçilir.
- **DNS (Cloudflare, hepsi DNS-only):** A `mail` → 135.125.223.43; MX `@` 10 `mail.fikrimdir.com`; SPF `v=spf1 ip4:135.125.223.43 -all`; DKIM `mail._domainkey`; DMARC `p=none` (rapor iletisim@; sorunsuz haftalardan sonra `quarantine` → `reject`).
- **Sınama:** 465 kimlik doğrulamalı gönderim + IMAP 993 ile alma + DKIM imzası doğrulandı. Port 25 dışarıdan yerel ağdan/nodeDE'den denenemez (çıkış 25 kapalı); gerçek dış posta ile ayrıca denenmelidir.
- Ters DNS (PTR) IP'nin kendisi için `mail.teqlif.com`dur (aynı IP); DMARC/SPF/DKIM hizası buna bağlı değildir.

## 19. Backend (FastAPI) ve Frontend

> **Çok dillilik (2026-12-22):** Site Türkçe (kaynak, esas) + İngilizce, Almanca, Rusça, Arapça (RTL). Türkçe kökte, diğerleri `/en/ /de/ /ru/ /ar/` altında (`frontend/<dil>/`). Kısa arayüz/içerik metinleri `docs/i18n/<dil>.json` anahtar-değer sözlüklerindedir (5 dosyanın anahtar kümesi birebir aynı olmalı, `docs/i18n.py load_all` derlemeyi durdurur); sayfa iskeleti `docs/pages/*.tmpl.html` (`{{anahtar}}`, bilinmeyen anahtar = derleme hatası); uzun belgeler `docs/<ad>.<dil>.md` (eksik çeviri önce İngilizceye, sonra Türkçeye düşer, sayfada çeviri notu Türkçe aslına bağlanır). Yalnız fikrimdir, telif, patent (TELIF/PATENT) ve programatik adlar çevrilmez. Üst bilgide dil anahtarı düz bağlantılardır, otomatik yönlendirme yok (`assets/js/lang.js` yalnız öneri bandı gösterir); `hreflang`, sitemap `xhtml:link` alternatifleri, dil başına `llms.txt` (`docs/llms/<dil>.txt`), `llms-full.txt`, `.md`; `/zincir` her dilde (`/xx/zincir`, `backend/app/api/summary_i18n.py`). Formüllerdeki Türkçe `\text{}` etiketleri derlemede `i18n.MATH_TOKENS` ile çevrilir. Yeni dil: sözlük + belgeler + `LANGS` + nginx dil kalıbı. Yeni anahtar: önce `tr.json`, sonra diğer dört. Sürüm tablosu (`indir.*.md`, 5 dosya) her sürümde güncellenir. nginx: dil önekli konumlar (`/(en|de|ru|ar)/…`), cüzdan CSP'si `/xx/wallet.html` için de geçerli; **`add_header` kalıtım kuralı:** bir `location` kendi `add_header`'ını tanımlarsa sunucu düzeyindeki güvenlik başlıkları kalıtılmaz, bu yüzden `/indir/`, `.md`, worker.js, fkm.wasm konumlarında ortak başlıklar yinelenir. Cüzdan varlıkları (`worker.js`, `fkm.wasm`, `wasm_exec.js`) derlemede `?v=` ile sürümlenir (zincirleme özet).

> **Betiksiz özet (2026-12-22):** `GET /zincir` (API dışında, robots serbest) zincir durumunu, son 10 bloğu ve çıpaları sunucu tarafında HTML (ortak üst/alt bilgi kabuğu) veya `Accept: text/markdown` ile Markdown üretir; botlar ve LLM'ler gezgin betiğini çalıştırmadan okur.

**Repo düzeni (monorepo, her yerde `/var/www/fikrimdir.com` klonu):** `frontend/` (nginx kökü), `backend/` (FastAPI), `chain/` (Go), `deploy/scale/V1.0/` (bu doküman, scriptler, unit'ler).

**Mimari (clean architecture, bağımlılık yönü içeri doğru):**

```
backend/app/
  api/             HTTP: yönlendirme, hız sınırı, hata→HTTP eşlemesi (v1/routes.py, health.py, errors.py, ratelimit.py)
  services/        Kullanım senaryoları ve girdi doğrulaması (chain_service.py); ChainGateway portu (ports.py)
  domain/          Değişmez modeller (models.py) ve alan hataları (errors.py); HTTP/JSON bilmez
  infrastructure/  fkmd RPC istemcisi (fkmd_gateway.py): ham JSON → alan modeli (anti-corruption)
  config.py        pydantic-settings, yalnızca ortam değişkenleri
  main.py          create_app(): bağımlılıklar burada bağlanır, testte sahte gateway verilir
```

**Kurallar:** API **durumsuzdur** ve **anahtar tutmaz**: imzayı cüzdan üretir, API ham işlemi düğüme iletir. Zincir doğrulaması düğümdedir, API ikinci kez doğrulamaz. PRIVATE içerik zaten şifreli yazıldığı için API'den geçen bayt düz metin değildir. PG ve Redis şimdilik kullanılmaz (hesap, oturum gibi ihtiyaç doğunca eklenir, o zaman Alembic ve `DATABASE_URL`).

**Uç noktalar** (nginx `/api/` → `127.0.0.1:8210`, yol korunur):

| Yöntem ve yol | Açıklama |
|---|---|
| `GET /api/health` | Canlılık (süreç ayakta, fkmd'den bağımsız). Dağıtım sağlık kontrolü bunu kullanır |
| `GET /api/ready` | Hazırlık: fkmd yanıt veriyor mu (503 değilse) |
| `GET /api/v1/chain/status` | Yükseklik, tip, fikir/UTXO sayısı, mempool, eş, sonraki blok ödülü |
| `GET /api/v1/blocks?limit=10` | En yeni bloklar (yeniden eskiye, en çok 20): başlık ve işlem özetleri |
| `GET /api/v1/blocks/{yükseklik}` | Tek blok özeti (işlemler, çıktılar, fikir kimlikleri) |
| `GET /api/v1/addresses/{adres}` | Bakiye ve harcanmamış çıktılar (`fkm1…` veya 64 hex) |
| `GET /api/v1/fikirler/{id}` | Fikrin sahibi ve güncel çıktısı (64 hex kimlik) |
| `GET /api/v1/fikirler/{id}/content` | Not ve içerik (hex; PRIVATE'ta şifreli), görsel var mı ve boyutu |
| `GET /api/v1/fikirler/{id}/image` | Görsel baytı (yalnızca PUBLIC veya REVEAL edilmiş; PRIVATE'ta 400). Tür dosya imzasından (WebP/PNG/JPEG), `nosniff` |
| `GET /api/v1/anchors` | Bitcoin'e çıpalanmış bloklar: yükseklik, blok kimliği, `pending`/`confirmed`, Bitcoin yüksekliği |
| `GET /api/v1/anchors/{yükseklik}/proof` | `.ots` kanıt dosyası (özet = blok kimliği; `ots verify` ile doğrulanır) |
| `GET /api/v1/mempool` | Bekleyen işlem kimlikleri |
| `POST /api/v1/transactions` | Gövde `{"raw_hex": "…"}` imzalı ham işlem. 202 ve `txid`; kural ihlalinde 422 |

Hata gövdesi `{"error": "…"}`; 400 geçersiz girdi, 404 yok, 422 işlem reddedildi, 429 hız sınırı, 503 düğüm yok. Üretimde `/api/docs` kapalıdır (`ENVIRONMENT=production`).

**Güvenlik:** nginx `limit_req` (genel 20 r/s, işlem 2 r/s) ve uygulama içi belirteç kovası (okuma 10/s patlama 40, yazma 0,5/s patlama 5; tek worker); `client_max_body_size` genelde 16k, yalnızca `/api/v1/transactions` için 2400k; `X-Forwarded-For` nginx'in gördüğü gerçek IP'dir. fkmd RPC yalnızca `127.0.0.1` dinler ve internete açılmaz.

**Geliştirme ve test:** `cd backend && python3 -m venv .venv && .venv/bin/pip install -r requirements-dev.txt && .venv/bin/pytest && .venv/bin/ruff check .` (ağ gerektirmez, fkmd sahtedir). Ayrı bir deploy sonrası duman testi: `curl https://fikrimdir.com/api/v1/chain/status`.

**Ana sayfa (✅ 2026-12-19):** `frontend/index.html` telif zinciri vizyonuna göre yeniden yazıldı (e-patent, plan/fiyat ve ölü yasal bağlantılar kaldırıldı; canlı sayaçlar `/api/v1/chain/status`'tan). Dil kuralı: "kayıtlı sahiplik ve zaman kaydı", yasal koruma iddiası yok. Planlanan özellikler (çıpa, tarayıcı cüzdanı) "planlanıyor" olarak etiketlenir.

**Bitcoin çıpası (✅ kod, 2026-12-19):** `fikrimdir-anchor.timer` saatlik `python -m app.anchor` çalıştırır (`AnchorJob`). Yüksekliği `ANCHOR_INTERVAL`'ın (varsayılan 36) katı ve tip'ten en az 6 blok geride olan her bloğun kimliğini (32 bayt, herkese açık veri) OpenTimestamps takvimlerine (`alice`/`bob.btc.calendar.opentimestamps.org`) gönderir, `.ots` kanıtını ve meta'yı `/var/lib/fikrimdir/anchors/` altına atomik yazar, bekleyenleri Bitcoin onayı gelince yükseltir (`pending` → `confirmed`). Yanıttaki bekleyen URI'ler yalnızca yapılandırılmış takvim sunucularına gider (SSRF). Kanıtlar yedeğe girer. İlk çıpa (blok 144) 2026-12-21'de Bitcoin'in 981040. bloğunda onaylandı. Ayarlar: `ANCHOR_DIR`, `ANCHOR_INTERVAL`, `ANCHOR_DEPTH`, `OTS_CALENDARS`, `CHECKPOINT_FILE`, `CHECKPOINT_DEPTH` (onaylı çıpalardan fkmd kontrol noktası dosyası, §6.9).

**Gezgin (✅):** `frontend/explorer.html` (`/explorer.html`) `/api/v1` uçlarını kullanır: durum, son bloklar, adres sorgusu. Düz HTML/JS, bağımlılık yok, veri `textContent` ile yazılır (XSS yok). Blok özeti `fkmd` RPC'sinin `/block/<yükseklik|kimlik>` ucundan gelir (Go'da ayrıştırılır, Python ham blok biçimini bilmez).

**Tarayıcı cüzdanı (✅, `frontend/wallet.html`):** `chain/cmd/fkmwasm` (Go → WebAssembly, `//go:build js && wasm`) CLI cüzdanıyla **aynı Go kodunu** çalıştırır (BIP-39/SLIP-0010 anahtarları, kanonik serileştirme, imza, PRIVATE şifreleme, hashcash PoW, takas). Sayfa WASM'ı bir Web Worker'da yükler (ağır PoW arayüzü kilitlemez); `fkm` nesnesi Promise döner ve `{"ok":…}` / `{"error":…}` JSON'u verir. Kurtarma ifadesi yalnız bellekte; diskte yalnızca parolayla şifreli keystore (`wallet.Seal`: Argon2id t=3 m=64 MiB + XChaCha20-Poly1305) tarayıcının `localStorage`'ındadır. Sunucu anahtar/ifade/çözülmüş içerik görmez. `wallet.Client` değişmeden çalışsın diye backend, fkmd'nin ham RPC biçimini `/api/rpc/{status,owner/<adr>,fikir/<id>,content/<id>}` ve `POST /api/rpc/tx` olarak izin listesiyle ve girdi doğrulamasıyla geçirir (`backend/app/api/rpc.py`; kararlılık sözü verilmez, herkese açık arayüz `/api/v1`'dir). nginx: `/wallet.html` katı CSP (`default-src 'none'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self'; frame-ancestors 'none'`), `fkm.wasm` `application/wasm` + gzip, `/api/rpc/tx` için işlem hız sınırı ve 2400k gövde. Derleme: `scripts/build_wasm.sh --apply` (nodeD'de derler, `frontend/assets/wallet/{fkm.wasm,wasm_exec.js,wallet.sha256}` yazar; `wasm_exec.js` derleyen Go sürümünden alınır, sürümler birebir eşleşir). İkili git'e girer (nodeDE'de Go yok); sayfa SHA-256'sını gösterir. Düğüm doğrulaması: node'da (Go'nun `fetch`'i node'da kapalı olduğundan `argv0`'ı node olmayan ad ile) mnemonic, seal/unseal, open ve RPC bakiyesi sınandı.

**Henüz yok (🔲):** işlem kimliğiyle arama (işlem indeksi yok, bilinçli), WebSocket/SSE yenilemesi, hesap/oturum.

## Ek: Konsensüs ve düğüm sertleştirmesi (2026-12-20 toplu kod incelemesi)

Toplu inceleme sonucu düzeltilenler (`chain/`; testler `go test ./... -race` nodeD'de, hepsi geçti):

| # | Bulgu | Düzeltme |
|---|-------|----------|
| 1 | Madenci zaman damgasıyla (şimdi+2 sa) durma kuralını tetikleyip hedefi kademeli düşürebilirdi (kolaylaşma sonraki bloklara taşınıyordu) | **Konsensüs (sert çatal, blok 85):** `StallIntervalV2` > `MaxFutureSeconds`, kolaylaşma yalnız o bloğa; taban hedef çocuğa taşınır. `Params.StallFixHeight` (mainnet `MainnetStallFixHeight`=85, test ağı 0) |
| 2 | Cüzdan kurucu payının kilitli çıktılarını para girdisi seçiyordu (kurucu cüzdan ödeme yapamıyordu) | RPC `lock` alanı; `Coin.SpendableAt` (kilit + COINBASE olgunluğu); `fkm balance` harcanabilir toplamı ve kilitleri gösterir |
| 3 | Yetim bloklar doğrulamasız tamponlanıyordu (bellek DoS) | `Chain.CheckOrphan` (sürüm, hedef ≤ genesis hedefi, zaman, kendi hedefine PoW); tampon sayı (100) ve toplam bayt (48 MiB) sınırlı, en eski atılır |
| 4 | İçerik deposu: mempool/aday kuruluşu bile fsync yapıyor, `Put` hatası yutuluyordu | `overlayContent` ile kuru çalıştırma kalıcı depoya yazmaz; blok içeriği tek toplu yazım (`BatchContentStore`); `Put` hatası `ErrStorage` olarak yayılır, blok geçersiz işaretlenmez ve yeniden denenebilir; mempool doluluğu pahalı doğrulamadan önce denetlenir |
| 5 | Kanıt doğrulaması başlık hedefini hiçbir tabana bağlamıyordu (sahte paket) | `VerifyProof/VerifyBundle(…, *Params)`: başlık hedefi ağın en kolay (genesis) hedefinden kolay olamaz; sonuçtaki `AnchorID` gerçek zincirle karşılaştırılmadıkça paket tek başına "bu zincirde" demek değildir |
| 6 | Dürüst eşler yerel saat/yarış/dolu havuz yüzünden 24 saat yasaklanıyordu | `benignReject`: `ErrTimeTooNew`, `ErrStorage`, `ErrUnknownInput`, `ErrPoolFull`, `ErrPoolConflict` ceza almaz |
| 7 | `-miner-msg` 257–512 bayt sessizce madenciliği durduruyordu | `ValidMinerMsg` başlangıçta reddeder (≤ 256 bayt, UTF-8); `mineLoop` hatayı loglar |
| 8 | Açıklanmış PRIVATE fikri sahibi olmayan okuyamıyordu | `FikirInfo.RevealTx/Out/Height`; RPC `/content` `reveal_key`; `Wallet.Show` anahtarı herkese açık REVEAL'dan alır |
| 9 | UPDATE/Transfer/Reveal 64 KiB üstünde boşuna hashcash üretiyor; takasta alıcı çözülemez anahtar alabiliyordu | `build` boyut sınırını önceden bildirir (`-fee` ister); `Finish` PRIVATE devirde sarılı anahtarın içeriği açtığını imzadan önce doğrular |

**UPDATE kapatma (ikinci sert çatal, 2026-12-21):** `MainnetUpdateOffHeight`=140. Tüm düğümler blok 140'tan ÖNCE yeni `fkmd`'ye geçmelidir; geçmemiş düğüm 140'ta UPDATE içeren bloğu geçerli sayar ve ayrışır. Cüzdan/CLI/WASM'dan `update` kaldırıldı.

**Dağıtım notu:** #1 sert çataldır. Tüm düğümler (nodeDE, node102, nodeD, nodeM ve dış katılımcılar) blok 85'ten ÖNCE yeni `fkmd` ikilisine geçmelidir; geçmeyen düğüm 85'den sonra ayrı zincirde kalır. Önce seed'ler, sonra madenciler (CLAUDE.md "Sık komutlar"). #2, #5, #8, #9 yalnız istemci/RPC tarafıdır, #3, #4, #6, #7 düğüm yerelidir (konsensüsü değiştirmez).

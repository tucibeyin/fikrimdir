# fikrimdir.com — Sistem Mimarisi (V1.0 · taslak)

**Durum:** Tasarım kararları verildi (WG peer'i, node2 için append-only rest-server, fikir başına 1 görsel). Repo şablonları ve scriptler hazır, **canlıda henüz uygulanmadı**. Bu doküman hedef mimariyi ve 2026-12-18'de nodeDE, node102 ve node2 üzerinde salt okunur SSH ile doğrulanmış mevcut durumu birlikte anlatır.
**İşaretler:** ✅ doğrulanmış mevcut durum · 🔲 planlanan (henüz canlıda yok) · ❓ onay bekleyen karar

---

## 1. Amaç ve Kapsam

fikrimdir, kullanıcıların fikirlerini paylaştığı ve fikirlerin **blockchain ile zaman damgalı** saklandığı bir platformdur.

- Kullanıcı bize **metin** ve **medya URL'leri** besler. Video, ses ve görseller kullanıcının kendi barındırdığı yerde kalır, biz yalnızca URL'yi kaydederiz.
- Tek istisna: **fikir başına bir adet** Full HD görsel biz saklarız (bkz. §7).
- Fikir metni ve görselin SHA-256 hash'i, sıfırdan yazılmış **özel bir zincire** eklenir. Zincirin başı dış dünyaya (OpenTimestamps ve RFC 3161) çıpalanır (bkz. §6).
- Sistem **varlık ve zaman kanıtı** üretir. Yasal patent tescili değildir. Site ve arayüz metinleri bu ayrımı bozacak şekilde yazılmamalıdır.

**Kapsam dışı:** Medya barındırma, video ve ses işleme, madencilik veya token ekonomisi, herkese açık çok düğümlü konsensüs.

---

## 2. Node Envanteri

| Node | WG IP | Public IP | Sağlayıcı | Donanım | fikrimdir'deki rolü |
|------|-------|-----------|-----------|---------|---------------------|
| **nodeDE** | 10.10.0.21 | 31.56.7.48 | Almanya | 3 vCPU, 3.8 GB RAM, 59 GB disk | Ön yüz ve uygulama (Cloudflare'ın baktığı tek origin) |
| **node102** | 10.10.0.102 | 195.206.234.5 | DELUXHOST NL | 2 vCPU, 2.9 GB RAM, 1 TB HDD (`/mnt/data`) | Veri deposu: görseller, zincir tanığı, tier-1 yedek |
| **node2** | 10.10.0.2 | 135.125.223.43 | OVH Saarbrücken | 8 çekirdek, 31 GB RAM, 2×3.6 TB HDD RAID-1 | Tier-2 offsite yedek (teqlif'in prod node'u, paylaşımlı) |
| **nodeL** | 10.10.0.104 ✅ | 148.135.207.239 | nodeDE/node102 ile aynı sağlayıcı | 1 vCPU (2'ye çıkacak), 1 GB RAM + 2 GB swap, 20 GB NVMe, Debian 13, KVM | **Madenci (compute node'u)**: yalnızca CPU, dışarı bağlanır, port açmaz (§6.10). Dizin düzeni node1/node2 gibi `/project/fikrimdir/{data,config,logs}` |
| nodeMonitor | 10.10.0.99 | 94.16.105.135 | Netcup | — | Prometheus, Loki, Uptime Kuma |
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
                                      │  statik landing  (/var/www/fikrimdir.com)
                                      │  /api/*  ──▶ 127.0.0.1:8210  FastAPI (fikrimdir)
                                      │
                                      ├── PostgreSQL 17   db=fikrimdir  role=fikrimdir     (127.0.0.1)
                                      ├── Redis (özel)    unix socket   ACL user=fikrimdir
                                      ├── fkmd (zincir node'u, seed1, :7717 herkese açık, RPC localhost) — §6
                                      └── çıpa işi (OpenTimestamps, 144 blokta bir)
                                               │ 🔲 WG: 10.10.0.21 ⇄ 10.10.0.102 (yeni doğrudan peer, karar verildi); her ikisi de WG ile node2'ye
                                               ▼
                                      node102  /mnt/data/media/fikrimdir/   (görseller, sha256 adıyla)
                                               fkmd seed2 + madenci, zincir arşivi (§6.10)
                                               tier-1 restic (append-only, mevcut)
                                               │ günlük restic (WG, rest-server 10.10.0.2:8200, append-only)
                                               ▼
                                      node2    /project/2g/backups/fikrimdir-restic   (RAID-1, tier-2)
```

Kural: **node102 ve node2 internete açık servis çalıştırmaz.** Kullanıcıya her şey nodeDE üzerinden gider. Görseller içerik adresli (sha256) olduğu için değişmezdir. Cloudflare `immutable` olarak cache'ler ve node102'ye çok az istek düşer.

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
| systemd | `fikrimdir-api`, `fikrimdir-worker`, `fkmd` (zincir node'u, §6), `redis-fikrimdir` | 🔲 (`fikrimdir-ledger` ve `fikrimdir-witness` unit dosyaları repoda duruyor ama KULLANILMAZ, §6.10) |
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
| fikrimdir-api (1–2 worker) | 400 MB |
| fikrimdir-worker (görsel dönüştürme, URL hash'leme, damga) | 300 MB |
| fkmd | 300 MB |
| redis-fikrimdir | 96 MB |

**nginx (🔲):** Statik landing olduğu gibi kalır, `/api/` 127.0.0.1:8210'a proxy edilir. Cloudflare dışı IP'lerden gelen 80/443 trafiği ufw ile kapatılır. Gerçek origin IP'sinin açık kalması Cloudflare korumasını atlatır.

**Deploy (🔲):** `git push` → nodeDE'de `git pull --ff-only` → `fikrimdir-restart`. Yeni sürümde `fikrimdir-restart` şunları yapar: venv güncelleme, migration, sağlık kontrolü ve başarısızlıkta önceki commit'e rollback. Mevcut sürümdeki `git checkout -- .` takip edilmeyen dosyaları temizlemez ve rollback yoktur.

---

## 6. Zincir Protokolü (Fikrimdir Defteri, taslak v0.1)

**Vizyon:** Patent ile fikri buluşturan, BTC gibi çalışan dijital bir yapı: bir fikir **gizli (şifreli) bir dijital varlık** olarak kullanıcının cüzdanında durur, zaman damgalı **öncelik kaydı** zincirde herkesçe doğrulanır, varlık imzayla devredilir ve güncellenir. İçeriğin açılıp açılmayacağına sahibi karar verir.

**Karar:** Zincir izinsiz (permissionless), dağınık ve PoW tabanlı bir **fikir varlık defteri**dir: BTC'nin sayı yerine fikir taşıyan hali. fikrimdir.com bu ağın ilk node'u, ilk madencisi, web cüzdanı ve gezginidir; ağın sahibi değildir. Kullanıcı isterse kendi bilgisayarında node, cüzdan ve madenci çalıştırır. Beklenen kullanıcı sayısı küçüktür, zincir BTC'nin ilk yılları gibi uzun süre sessizce çalışmak üzere tasarlanır. Uygulama dili **Go** (tek çalıştırılabilir dosya), site tarafı FastAPI.

**Dürüst sınırlar:**
- **Küçük ağda PoW zayıftır:** birkaç madenci varsa biri çoğunluğu alıp geçmişi yeniden yazabilir. Bu riski **Bitcoin çıpası** kapatır (§6.9). Çıpasız zincir tek başına güçlü zaman kanıtı sayılmaz.
- **Zaman:** blok zamanı madenci beyanıdır (BTC'deki gibi gevşek). Güçlü zaman kanıtı Bitcoin çıpasından gelir.
- **Madenciliğin ödülü yoktur** (token yok). Madencilik; kendi olayını onaylatmak isteyen kullanıcılar, gönüllüler ve bizim seed node'larımız içindir. Zincir ilerlemezse hiçbir olay onaylanmaz, bu yüzden bizim node'larımız sürekli madencilik yapar.
- **Gizlilik varsayılan, seçimli:** her sürüm **PRIVATE** (şifreli, varsayılan) veya **PUBLIC** (açık metin) yazılır. PRIVATE'ta zincirde yalnızca şifreli veri, taahhüt ve sahibine sarılı anahtar vardır; içeriği yalnızca sahip (veya ona anahtar devredilen kişi) okur. Açık not (başlık/özet) isteğe bağlıdır. Gerektiğinde `REVEAL` ile kalıcı açıklanır.
- **Kalıcılık:** yazılan şifreli ya da açık içerik silinmez. Gövde ile hash ayrıktır (§6.3) ama kaldırma uygulanmaz.
- **Fikir kıt bir şey değildir:** devirden sonra satıcı fikri bilmeye devam eder, bunu hiçbir protokol engelleyemez. Devredilen şey **zincirdeki kayıtlı hak ve öncelik tarihidir**. Patent (hakkı vermek için ifşa ister) değil, ticari sır gibi çalışan bir öncelik kanıtıdır; hukuki değeri ayrıca teyit edilmelidir.
- **"Sahiplik" yasal telif, patent veya mülkiyet devri değildir;** zincirde kayıtlı sahiplik anlamına gelir. Arayüz bu dili kullanır.

### 6.1 Parametreler (sürüm 1)

| Parametre | Değer |
|---|---|
| Ağ adı, magic | `FKM`, mainnet `FKMD` / testnet `FKMT` (4 bayt) |
| P2P portu | TCP **7717** (node RPC: yalnızca `127.0.0.1:7718`) |
| Özet | SHA-256 (alan ayrımı etiketli, aşağıda) |
| İmza | Ed25519 (RFC 8032, **katı** doğrulama: S < L, kanonik nokta) |
| Blok PoW | **Argon2id** (t=1, m=16 MiB, p=1, çıktı 32 bayt, tuz `fikrimdir-pow-v1`), CPU ve bellek dostu |
| Hedef blok süresi | 600 sn |
| Zorluk ayarı | 144 blokta bir; `yeni = eski × gerçek/beklenen`, sınır ×4 / ÷4 |
| Durma kuralı | Ebeveyn ile arası ≥ 12×600 sn ise hedef, her tam 12×600 sn için 2 kat kolaylaşır (genesis hedefini aşamaz) |
| Başlangıç zorluğu | Tek çekirdekte ≈ 10 dk (≈ 2¹⁴ Argon2id), genesis'te sabitlenir |
| Blok gövdesi üst sınırı | **256 KiB** (262.144 bayt) |
| Düz metin üst sınırı | **16 KiB (16.384 bayt, UTF-8)**; PRIVATE'ta şifreli içerik +72 bayt. Açık not ≤ 512 bayt. Gövde sabit 317 bayt |
| Görsel (uygulama katmanı) | ≤ 1 MiB WebP (PRIVATE'ta +40 bayt şifreli), ≤ 2,5 MP, en uzun kenar ≤ 2400 px (§7); zincirde yalnızca SHA-256 |
| Olay PoW (hashcash) | `note+content` ≤ 4 KiB: 20 bit; ≤ 8 KiB: 21 bit; daha büyük: 22 bit baştaki sıfır |
| Varsayılan mod | **PRIVATE** (cüzdan varsayılanı); sürüm başına PUBLIC seçilebilir |
| Onay kuralı | 0 = bekliyor, 1 = bloğa girdi, **6 = kesin** (devir için önerilen) |
| Boş blok | Geçerlidir (zincir ilerlemesi ve zaman kanıtı için) |
| Ödül | Yok |

### 6.2 Olay (işlem) biçimi

**Tipler:** `1 MINT` (oluştur) · `2 UPDATE` (yeni sürüm) · `3 TRANSFER` (devir) · `4 REVEAL` (gizli içeriği kalıcı olarak açıkla).
**Modlar (sürüm başına):** `0 PUBLIC` (içerik açık metin) · `1 PRIVATE` (içerik şifreli, **varsayılan**).

Tüm tamsayılar büyük-endian. `H(etiket, ...)` = `SHA-256(etiket-baytları || ...)`.

```
body (sabit 317 bayt):
  version        u8    = 1
  type           u8    1 MINT | 2 UPDATE | 3 TRANSFER | 4 REVEAL
  mode           u8    0 PUBLIC | 1 PRIVATE
  idea_id        32    MINT'te 0x00…; diğerlerinde MINT olayının event_id'si
  prev_event_id  32    MINT'te 0x00…; diğerlerinde fikrin güncel başı (head)
  seq            u32   MINT=1; sonrası önceki seq+1
  owner_pub      32    olaydan SONRAKİ sahip (TRANSFER'de alıcı)
  content_hash   32    PUBLIC: SHA-256(içerik) · PRIVATE: taahhüt H("FKM-COMMIT-1", salt || metin)
  payload_sha256 32    SHA-256(payload), payload boşsa 0x00…  (taşınan baytları olay kimliğine bağlar)
  image_sha256   32    saklanan görsel baytlarının SHA-256'sı, 0x00… = görsel yok (§6.8)
  t              u64   istemcinin beyan ettiği zaman (bilgilendirici)
  note_len       u16   açık not uzunluğu (≤ 512), 0 = not yok
  content_len    u32   taşınan içerik baytı, 0 = içerik taşınmıyor (önceki geçerli)
  wrapped_key    104   PRIVATE'ta alıcı sahibe sarılmış içerik anahtarı K (aşağıda), aksi halde 0x00…
payload: note (note_len bayt, UTF-8, HER ZAMAN açık) || içerik (content_len bayt)
trailer:
  nonce          u64   hashcash
  sig            64    Ed25519

event_id = H("FKM-EVT-1", body)
work     = H("FKM-POW-1", event_id || nonce)         ilk `bits` biti sıfır olmalı (§6.1)
sig      = Ed25519(signer_priv, H("FKM-SIG-1", ağ_magic(4) || event_id || nonce))   # ağ kimliği replay'i engeller
leaf     = H(0x00 || event_id || nonce || sig)
```

**İçerik biçimi**

| Mod | `content` baytları | `content_hash` | `wrapped_key` |
|---|---|---|---|
| **PUBLIC** | UTF-8 metin | `SHA-256(content)` | sıfır |
| **PRIVATE** | `nonce(24) \|\| XChaCha20-Poly1305(K, nonce, salt(32) \|\| metin, AAD = "FKM-CT-1" \|\| content_hash)` | `H("FKM-COMMIT-1", salt \|\| metin)` | `sar(K, sahip)` |

- **K**: her sürüm için rastgele 32 bayt; `salt`: rastgele 32 bayt (taahhüt kısa metinlerin tahminle kırılmasını önler).
- **Anahtar sarma** `sar(K, alıcı_pub)`: alıcının Ed25519 açık anahtarı libsodium'daki gibi X25519'a çevrilir (`crypto_sign_ed25519_pk_to_curve25519`). Tek kullanımlık `eph` anahtarıyla `shared = X25519(eph_priv, alıcı_x)`, `wk = HKDF-SHA256(shared, tuz=eph_pub‖alıcı_x, bilgi="FKM-WRAP-1")`. `wrapped_key = eph_pub(32) || nonce(24) || XChaCha20-Poly1305(wk, nonce, K)(32+16)` = 104 bayt.
- **Boyut sınırları:** düz metin ≤ **16 KiB** (16.384 bayt). PUBLIC `content_len ≤ 16384`; PRIVATE `content_len ≤ 16384 + 72` (nonce, salt, etiket). `note_len ≤ 512`. Bir olay en fazla ≈ 17,4 KB'tır.
- **Açık not** (başlık/özet, ≤ 512 bayt) PRIVATE modda da açıktır; alıcıya fikrin ne olduğunu içeriği açmadan göstermek içindir (Arrow paradoksunun çözümü).

**Olay kuralları (doğrulama):**
1. `version=1`, `type` ve `mode` tanımlı, `body` uzunluğu doğru, `note_len` ve `content_len` sınırlar içinde, `SHA-256(payload) = payload_sha256`.
2. **MINT:** `idea_id`, `prev_event_id` sıfır; `seq=1`; `content_len ≥ 1`; imzalayan `owner_pub`. Fikrin kimliği `idea_id := event_id`.
3. **UPDATE:** `idea_id`'nin güncel başına bağlanır (`prev_event_id` = head, `seq`=head.seq+1); imzalayan = güncel sahip, `owner_pub` değişmez. `mode` her sürümde değiştirilebilir. İçerik taşınıyorsa (`content_len>0`) yeni `content_hash` ve (PRIVATE ise) yeni `wrapped_key` zorunludur. Taşınmıyorsa `content_hash` ve `mode` öncekiyle aynı olmalıdır. Görsel hash'i değiştirilebilir.
4. **TRANSFER:** aynı bağlama kuralları; imzalayan = güncel sahip, `owner_pub` = yeni sahip. İçerik değişemez (`content_len=0`, `content_hash`, `mode`, `image_sha256` aynı). **PRIVATE'ta `wrapped_key` yeni sahip için zorunludur** (satıcı K'yı açıp alıcıya yeniden sarar); PUBLIC'te sıfırdır.
5. **REVEAL:** yalnızca `mode=PRIVATE` ve henüz açıklanmamış head'e; imzalayan = güncel sahip, `owner_pub` değişmez, `content_hash`, `mode`, `image_sha256` aynı. İçerik = `K(32) || salt(32) || metin` (açık baytlar). Düğüm, `H("FKM-COMMIT-1", salt||metin) = content_hash` ve `XChaCha20-Poly1305` ile içerik taşıyan olaydaki şifreli veriyi `K` ile açınca `salt||metin`'in çıkmasını doğrular. Başarılıysa fikrin o sürümü **kalıcı olarak açık** sayılır (`revealed`); görsel de `K`'dan türetilen anahtarla (§6.8) herkesçe çözülür.
6. PUBLIC içerik ve açıklanan metin geçerli UTF-8 olmalı, NUL içermemeli. Not da UTF-8. (Normalizasyon istemci önerisidir.)
7. Hashcash yeterli bit içermeli, imza geçerli olmalı.
8. **Çıktı kuralı (çift harcama engeli):** bir idea'nın güncel başı yalnızca bir kez harcanır. Aynı `prev_event_id`'yi harcayan ikinci olay geçersizdir.
9. `t`, bloğun zamanından 2 saatten fazla ileride olamaz.

**Önemli dürüst sınır (PRIVATE):** düğümler şifreli içeriğin taahhütle **eşleştiğini doğrulayamaz** (içeriği göremezler). Bozuk bir kayıt yazan sahip kendine zarar verir. Alıcı, devirden sonra K'yı açıp taahhüdü kontrol eder. Cüzdan, devirden önce sahibe bunu otomatik doğrulatır ve alıcıya "içerik doğrulandı mı" bilgisini gösterir. Sözleşmeye bağlı güvence (örneğin REVEAL'ı bir kerelik alıcıya göstermek) protokol dışıdır.

**Durum:** `idea_id → { head_event_id, owner_pub, seq, mode, content_hash, content_event_id, image_sha256, revealed }`. Bir fikrin güncel sahibi bu tablodan okunur, tablo bloklar baştan oynatılarak bulunur (reorg'da geri alınır).

### 6.3 Gövde / hash ayrımı

Merkle yaprağı ve `event_id` payload'ı baytlarıyla değil `payload_sha256` ile bağlar. Payload blok gövdesinde taşınır. Bu yüzden ileride gövde kaldırılsa bile zincir doğrulanabilir kalır. **Kaldırma bu sürümde uygulanmaz ve kararlaştırılmıştır: yapılmaz.** PRIVATE içerik zaten okunamaz şifreli veridir. Zincirde saklanan şifreli içerik kalıcıdır; anahtar bir gün sızarsa o sürüm açık sayılır.

### 6.4 Blok

```
header (92 bayt):
  version u32 = 1 | height u32 | prev_id 32 | merkle_root 32 | time u64 | bits u32 | nonce u64
block_id = SHA-256(header)
pow      = Argon2id(header, tuz="fikrimdir-pow-v1", t=1, m=16MiB, p=1) ≤ hedef(bits)
body:    olay sayısı u32, olaylar (body + payload + trailer)
merkle   = RFC 6962/9162 MTH: yaprak = Event.Leaf (0x00 önekli), düğüm H(0x01||sol||sağ), bölme en büyük 2'nin kuvvetinden (tek düğüm çoğaltılmaz); olay yoksa kök = H("FKM-EMPTY-1")
```

**Blok kuralları:** `height = parent.height+1`; `bits` zorluk kuralına uygun; PoW geçerli; `time > son 11 blok medyanı` ve `time ≤ ağ saati + 2 saat`; gövde ≤ 256 KiB; tüm olaylar §6.2'ye göre geçerli ve sıralı uygulanabilir; aynı blokta aynı idea'ya birden fazla olay varsa sıra bloktaki sıradır (her biri bir öncekinin çıktısını harcar).
**En iyi zincir:** en çok kümülatif iş. Eşitlikte önce görülen.

### 6.5 Genesis

`version, height=0, prev_id=0, time, bits` + **mesaj** (UTF-8 ≤ 256 bayt) + **Bitcoin referansı** (yükseklik ve blok hash'i). `merkle_root = H("FKM-GEN-1", mesaj || btc_hash)`. Olay içermez, PoW aranmaz. Mesaj ve Bitcoin referansı lansman günü belirlenir: 🔲 `GENESIS_MESSAGE`, `GENESIS_BTC_HEIGHT`, `GENESIS_BTC_HASH`, `GENESIS_TIME`. Bitcoin hash'i önceden bilinemeyeceği için zincirin o tarihten önce kurulmadığının kanıtıdır.

### 6.6 Ağ (P2P)

- **Çerçeve:** `magic(4) | komut(12) | uzunluk u32 | sağlama(4: SHA-256 çift, ilk 4 bayt) | yük`. Düz TCP; içerik zaten herkese açıktır.
- **Komutlar:** `version`, `verack`, `ping`, `pong`, `getaddr`, `addr`, `inv`, `getdata`, `notfound`, `event`, `block`, `getheaders`, `headers`.
- **Keşif:** kodda sabit seed adları (`seed1.fikrimdir.com`, `seed2.fikrimdir.com`) ve `addr` söylentisi. Giden bağlantı 8, gelen en çok 64.
- **Savunma:** önce ucuz kontrol, sonra pahalı. Olay için hashcash ve imza; blok için başlık ve Argon2id PoW (~50 ms) gövdeden önce. Geçersiz veri için ceza puanı ve yasaklama. Mesaj boyutu üst sınırları (blok ≤ 1 MiB + başlık, olay ≤ 18 KiB).
- **Mempool:** aynı `prev_event_id`'yi harcayan ilk olay tutulur. Üst sınır (bellek ve olay sayısı) konur.
- **Hafif istemci:** yalnızca başlıklar (92 bayt, günde ≈ 13 KB) ve olay için Merkle yolu. fikrimdir.com API'sinden alınan veri bu yolla bağımsız doğrulanır.

### 6.7 Cüzdan

- **Anahtar:** Ed25519 (imza). **24 kelimelik BIP-39 kurtarma ifadesi** ve SLIP-0010 türetme (`m/7717'/0'/i'`). Şifreleme için X25519 anahtarı aynı Ed25519 anahtarından (libsodium dönüşümüyle) türetilir. İfade kaybolursa fikirler kurtarılamaz.
- **Kurtarma zincirden:** `wrapped_key` ve şifreli içerik zincirde durduğu için, cüzdan yalnızca 24 kelimeyle sıfırdan taranıp (`owner_pub = ben` olan olaylar) tüm fikirler açılır. Cüzdan dosyası kaybolsa bile fikir kaybolmaz.
- **Adres:** `owner_pub` için Bech32m, ön ek `fkm` (kontrol toplamı dahil).
- **Anahtar dosyası:** parola ile Argon2id + XChaCha20-Poly1305 şifreli.
- **Cüzdan dosyası (paket):** açık anahtar, sahip olunan fikirler (çözülmüş metin ve görsel veya yalnızca hash'i), olaylar, Merkle yolları, blok başlıkları, OTS çıpa kanıtları. Paket **hassastır** (çözülmüş içerik taşır), parolayla şifreli dışa aktarılabilir. Çevrimdışı doğrulanır. **Dosyaya sahip olmak sahiplik değildir:** güncel sahibi her zaman zincirdeki durum tablosu belirler.
- **Olay üretimi:** cüzdan olayı kurar, PRIVATE'ta içeriği şifreler ve taahhüdü hesaplar, hashcash çözer (Go'da ~1–2 sn, tarayıcıda WASM ile birkaç sn), imzalar ve bir node'a gönderir. "Bedel" bilgisayar emeğidir.
- **Devirde:** cüzdan önce taahhüdü kendi içeriğine karşı doğrular, sonra K'yı alıcıya sarar.

### 6.8 Görsel

Görsel zincire girmez; olayda yalnızca `image_sha256` bulunur, bu hash **blob deposunda saklanan baytların** SHA-256'sıdır.
- **PUBLIC:** baytlar WebP dosyasının kendisi.
- **PRIVATE:** baytlar `nonce(24) || XChaCha20-Poly1305(K_img, nonce, WebP)`, `K_img = HKDF-SHA256(K, bilgi="FKM-IMG-1")`. Blob deposu şifreli veri saklar ve görseli göremez. REVEAL'da `K` açıklandığı için herkes çözebilir.

Dönüştürme (WebP, boyut, EXIF temizliği) ve şifreleme **istemcide** yapılır; çünkü hash olaya imzalanmadan önce sabitlenmiş olmalıdır. Sınırlar (WebP ≤ 1 MiB, ≤ 2,5 MP, en uzun kenar ≤ 2400 px; PRIVATE'ta şifreli blob +40 bayt) **uygulama katmanıdır**, konsensüs değildir: fikrimdir.com blob deposu bu sınırlara uymayan görseli saklamaz. Görselin kaybolması riski vardır (hash zincirde, baytlar değil); bu yüzden fikrimdir.com görselleri tutar, yedekler ve cüzdan paketi görseli içerir.

### 6.9 Bitcoin çıpası (güvenlik katmanı)

Her **144 blokta** bir (≈ günlük) çıpalama işi `block_id`'yi **OpenTimestamps**'e gönderir. Kanıt (`.ots`) önce bekleyen, sonra Bitcoin'e sabitlenmiş olur ve `/anchors/<height>.ots` olarak yayımlanır, cüzdan paketlerine girer. Node'lar isteğe bağlı olarak çıpalı blokları **kontrol noktası** sayabilir: çıpalı bloğu içermeyen daha ağır bir zinciri reddeder (konsensüs değil, node politikasıdır, varsayılan açık). Ek isteğe bağlı bağımsız zaman otoritesi: RFC 3161 TSA.

### 6.10 fikrimdir.com altyapı rolleri

| Node | Rol |
|---|---|
| nodeDE | `fkmd` seed1 (herkese açık 7717, madencilik **kapalı**), site API, gezgin, web cüzdanı. RPC yalnızca localhost. |
| node102 | `fkmd` seed2 (madencilik **kapalı**), blob deposu (görsel baytları), zincir arşivi |
| node2 | Zincir veri dizininin ve blob'un restic yedeği (mevcut B' kanalı) |
| **nodeL** (2 vCPU, 1 GB RAM + swap) | **Tek madenci (compute slave).** `fkmd` madencilik açık. 7717'yi dinlemez, seed'lere WG üzerinden (`10.10.0.21:7717`, `10.10.0.102:7717`) giden bağlantı kurar. Anahtar, cüzdan ve secret tutmaz. Düşerse blok üretilmez, durma kuralı zorluğu kolaylaştırır ve seed'lerden biri geçici olarak madenciliğe alınabilir. |

`fikrimdir-ledger`, `fikrimdir-witness` ve ledger/witness anahtarları bu tasarımda **kullanılmaz** (tek yazıcı ve tanık kalktı, §13'te işaretli).

### 6.12 Güvenlik önlemleri ve hafiflik ilkesi

**İlke:** Yalnızca kanıtlanmış, ucuz önlemler. Ek indeks, ek veritabanı, ek ağaç yapısı yok. Her önlemin maliyeti sabit bayt veya sabit hesaptır, zincir büyüdükçe büyümez.

| Tehdit | Önlem (kaynak) | Maliyet |
|---|---|---|
| Ağlar arası imza tekrarı (replay) | İmza, ağ magic'ini kapsar (Ethereum EIP-155) | 4 bayt |
| İşlem kimliği oynatma (malleability) | `event_id` imzayı içermez, Ed25519 katı doğrulama (Bitcoin SegWit mantığı) | 0 |
| Merkle çoğaltma ve yaprak/düğüm karışıklığı | RFC 6962: alan ayrımlı yaprak ve düğüm, tek düğüm çoğaltılmaz (CVE-2012-2459 dersi) | 0 |
| Şifreli içeriğin yolda değiştirilmesi | `payload_sha256` olay kimliğine bağlı, AEAD'de `content_hash` AAD | 32 bayt/olay |
| Zaman damgası oyunları | Son 11 bloğun medyanı (MTP) ve +2 saat sınırı (Bitcoin) | 0 |
| Time-warp saldırısı | Pencere tam 144 blok (143 aralık) ve pencere başında zaman ≥ ebeveyn−600 sn (Bitcoin BIP-94) | 0 |
| Zorluk salınımı | Ayar ×4 / ÷4 ile sınırlı (Bitcoin), durma kuralı yalnızca kolaylaştırır ve genesis hedefini aşamaz | 0 |
| Başlık seliyle DoS | Önce ucuz kontroller (sürüm, yükseklik, zaman, bits, boyut, Merkle), pahalı Argon2id sonra (Bitcoin headers-first) | 0 |
| Derin yeniden yazma | Node politikası: 144 bloktan derin reorg reddedilir; çıpalı blok kontrol noktası (Zcash/Komodo dPoW fikri) | 0 |
| Spam | Boyutla artan hashcash (20–22 bit) + **uyarlanabilir ek bit (0–4)**: önceki 144 bloğun ortalama doluluğuna göre zincirden hesaplanır; blok 256 KiB | tek tamsayı |
| Mempool ve P2P DoS | Mempool bellek/olay üst sınırı, eş başına oran sınırı, ceza puanı, öksüz blok/olay üst sınırı (100) (Bitcoin Core) | sabit |
| Eclipse / Sybil | En az 2 seed, farklı sağlayıcılar, /16 başına en çok 2 eş, 8 giden bağlantı (Bitcoin addrman'in hafif hâli) | sabit |
| Anahtar hırsızlığı | BIP-39 + SLIP-0010, Argon2id parolalı anahtar dosyası, özel anahtar sunucuya gitmez | 0 |
| Zayıf PoW (küçük ağ) | Günlük Bitcoin çıpası (§6.9), çıpalı blok kontrol noktası | günde 1 istek |

**Hafiflik (bilinçli tasarım):**
- **Durum:** yalnızca `idea_id → Idea` tablosu (≈ 166 bayt/fikir; 1 milyon fikir ≈ 0,2 GB RAM). Diske geçince tek dosyalı gömülü anahtar-değer deposu yeter.
- **Geri alma günlüğü:** yalnızca son 144 blok için tutulur, eskileri bırakılır. Reorg tüm zinciri baştan oynatmaz.
- **İndeks yok:** işlem ve adres indeksi yok, gezgin için gerekirse ayrı ve atılabilir bir önbellek (zincir düğümünün parçası değil).
- **Hafif istemci:** yalnızca başlıklar (92 bayt, günde ≈ 13 KB) ve Merkle yolu.
- **Blok sınırı 256 KiB** ve **olay ≤ ~17,4 KB**, en kötü durum büyümesi ≈ 13 GB/yıl, gerçekçi kullanımda ≈ 1 GB/yıl.

**Ölçülen değerler (nodeL, Xeon Gold 6122 1,8 GHz, 1 çekirdek, Go 1.24, 2026-12-18):**
- Argon2id PoW (16 MiB): **≈ 28 ms/hash ≈ 35 hash/sn** (çekirdek başına).
- Olay hashcash 20 bit: **≈ 0,9 sn**. 22 bit ≈ 3–4 sn.
- İlk zorluk: tek çekirdekte 600 sn ≈ **21.000 hash** (≈ 2¹⁴,⁴) → mainnet `GenesisBits` bu ölçümden hesaplanır (🔲, genesis günü doğrulanır).
- Tüm testler (`go test -race`) nodeL'de geçti. Test vektörleri `chain/testdata/vectors.json`.

### 6.11 Uygulama planı (Go)

| Aşama | İçerik |
|---|---|
| 0 | Bu spesifikasyon, test vektörleri (olay, blok, Merkle, PoW) |
| 1 | `chain/` Go kütüphanesi: serileştirme, doğrulama, durum tablosu, PoW, zorluk, reorg. Testnet |
| 2 | `fkmd` node: P2P, mempool, depolama (yerel dizin), RPC, madencilik |
| 3 | `fkm` cüzdan/madenci CLI; tarayıcı cüzdanı (WASM) |
| 4 | Site: gezgin, kanıt paketi indirme, FastAPI ile `fkmd` RPC entegrasyonu |
| 5 | Mainnet genesis (lansman günü), OTS çıpa işi, seed node'lar |

**Durum (2026-12):** Aşama 1 ve 2 tamam, Aşama 3'ün CLI kısmı tamam (tarayıcı/WASM cüzdan yok). `chain/node` (bbolt depo, mempool, P2P, madenci, RPC `127.0.0.1:7718`), `cmd/fkmd`, `cmd/fkm` (BIP-39 24 kelime, SLIP-0010 `m/7717'/0'/i'`, bech32m `fkm1…`, Argon2id+XChaCha20 anahtar deposu; new/restore/addr/status/mint/list/show/update/transfer/reveal), `cmd/fkblob` (görsel blob deposu, sha256 adlı, eklemeli) yazıldı. Testler nodeL'de geçti: 3 düğümlü eşitleme/yayılım/yeniden başlatma (`-race`) ve cüzdanla uçtan uca mint→güncelle→devir. Unit şablonları `systemd/`. Henüz yok: `fkm reveal` için otomatik test, blob yükleme komutu, mainnet genesis, OTS çıpası, canlı düğümlere kurulum (ayrı onay).

**Boyut (kaba):** olay ≈ 317 B gövde + 72 B (nonce, imza dahil 8+64) + not + içerik; ortalama 2 KB'lık metinle 1 milyon olay ≈ 2–3 GB. En kötü durum (256 KiB gövde, her blok dolu) ≈ 13 GB/yıl, ama her olay hashcash ister, spam pahalıdır.

---

## 7. Görsel Politikası

| Parametre | Değer |
|---|---|
| Hak | Fikir başına 1 görsel ❓ (kullanıcı başına 1 alternatifi açık karar) |
| Kabul edilen türler | JPEG, PNG, WebP (dosya imzası kontrol edilir) |
| Yükleme limiti | 8 MB dosya, en fazla 24 MP (decompression bomb koruması) |
| Saklanan biçim | WebP, **≤ 2,5 MP ve en uzun kenar ≤ 2400 px** (büyütme yok, portre poster dahil), kalite ~80. Dönüştürme **istemcide** (§6.8) |
| Hedef boyut | 150–400 KB. Sert üst sınır **1 MiB** (1.048.576 bayt), kalite kademeli düşürülür |
| Gizlilik | EXIF ve metadata silinir |
| Kimlik | Kullanıcının imzaladığı tam dosya baytlarının SHA-256'sı (`image_sha256`, zincirde). Orijinal saklanmaz, kullanıcıya açıkça söylenir |
| Depo | node102 `/mnt/data/media/fikrimdir/<sha256[0:2]>/<sha256>.webp` (✅ kök dizin hazır, boş) |
| Servis | nodeDE üzerinden. `Cache-Control: public, immutable` |

**Kapasite:** ortalama 300 KB'de node102'nin 934 GB'ı ≈3 milyon görsel eder. 1 MB tavanda en kötü durumda ≈900 bin.

**Blob servisi (🔲):** node102'de küçük bir Python servisi sadece WG IP'sinde dinler. nodeDE'den PUT kabul eder, SHA-256'yı kendisi hesaplar ve dosya adı yapar. Yazılan dosya değişmez, API'de silme veya üzerine yazma yoktur.

---

## 8. Yedekleme ve Felaket Kurtarma

### Mevcut durum (✅)
- **Tier-1 (node102):** `nodeDE-backup.timer` günde 4 kez (6 saatte bir) çalışır. Proje başına ayrı append-only restic repo'su, `/etc/nodeDE-backup/projects.conf` manifestinden okunur. Kanal: `noded-tunnel` kullanıcısıyla (kısıtlı) SSH tüneli → node102 `127.0.0.1:8000` rest-server. Bakım: node102'de her Pazar 04:30 UTC `forget --prune` (48s / 14 gün / 8 hafta / 6 ay) ve `check --read-data-subset=10%`. fikrimdir repo'su var ama **sadece statik dosyaları** içerir (`db_type=none`).
- **Tier-2 (node2):** thevetaris `/project/2g/backups/thevetaris-restic` altına restic over SFTP ile (port 2222) yedeklenir. **Kalıp:** `/project/2g/backups/<proje>-restic`.

### Yeni plan (🔲)

| Veri | Tier-1 node102 | Tier-2 node2 | RPO |
|---|---|---|---|
| PG (`pg_dump -Fc fikrimdir`) | saatlik 🔲 (mevcut 6 saatlik `projects.conf` işi ilk adım) | günlük, nodeDE'den (03:20 UTC) | ≤1 saat |
| Zincir dosyaları (`fkmd` veri dizini) | node102 seed2 anlık kopyası + saatlik restic | günlük | ≤10 dakika |
| Görseller | PUT anında node102'ye yazılır | günlük, node102'den (`fikrimdir-backup-tier2` timer'ı, 03:50 UTC) | anında (tek kopya node102 + tier-2'ye kadar ≤24 saat) |
| Yapılandırma (`.env`, nginx, systemd, imza anahtarı) | saatlik | günlük | ≤1 saat |

`projects.conf`'ta fikrimdir satırı `pg` / `fikrimdir` olarak güncellenir.

**node2 kanalı: B' seçildi ✅ (karar verildi).** WG peer'leri kurulunca (§18) node2'de `restic-rest-server` **WG IP'sinde** dinler: `10.10.0.2:8200`, `--append-only`, htpasswd kullanıcısı `fikrimdir`, repo `/project/2g/backups/fikrimdir-restic` (mod 700, `tucibeyin` sahipli). Yeni SSH anahtarı ve tünel yoktur, teqlif prod'unun `tucibeyin` hesabına dokunulmaz. WG kaynağı doğrular ve şifreler. nodeDE ve node102 aynı repoya kendi `--host` ve etiketleriyle yazar.
- **node2 ufw:** blanket kural `[2] Anywhere on wg0 ALLOW 10.10.0.0/24` nedeniyle her yeni peer için sırayla `ufw insert 1 allow in on wg0 from <peer> to any port 8200 proto tcp` ve `ufw insert 2 deny in on wg0 from <peer>` eklenir (peer yalnızca 8200'e erişir, diğer servislere ulaşamaz). Bu kurallar `wg_mesh_sync.sh` içindedir.
- **Bakım:** prune ve check node2'de `tucibeyin` timer'ıyla yerelde yapılır, nodeDE ve node102'nin silme yetkisi yoktur. **Ödünleşim:** prune için restic parolasının bir kopyası node2'de (`/etc/fikrimdir-offsite/restic.pass`) durur, yani node2 yedeklerin içeriğini okuyabilir. node2 yönetici hesabınızın kontrolündedir. Hassasiyet arttığında ayrı bakım anahtarı (`restic key add`) kullanılabilir.
- **rest-server herkese açık değildir ama** teqlif peer'leri blanket kural nedeniyle 8200'e ulaşabilir. htpasswd kimlik doğrulaması ve append-only bunu telafi eder.

**Saklama:** `pg` ve `config` etiketleri 14 gün günlük / 8 hafta / 12 ay / 5 yıl. `ledger` ve görseller **asla silinmez**.

**Felaket senaryoları:**

| Kayıp | Kurtarma | Tahmini RTO |
|---|---|---|
| nodeDE | Repo + node102 (görseller, zincir) + PG restore (node102 veya node2) | birkaç saat |
| node102 | Görseller ve zincir node2'den geri yüklenir, `fkmd` yeniden kurulur ve ağdan senkronlanır | birkaç saat |
| nodeDE + node102 | node2 restic reposu (parola ayrıca saklanır) | yarım gün |
| nodeDE + node102 + node2 | Çıpalı zincir başlıkları dışarıda doğrulanabilir, içerik kaybolur | — |

---

## 9. Güvenlik Sınırları

1. node102 ve node2'ye kullanıcı trafiği hiç ulaşmaz. nodeDE tek giriş noktasıdır.
2. nodeDE'de 80/443 sadece Cloudflare aralıklarına açılır (origin koruması).
3. Kullanıcıdan gelen URL'yi çeken worker **SSRF'e karşı kısıtlıdır**: sadece http/https, özel ve WG aralıkları (`10.0.0.0/8`, `127.0.0.0/8`, `169.254.0.0/16` vb.) engelli, yönlendirme sınırı, boyut ve süre limiti.
4. Görsel dönüştürme worker'da yapılır (API sürecinde değil), piksel limitiyle.
5. Tüm secret'lar chmod 600, repoda yok. `.env` ve imza anahtarı yalnızca yedeğin restic şifrelemesiyle dışarı çıkar.
6. SSH key-only. Yeni anahtarlar `from=` ve `restrict` ile sınırlandırılır.
7. **Webroot izin listesi:** nginx kökü (`/var/www/fikrimdir.com`) bir git checkout'udur. Bu yüzden nginx yalnızca bilinen yolları sunar (`/`, `/index.html`, `/favicon.svg`, `/robots.txt`, `/sitemap.xml`, `/assets/`, `/api/`), gerisi 404'tür (`nginx-fikrimdir.conf`). Aksi halde `deploy/`, `backend/`, `.git` ve `*.md` (topoloji, IP'ler, portlar) internetten okunabilir. `fikrimdir-restart.sh` canlı nginx'te `fikrimdir-allowlist-v1` işaretçisi yoksa dağıtımı reddeder.

---

## 10. İzleme

nodeMonitor mevcut kalıpla izler: node_exporter, promtail, Uptime Kuma (`https://fikrimdir.com`). fikrimdir için ek metrikler (🔲):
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
| 16 | Metin sınırı | **16 KiB UTF-8** (önerildi, onay bekliyor); PRIVATE'ta +72 bayt |
| 17 | Görsel sınırı | **≤ 1 MiB WebP, ≤ 2,5 MP, en uzun kenar ≤ 2400 px**; zincirde yalnızca hash (önerildi, onay bekliyor) |
| 18 | Genesis mesajı ve Bitcoin referansı | ❓ lansman günü (§6.5) |
| 19 | Ledger VPS | **Gerekmez** (tek yazıcı kalktı). İsteğe bağlı 3. seed/madenci |
| 20 | Gizlilik modeli | **Verildi:** PRIVATE varsayılan, kullanıcı sürüm başına PUBLIC seçebilir; REVEAL ile kalıcı açıklama; açık not isteğe bağlı (§6.2) |

---

## 13. Uygulama Sırası ve Hazır Dosyalar

| # | Adım | Dosya | Durum |
|---|---|---|---|
| 1 | Repo şablonları, unit'ler, scriptler | bu dizin | ✅ hazır ve commit'li |
| 1b | **nodeDE nginx izin listesi** (ÖNCE, `git pull`'dan önce): `nginx-fikrimdir.conf` canlıya uygulanır, `nginx -t` ve reload | `nginx-fikrimdir.conf` | ✅ canlıda uygulandı (2026-12-18); canlı dosyaya yalnızca son `location /` bloğu değiştirilerek yama yapıldı, `/api/` henüz yok |
| 2 | nodeDE: dizinler, secret'lar, PG rolü ve db, `redis-fikrimdir`, unit kurulumu | `scripts/bootstrap_nodeDE.sh` | ✅ canlıda (2026-12-18): PG rol/db, `redis-fikrimdir` (ACL doğrulandı), unit'ler kurulu ama enable değil |
| 3 | WG peer'leri nodeDE ↔ node102, nodeDE ↔ node2, node102 ↔ node2 (+ufw 8211, 8300, node2 `insert` 8200) | `scripts/wg_mesh_sync.sh` | ✅ canlıda (2026-12-18): 3 çift eşleşti, nodeMonitor `.99:3100` probu geçti, node2 `deny` kuralları `insert` ile önde |
| 4 | node102: dizinler ve blob/arşiv dizini (tanık kaldırıldı, bkz. §6.10). **Ön koşul** repo klonu ✅ | `scripts/bootstrap_node102.sh` | 🔲 witness bölümü yeniden düzenlenecek |
| 5 | Secret aktarımı (boru) | `scripts/push_secrets_local.sh` (yerel `secrets.env` kaynak) | 🔲 kısmen: nodeDE ve node102 `/etc/fikrimdir` dosyaları yazıldı; node2 `restic.pass` (bakım) `sync_secrets.sh` ile bekliyor |
| 6 | node2: WG IP'sinde append-only rest-server, htpasswd, unit'ler (SSH anahtarı yok) | `scripts/setup_node2_offsite.sh` | ✅ canlıda (2026-12-18): rest-server `10.10.0.2:8200`, kimliksiz 401 (nodeDE ve node102); bakım timer'ı ilk yedekten sonra |
| 7 | Go zincir kütüphanesi ve node (`chain/`, `fkmd`, `fkm`) + FastAPI entegrasyonu + blob servisi (`services/blob`) | `chain/`, `backend/`, `services/` | 🔲 yazılmadı (spec v0.1 §6) |
| 8 | Çıpa işi (OpenTimestamps, 144 blokta bir) | `chain/anchor/` | 🔲 |
| 9 | Yedek: `projects.conf` güncelleme, tier-2 timer'ları, node2 bakım timer'ı, nodeMonitor metrikleri, restore tatbikatı | `nodeDE/systemd`, `node102/systemd`, `node2/systemd` | 🔲 |

**Çalıştırma sırası:** 2 → 3 → 5 → 6 (3, node2'nin WG ve ufw'sini hazırlar; 6 öncesi 5 htpasswd için gerekli).

**Scriptlerin ortak kuralı:** hepsi varsayılan olarak **dry-run**'dır (ne yapacağını yazar, hiçbir şeyi değiştirmez), `--apply` ile uygular. `bootstrap_*` scriptleri node üzerinde (`sudo bash`), `wg_add_*`, `sync_secrets` ve `setup_node2_offsite` yerelden (ssh ile) çalışır.

**node2'de repo klonu yoktur** (prod node, deploy key yok). Bu yüzden `node2/systemd/*` unit'leri `setup_node2_offsite.sh` tarafından, **commit edilmiş halleriyle** ssh stdin'inden kurulur (script commit edilmemiş değişiklik varsa durur). Bu, "scp yasak" kuralının tek ve bilinçli istisnasıdır.

**Ön koşullar:**
- node102'de `/var/www/fikrimdir.com` klonu (deploy key ile) gerekir. Blob ve tanık kodu repodan çalışır.
- node102'de `/mnt/data/media/fikrimdir` sahipliği `tucibeyin:2gai` (setgid) yapılır. 2gai erişimini korur.
- `restic-rest-server` node2'de kurulu değilse `apt` ile kurulur (teqlif prod'a eklemeli paket).

Canlı sunuculara dokunan her adım ayrı onayla yapılır.

---

## 14. Yığın ve Bağımlılıklar

| Katman | Sürüm | Not |
|---|---|---|
| OS | Debian 13 (trixie), kernel 6.12 | nodeDE, node102, node2 |
| Python | 3.13.5 | venv `/var/www/fikrimdir.com/venv` |
| API | FastAPI + uvicorn | `127.0.0.1:8210`, sürüm kilidi `requirements.txt` ile |
| PostgreSQL | 17.12 | ortak sunucu, `fikrimdir` rolü ve veritabanı |
| Redis | 8.0.2 | özel örnek `redis-fikrimdir` (unix socket) |
| nginx | 1.26.3 | certbot yönetimli TLS, Cloudflare real-ip |
| Yedek | restic 0.18.0, restic-rest-server 0.13.0 | node102 ve node2'de mevcut |
| Güvenlik | crowdsec (nginx, sshd, pgsql), ufw | nodeDE'de mevcut |
| Görsel işleme | Pillow (WebP) | worker'da, piksel limitli |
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
| `REDIS_URL` | `unix:///run/redis-fikrimdir/redis.sock` (ACL kullanıcısı `fikrimdir`) |
| `LEDGER_KEY_PATH` | `/etc/fikrimdir/ledger_ed25519` |
| `BLOB_URL`, `BLOB_TOKEN` | node102 blob servisi (WG IP'si). Token nodeDE'de üretilir, `sync_secrets.sh` ile node102'ye borulanır |
| `OTS_CALENDARS`, `TSA_URL` | Çıpalama uçları |

Diğer secret'lar: restic parolaları (`/etc/nodeDE-backup/secrets.env` mevcut, fikrimdir için node2 repo parolası ayrıca), node2 SSH anahtarı. Restic parolaları kaybolursa yedekler okunamaz, bu yüzden parola kopyası kullanıcının parola yöneticisinde ayrıca saklanır. **Yerel kopya:** `deploy/scale/V1.0/secrets.env` (chmod 600) tüm fikrimdir secret'larının yedek kopyasıdır. `.gitignore`'dadır ve GitHub'a gitmez. Şablonu `secrets.env.template` (commit edilir, değerler boş). `scripts/pull_secrets_local.sh --apply` node'lardaki canlı değerleri bu dosyaya yazar, ekrana basmaz. Canlı kaynak her zaman node'lardaki `/etc/fikrimdir/`'dir. Diskte şifrelenmemiş bir kopya olduğu için makinenin disk şifrelemesi (FileVault) açık olmalıdır.

Secret'lar `scp` ile taşınmaz ve dosya olarak diske inmez: `scripts/sync_secrets.sh` değerleri ssh borusuyla taşır, ekrana yazmaz.

---

## 16. Deploy ve Geri Alma

1. Lokalde değişiklik, `git push`, nodeDE'de `git pull --ff-only`, `fikrimdir-restart`.
2. `fikrimdir-restart` (🔲 yeni sürüm): mevcut commit'i kaydeder, `git fetch` ve `reset --hard origin/main`, `pip install -r requirements.txt`, migration, `nginx -t`, servis restart, `/api/health` kontrolü.
3. Sağlık kontrolü başarısız olursa kaydedilen commit'e **otomatik geri alınır**, venv ve servis eski haline döner, hata loglanır.
4. Migration geriye uyumlu (expand/contract) yazılır, geri alma veritabanını bozmaz. Geri alınamaz migration öncesi `pg_dump` alınır.
5. Yerel değişiklik varsa script durur. Yalnızca `--force` ile sıfırlar (takip edilmeyen dosyalar dahil temizlenmez, bilinçli).
6. Statik landing değişiklikleri aynı akıştadır, yalnızca nginx reload gerekir.

**Zincir verisi geri alınmaz.** Deploy veya rollback, ledger dosyalarına ve PG'deki blok tablolarına dokunmaz.

---

## 17. systemd ve Yeniden Başlatma

- Tüm servisler `User=tucibeyin`, `Restart=always`, `RestartSec=3` ve §4'teki sertleştirme ayarlarıyla çalışır.
- Başlangıç sırası: `redis-fikrimdir` → `postgresql` → `fkmd` → `fikrimdir-api` → `fikrimdir-worker` (`After=` ve `Requires=` ile).
- `fkmd` bir makinede **tek örnek** çalışır (veri dizini kilidi). Ağda sınırsız örnek olabilir, bu tasarımın parçasıdır.
- Restart sırası: önce `fikrimdir-api` ve `fikrimdir-worker`, `fkmd` yalnızca zincir kodu değiştiğinde. `fkmd` yeniden başlarken API'deki bekleyen olaylar yeniden gönderilir, kayıp olmaz.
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

### Sonraki adımlar (A + B' için)

1. **İlk artış (hazır, çalıştırılmadı):** `scripts/wg_mesh_sync.sh` nodeDE ↔ node102, nodeDE ↔ node2, node102 ↔ node2 peer'lerini ekler. Ekleyicidir, dry-run varsayılandır, her node'da nodeMonitor probu ve otomatik geri alma içerir, node2'de `ufw insert` kurallarını uygular. node2 için probe, `10.10.0.99` el sıkışmasının ≤300 sn tazeliğidir.
2. Diğer yıldız node'lar (node103, nodeEU, nodeUSA, nodeAMS) `wg_mesh_sync.sh`'deki `NODES/PAIRS` satırlarıyla sonra eklenir.
3. Adres planı kaydı: `.21–.24`, `.102`, `.103` teqlif'in streaming havuzundan ayrılır, node6'daki belirsiz `10.10.0.7` peer'i araştırılır, nodeMonitor'daki eski `nodeDE` adresi düzeltilir.
4. **Sertleştirme adayı (şimdilik kapsam dışı):** nodeMonitor ve node1/node2'deki blanket `allow in on wg0 from 10.10.0.0/24` kuralları port bazlıya çevrilebilir. nodeMonitor'da tüm node'lar yalnızca Loki 3100 ve gossip 19100'e, 2gAI ise nodeMonitor'dan çıkışa ihtiyaç duyar. Bu, 2gAI/teqlif'in bağımlılık haritası çıkarılarak yapılmalıdır.

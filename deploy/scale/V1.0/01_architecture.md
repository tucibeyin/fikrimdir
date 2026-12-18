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
                                      ├── ledger yazıcısı (tek yazıcı, Ed25519 imza)
                                      └── damga worker'ı  (OpenTimestamps + RFC 3161, URL hash'leme)
                                               │ 🔲 WG: 10.10.0.21 ⇄ 10.10.0.102 (yeni doğrudan peer, karar verildi); her ikisi de WG ile node2'ye
                                               ▼
                                      node102  /mnt/data/media/fikrimdir/   (görseller, sha256 adıyla)
                                               zincir tanığı (blokları nodeDE'den ÇEKER, doğrular, co-sign eder)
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
| systemd | `fikrimdir-api`, `fikrimdir-worker`, `fikrimdir-ledger`, `redis-fikrimdir` | 🔲 |
| Uygulama dizini | `/var/www/fikrimdir.com` | Git checkout, `backend/` altında kod, `venv/` |
| Secret dizini | `/etc/fikrimdir/` (`tucibeyin:tucibeyin`, 700) | `fikrimdir.env` (systemd `EnvironmentFile`), `*.pass`, `redis.acl`. Git'e girmez, webroot'ta secret tutulmaz |
| Ledger imza anahtarı | `/etc/fikrimdir/ledger_ed25519` (chmod 600) | Repoda asla yer almaz. Tanığın anahtarı node102'de `witness_ed25519` |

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
| fikrimdir-ledger | 200 MB |
| redis-fikrimdir | 96 MB |

**nginx (🔲):** Statik landing olduğu gibi kalır, `/api/` 127.0.0.1:8210'a proxy edilir. Cloudflare dışı IP'lerden gelen 80/443 trafiği ufw ile kapatılır. Gerçek origin IP'sinin açık kalması Cloudflare korumasını atlatır.

**Deploy (🔲):** `git push` → nodeDE'de `git pull --ff-only` → `fikrimdir-restart`. Yeni sürümde `fikrimdir-restart` şunları yapar: venv güncelleme, migration, sağlık kontrolü ve başarısızlıkta önceki commit'e rollback. Mevcut sürümdeki `git checkout -- .` takip edilmeyen dosyaları temizlemez ve rollback yoktur.

---

## 6. Zincir (Özel Blockchain)

**Dürüst çerçeve:** Yalnızca bizim işlettiğimiz bir zincir üçüncü taraflara zaman kanıtı olmaz, çünkü geçmişi yeniden yazabiliriz. Güvenilirliği **dış çıpa** ve **bağımsız tanık** sağlar. Bu yüzden zincir, doğrulanabilir bir append-only ledger (Merkle ağaçlı hash zinciri) olarak tasarlanır ve sıfır maliyetle dışarıya çıpalanır.

**Yapı (🔲):**
```
entry: { idea_id, user_ref, text_sha256, image_sha256, url_sha256[], salt_commit, t }
block: { height, prev_hash, merkle_root, ts, signer_pub, sig }   hash = SHA-256(kanonik serileştirme)
```

**Kurallar:**
1. **Zincirde yalnızca hash vardır.** Metin PG'de, görsel node102'de durur. KVKK/GDPR silme hakkı için içerik silinir, hash kalır ve kimseyi tanımlamaz.
2. **Tek yazıcı:** nodeDE'deki `fikrimdir-ledger`. PG advisory lock ile fork engellenir. Bloklar ≈10 dakikada bir veya N kayıtta üretilir.
3. **İmza:** Ed25519. Anahtar repoda tutulmaz. Genesis bloğu damgalanır.
4. **Tanık (node102):** blokları nodeDE'den **kendisi çeker (pull)**, hash zincirini ve imzayı doğrular, fork görürse reddedip alarm üretir ve başlığı kendi anahtarıyla co-sign eder. nodeDE ele geçirilse bile saldırgan tanıktaki geçmişi yeniden yazamaz.
5. **Dış çıpa (sıfır maliyet):** Blok başlığı günlük olarak OpenTimestamps'e (ücretsiz, Bitcoin'e sabitlenir) ve ücretsiz bir RFC 3161 TSA'ya gönderilir. Bitcoin onayı saatler sürer, bu yüzden kullanıcıya "damga bekliyor" ve "Bitcoin'e sabitlendi" aşamaları gösterilir.
6. **Makbuz:** Kullanıcı blok numarası, Merkle yolu ve çıpa kanıtını JSON olarak indirir. Bizi aradan çıkarıp bağımsız doğrulayabilir.

**Boyut:** kayıt başına ≈300 bayt, yani 1 milyon fikir ≈300 MB.

---

## 7. Görsel Politikası

| Parametre | Değer |
|---|---|
| Hak | Fikir başına 1 görsel ❓ (kullanıcı başına 1 alternatifi açık karar) |
| Kabul edilen türler | JPEG, PNG, WebP (dosya imzası kontrol edilir) |
| Yükleme limiti | 8 MB dosya, en fazla 24 MP (decompression bomb koruması) |
| Saklanan biçim | WebP, en fazla 1920×1080'e sığdırılmış (büyütme yok), kalite ~80 |
| Hedef boyut | 150–400 KB. Sert üst sınır 1 MB (kalite kademeli düşürülür) |
| Gizlilik | EXIF ve metadata silinir |
| Kimlik | Dönüştürülmüş dosyanın SHA-256'sı. Orijinal saklanmaz, kullanıcıya açıkça söylenir |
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
| Zincir dosyaları | tanık anlık çeker + saatlik restic | günlük | ≤10 dakika |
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
| node102 | Görseller ve zincir node2'den geri yüklenir, tanık yeniden kurulur | birkaç saat |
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
- Tanık ile nodeDE arasındaki blok farkı (height gap)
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
| 1 | Zincirde yalnız hash mi, metin de mi? | Yalnız hash |
| 2 | Görsel hakkı | **Verildi:** fikir başına 1 |
| 3 | nodeDE ↔ node102 kanalı | **Verildi:** yeni WG peer'i (`scripts/wg_mesh_sync.sh`) |
| 4 | node2 kanalı | **Verildi:** B' (WG IP'sinde append-only rest-server, SSH anahtarı yok) |
| 5 | Kayıtta medya URL'sinin içerik hash'i alınsın mı? | Evet (aksi halde damga sadece URL metnini kanıtlar) |
| 6 | RFC 3161 için hangi TSA'lar, çıpa sıklığı | OpenTimestamps + 1 TSA, günlük |
| 7 | Webroot sahipliği | `tucibeyin:2gai`, grup yazma (`bootstrap_nodeDE.sh` ayarlar, onayınızla) |
| 8 | Yedek sıklığı | PG ve yapılandırma saatlik |
| 9 | WG topolojisi | **Verildi:** A (gruplar + iki köprü: nodeMonitor, node2), §18 |

---

## 13. Uygulama Sırası ve Hazır Dosyalar

| # | Adım | Dosya | Durum |
|---|---|---|---|
| 1 | Repo şablonları, unit'ler, scriptler | bu dizin | ✅ hazır ve commit'li |
| 1b | **nodeDE nginx izin listesi** (ÖNCE, `git pull`'dan önce): `nginx-fikrimdir.conf` canlıya uygulanır, `nginx -t` ve reload | `nginx-fikrimdir.conf` | ✅ canlıda uygulandı (2026-12-18); canlı dosyaya yalnızca son `location /` bloğu değiştirilerek yama yapıldı, `/api/` henüz yok |
| 2 | nodeDE: dizinler, secret'lar, PG rolü ve db, `redis-fikrimdir`, unit kurulumu | `scripts/bootstrap_nodeDE.sh` | ✅ canlıda (2026-12-18): PG rol/db, `redis-fikrimdir` (ACL doğrulandı), unit'ler kurulu ama enable değil |
| 3 | WG peer'leri nodeDE ↔ node102, nodeDE ↔ node2, node102 ↔ node2 (+ufw 8211, 8300, node2 `insert` 8200) | `scripts/wg_mesh_sync.sh` | ✅ canlıda (2026-12-18): 3 çift eşleşti, nodeMonitor `.99:3100` probu geçti, node2 `deny` kuralları `insert` ile önde |
| 4 | node102: dizinler, tanık anahtarı, unit kurulumu (**ön koşul:** repo klonu) | `scripts/bootstrap_node102.sh` | 🔲 |
| 5 | Secret aktarımı (boru) | `scripts/push_secrets_local.sh` (yerel `secrets.env` kaynak) | 🔲 kısmen: nodeDE ve node102 `/etc/fikrimdir` dosyaları yazıldı; node2 `restic.pass` (bakım) `sync_secrets.sh` ile bekliyor |
| 6 | node2: WG IP'sinde append-only rest-server, htpasswd, unit'ler (SSH anahtarı yok) | `scripts/setup_node2_offsite.sh` | ✅ canlıda (2026-12-18): rest-server `10.10.0.2:8200`, kimliksiz 401 (nodeDE ve node102); bakım timer'ı ilk yedekten sonra |
| 7 | Uygulama kodu: API, görsel pipeline, ledger, blob servisi (`services/blob`), tanık (`services/witness`) | `backend/`, `services/` | 🔲 yazılmadı |
| 8 | Çıpalama worker'ı (OpenTimestamps, RFC 3161) | `backend/app/anchor/` | 🔲 |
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
- Başlangıç sırası: `redis-fikrimdir` → `postgresql` → `fikrimdir-ledger` → `fikrimdir-api` → `fikrimdir-worker` (`After=` ve `Requires=` ile).
- `fikrimdir-ledger` **tek örnek** çalışır (`ConditionPathExists` ve PG advisory lock). İki örnek asla çalıştırılmaz.
- Restart sırası: önce `fikrimdir-api` ve `fikrimdir-worker`, `fikrimdir-ledger` yalnızca ledger kodu değiştiğinde. Ledger yeniden başlarken yazılmamış kayıtlar kuyrukta kalır, kayıp olmaz.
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

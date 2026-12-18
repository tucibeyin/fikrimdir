# fikrimdir — Claude Çalışma Kılavuzu

fikrimdir.com, kullanıcıların fikirlerini paylaştığı ve fikir metni ile görselinin **özel bir hash zinciriyle zaman damgalandığı** platformdur.
Kullanıcı bize metin ve medya URL'leri besler, medya kendi yerinde kalır. Fikir başına 1 görsel biz saklarız.
Stack: **FastAPI/Python 3.13**, **PostgreSQL 17**, **Redis 8**, **nginx**, **restic**.

> Durum: **tasarım aşaması (V1.0 taslak).** Canlıda yalnızca statik landing çalışır. Bu dizindeki `01_architecture.md` hedef mimariyi ve doğrulanmış mevcut durumu içerir, işaretleri: ✅ mevcut · 🔲 planlanan · ❓ onay bekleyen.

---

## Tek Kaynak Kuralı

**Sistem mimarisine, node, ağ, servis ve yedek yapılandırmasına dair her şey `deploy/scale/V1.0/` altındadır.**

```
deploy/scale/V1.0/
├── 01_architecture.md   ← TEK doküman: mimari, yığın, secret, deploy/rollback, systemd (önce bunu oku)
├── CLAUDE.md            ← bu kılavuz
├── cluster.yaml         ← topoloji (SSOT)
├── nodeDE/              ← systemd unit'leri, env/redis şablonları, tier-2 yedek scripti
├── node102/             ← blob, tanık, tier-2 yedek unit'leri
├── node2/               ← offsite rest-server ve bakım unit'leri
├── scripts/             ← bootstrap_*, wg_mesh_sync, sync_secrets, setup_node2_offsite, pull_secrets_local, gen_secrets_local, push_secrets_local (hepsi varsayılan DRY-RUN)
└── fikrimdir-restart.sh, nginx-fikrimdir.conf
```

**Bu dizinde yalnızca `01_architecture.md` ve `CLAUDE.md` bulunur; başka `.md` dosyası eklenmez**, bilgi `01_architecture.md` içine konsolide edilir.

Mimari bir karar değiştiğinde **aynı değişiklikte** `01_architecture.md` ve ilgili `cluster.yaml` güncellenir. Doküman ile canlı durum ayrışmamalıdır.

**Secret'lar git'e girmez.** `.env`, imza anahtarı, restic parolaları ve WG private key'leri repoda yer almaz. Repoda yalnızca `*.template` dosyaları durur.

**Yerel secret kopyası:** `deploy/scale/V1.0/secrets.env` (chmod 600, `.gitignore`'da) fikrimdir'in tüm secret'larının yerel yedek kopyasıdır. Yeni bir secret üretilince bu dosyaya da işlenir (`scripts/pull_secrets_local.sh --apply`, değerler ekrana basılmaz). Dosya asla commit edilmez, içeriği sohbette gösterilmez. Şablon: `secrets.env.template`.

---

## Node'lar

| Node | SSH | WG IP | Rol |
|------|-----|-------|-----|
| nodeDE | `ssh nodeDE` | 10.10.0.21 | Ön yüz ve uygulama (nginx, FastAPI, PG, Redis, ledger, worker) |
| node102 | `ssh node102` | 10.10.0.102 | Görseller, zincir tanığı, tier-1 yedek |
| node2 | `ssh node2` | 10.10.0.2 | Tier-2 offsite yedek (RAID-1). **teqlif prod node'u** |
| nodeMonitor | `ssh nodeMonitor` | 10.10.0.99 | İzleme |

**node101 teqlif'indir.** fikrimdir ile ilgisi yoktur, buna dokunulmaz.
Repo yolu nodeDE'de `/var/www/fikrimdir.com`.

---

## Kimlik Kuralı

- **OS düzeyi: her şey `tucibeyin` kullanıcısıyla** (SSH, systemd `User=tucibeyin`, dosya sahipliği). Yeni OS kullanıcısı oluşturulmaz.
- **Yazılım düzeyi: kimlik `fikrimdir`'dir.** PG rolü ve veritabanı `fikrimdir`, Redis ACL kullanıcısı `fikrimdir` (özel örnek `redis-fikrimdir`, unix socket).
- `tucibeyin` şifresiz sudo yetkilidir. Bu yüzden fikrimdir systemd unit'lerinde `NoNewPrivileges=true`, `ProtectSystem=strict`, `ProtectHome=true`, `PrivateTmp=true`, `ReadWritePaths=` ve `MemoryMax=` zorunludur.

Sabit adlar: API `127.0.0.1:8210`, servisler `fikrimdir-api`, `fikrimdir-worker`, `fikrimdir-ledger`, `redis-fikrimdir`. Secret dizini `/etc/fikrimdir/` (`tucibeyin`, 700; `fikrimdir.env`, `*.pass`, anahtarlar). Webroot'ta secret tutulmaz. Backup repo adı `fikrimdir-restic` (node2) ve `fikrimdir` (node102).

---

## Deploy Workflow — ZORUNLU

```
1. Değişikliği lokalde yap
2. git push
3. İlgili node'da: cd /var/www/fikrimdir.com && git pull --ff-only   (nodeDE'de GitHub anahtarı `2gai`'nindir:
   `sudo -u 2gai git -c safe.directory=/var/www/fikrimdir.com pull --ff-only`; node102'de `tucibeyin` kendi anahtarıyla çeker)
4. fikrimdir-restart (yeni sürümde migration, sağlık kontrolü ve rollback içerir)
```

**nginx izin listesi (canlıda uygulandı, 2026-12-18):** nodeDE'de webroot bir git checkout'udur. Canlı nginx'te `fikrimdir-allowlist-v1` işaretçisi yoksa nodeDE'de `git pull` veya `fikrimdir-restart` çalıştırılmaz (deploy/, backend/, *.md internetten okunur hale gelir). Detay: `01_architecture.md` §9-7 ve §11.

**SCP YASAK.** İstisnalar: (1) git'e girmeyen secret'lar, bunlar `scripts/sync_secrets.sh` ile ssh borusundan taşınır, ekrana yazılmaz ve diske inmez; (2) node2'de repo klonu olmadığı için `node2/systemd/*` unit'leri, commit edilmiş halleriyle `setup_node2_offsite.sh` tarafından kurulur. Config dosyaları repodan `git pull` ile gelir. Canlı config'de secret varsa dosya baştan yazılmaz, `sed` ile yalnızca değişen satır güncellenir.

---

## Canlı Sunucu Kuralları

nodeDE, node102 ve node2 **paylaşımlıdır**. Başka projeler (nazar, vetaris, yonned, mottosoft, teqlif ve diğerleri) aynı makinelerde çalışır.

1. **Salt okunur inceleme serbesttir** (`ls`, `cat`, `systemctl status`, `ss`, `ufw status`, `journalctl`). Yazma, kurma, restart, ufw, WG, PG/Redis rol ve DB değişikliği, `projects.conf` düzenleme gibi **her değiştirici işlem için kullanıcıdan açık onay alınır**. Bir önceki onay sonraki işlemi kapsamaz.
2. **Başka projenin servisine, dizinine, veritabanına, repo'suna ve timer'ına dokunulmaz.** Yalnızca eklemeli (additive) değişiklik yapılır.
3. **WG ve nodeMonitor:** nodeMonitor üzerindeki 2gAI her node'a WG üzerinden erişebilmelidir. Bu erişimi kesebilecek hiçbir değişiklik yapılmaz: mevcut peer ve ufw kuralları (özellikle `10.10.0.99`'a ait olanlar) silinmez/değiştirilmez, yeni peer'lerde AllowedIPs yalnızca `/32` olur, her WG değişikliğinden önce ve sonra `10.10.0.99:3100` probu yapılır, başarısızsa geri alınır. nodeMonitor ve node2 tüm gruplarla eşli köprü node'lardır (`01_architecture.md` §18). teqlif node'larıyla doğrudan eşleştirme yapılmaz, teqlif mesh'ine dokunulmaz. Hiçbir node'a blanket `allow in on wg0` kuralı eklenmez, kurallar kaynak IP ve port bazlıdır. node2'de blanket kural [2] (`10.10.0.0/24`) nedeniyle yeni peer'ler için önce özel `allow`, sonra `deny` kuralı **ufw insert** ile eklenir.
4. WG config'ine ve ufw'ye dokunan işlemde önce mevcut durum kaydedilir, değişiklikten sonra tünel ve nodeMonitor erişimi doğrulanır.
5. **node2 teqlif prod'udur.** Orada yalnızca `/project/2g/backups/fikrimdir-restic` ve onaylı fikrimdir servisi bulunur. teqlif, mail ve diğer yedek dizinlerine dokunulmaz. Yedek işleri `ionice -c3` / `Nice=19` ile çalışır.
6. Yedek depolarında **silme yetkisi nodeDE'ye verilmez.** Prune ve check işleri depo node'unda yerelde çalışır.

---

## Scriptler

Tüm `scripts/*.sh` **varsayılan olarak dry-run**'dır, `--apply` olmadan hiçbir şey değiştirmez. Önce dry-run çıktısı kullanıcıya gösterilir, onaydan sonra `--apply` çalıştırılır. Yeni script aynı kalıbı (`_common.sh`: `step`, `parse_apply`) kullanır. Silme komutlarında değişken her zaman `${VAR:?}` ile korunur.

---

## Secret Hijyeni

- Secret içeren dosyaları (`secrets.env`, `.env`, `restic.env`) okurken değerleri **maskele** ve maskeleme deseni `PASS`, `PASSWORD`, `KEY`, `TOKEN`, `SECRET` içeren **tüm** anahtarları kapsasın. Kısmi eşleşmeye güvenme (`REST_PASS` kolayca kaçar).
- Secret'ı sohbet çıktısına, commit mesajına veya log'a yazma. Sızarsa kullanıcıya hemen bildir ve parolanın yenilenmesini öner.
- Yeni anahtarlar `from=<kaynak IP>` ve `restrict` seçenekleriyle sınırlandırılır.

---

## Zincir Değişmezleri (bozulmaz)

1. **Zincirde yalnızca hash vardır.** Fikir metni, görsel ve kişisel veri zincire yazılmaz (KVKK silme hakkı).
2. **Append-only:** Blok ve kayıt güncellenmez, silinmez. Düzeltme yeni kayıtla yapılır.
3. **Tek yazıcı** (`fikrimdir-ledger`) ve PG advisory lock. Çift yazıcı fork üretir.
4. **Kanonik serileştirme** sabittir. Format değişikliği sürüm alanıyla yapılır, eski bloklar yeniden hesaplanmaz.
5. **Tanık çeker, nodeDE itmez.** node102 blokları kendisi alır ve doğrular. Fork görürse reddedip alarm verir.
6. **İmza anahtarı repoda yoktur** (`/etc/fikrimdir/ledger_ed25519`, chmod 600).
7. Dış çıpa (OpenTimestamps ve RFC 3161) tek başına yeterli sayılmaz ama silinmez. Çıpa kanıtları saklanır.
8. Dil kuralı: sistem bir **varlık ve zaman kanıtı** üretir. Yasal patent tescili gibi sunulmaz.

---

## Görsel Kuralları

Fikir başına 1 görsel. Girdi 8 MB ve 24 MP üstünde reddedilir. Sadece JPEG/PNG/WebP (dosya imzasıyla). Worker'da WebP'ye, en fazla 1920×1080'e (büyütmeden) dönüştürülür, EXIF silinir, sert üst sınır 1 MB. Kimlik dönüştürülmüş dosyanın SHA-256'sıdır. Orijinal saklanmaz. Kullanıcının verdiği URL'yi çeken kod SSRF'e karşı kısıtlıdır (yalnız http/https, özel ve WG aralıkları engelli, boyut, süre ve yönlendirme limiti).

---

## Yazı ve Commit Dili

Doküman ve commit mesajları **Türkçe**dir. Commit biçimi mevcut geçmişteki gibi: `feat(landing): …`, `chore(deploy): …`, `copy(hero): …`. Commit ve push yalnızca kullanıcı istediğinde yapılır.

---

## Bu Aşamada Henüz Uygulanmamış Olanlar

Repoda şablonlar ve scriptler hazır ama **canlıda çalıştırılmadı**: fikrimdir PG rolü ve DB, `redis-fikrimdir`, unit'ler, `/api` nginx proxy bloğu, nodeDE ↔ node102 WG peer'i, node2 offsite servisi. **Henüz yazılmadı:** `backend/` (API, görsel pipeline, ledger), `services/blob`, `services/witness`, çıpalama worker'ı. Verilen kararlar: WG topolojisi A (gruplar + nodeMonitor/node2 köprüleri), node2 kanalı B' (WG IP'sinde append-only rest-server, SSH anahtarı yok), fikir başına 1 görsel. Kalan açık kararlar `01_architecture.md` §12'dedir. Uygulama sırası ve her adımın durumu §13'tedir, bir adım canlıya alınınca orası güncellenir.

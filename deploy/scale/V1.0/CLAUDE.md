# fikrimdir — Claude Çalışma Kılavuzu

fikrimdir.com, kullanıcıların fikirlerini paylaştığı ve fikir metninin **özel bir defterde (zincirde) zaman damgalı yazıldığı**, sahibinin cüzdan dosyasında durduğu, imzayla güncellenip devredilebildiği platformdur. Görsel zincirde hash olarak yer alır.
Kullanıcı bize metin ve medya URL'leri besler, medya kendi yerinde kalır. Fikir başına 1 görsel biz saklarız.
Stack: **Go** (zincir `chain/`, `fkmd`, `fkm`, WASM cüzdan), **FastAPI/Python 3.13**, **PostgreSQL 17**, **Redis 8**, **nginx**, **restic**.

> Durum: **mainnet canlıda** (zincir, API, site, izleme, yedek çalışıyor; ayrıntı en altta "Durum ve Devam Rehberi"). `01_architecture.md` hedef mimariyi ve doğrulanmış mevcut durumu içerir, işaretleri: ✅ mevcut · 🔲 planlanan · ❓ onay bekleyen.

---

## Tek Kaynak Kuralı

**Sistem mimarisine, node, ağ, servis ve yedek yapılandırmasına dair her şey `deploy/scale/V1.0/` altındadır.**

```
deploy/scale/V1.0/
├── 01_architecture.md   ← TEK doküman: mimari, yığın, secret, deploy/rollback, systemd (önce bunu oku)
├── CLAUDE.md            ← bu kılavuz
├── cluster.yaml         ← topoloji (SSOT)
├── nodeDE/              ← systemd unit'leri, env/redis şablonları, zincir anlık görüntüsü ve tier-2 yedek scriptleri
├── node2/               ← offsite rest-server ve bakım unit'leri
├── nodeD/               ← madenci node'u: ilk kurulum (firstboot, base, wg_init) ve `deploy_miner.sh`
├── nodeM/               ← dış madenci/seed VPS'i: firstboot, secure, miner, sshd, promtail.yml ve nodeMonitor tarafı betikleri
├── nodeMonitor/         ← ajan, `monitor/` (fikrimdir yığını), `hub/` (merkezi makine yığını) ve kurulum betikleri
├── (repo kökü) backend/ ← FastAPI (clean architecture, `01_architecture.md` §19; testler `pytest`, `ruff`)
├── (repo kökü) frontend/ ← statik web (nginx kökü)
├── (repo kökü) chain/   ← Go zincir kütüphanesi (spec §6; testler: `go test ./...`, nodeD'de çalıştırılır)
├── scripts/             ← ortak ve çok-node'lu betikler; bootstrap_*, wg_mesh_sync, sync_secrets, setup_node2_offsite, pull_secrets_local, gen_secrets_local, push_secrets_local (hepsi varsayılan DRY-RUN)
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
| nodeDE | `ssh nodeDE` | 10.10.0.21 | Ön yüz ve uygulama (nginx, FastAPI API, fkmd seed; PG ve Redis kurulu ama API henüz kullanmıyor) |
| node102 | `ssh node102` | 10.10.0.102 | `fkmd` seed2, tier-1 yedek (ortak altyapı) |
| node2 | `ssh node2` | 10.10.0.2 | Tier-2 offsite yedek (RAID-1). **teqlif prod node'u** |
| nodeD | `ssh nodeD` | 10.10.0.104 | Madenci / compute node'u (yalnızca CPU, port açmaz). Dizin düzeni node1/node2 gibi `/project/fikrimdir/{data,config,logs}` |
| nodeMonitor | `ssh nodeMonitor` | 10.10.0.99 | İzleme |
| node5 | `ssh node5` | 10.10.0.5 | **teqlif ile paylaşımlı.** Bağımsız `fkmd` düğümü + madenci (`CPUQuota=100%`, halka açık 7717/tcp, seed); kurulum `node5/node5_fkmd.sh`; teqlif servislerine dokunulmaz |
| node6 | `ssh node6` | 10.10.0.6 | **teqlif ile paylaşımlı.** Bağımsız `fkmd` düğümü + madenci (`CPUQuota=100%`, halka açık 7717/tcp, üçüncü seed); kurulum `node6/node6_fkmd.sh`; teqlif servislerine dokunulmaz |
| nodeM | `ssh nodeM` | 10.10.0.110 (WG spoke; genel 62.105.221.41) | Dış madenci (`CPUQuota=200%`) + **ikinci halka açık seed** (7717/tcp) + ilk harici hesap. Veri `/fikrimdir/{data,config,logs}`, kod `/www/fikrimdir` (salt okunur deploy key). **nodeM→nodeMonitor erişimi bilinçli KAPALI** (`ufw deny out on wg0`) |

**node101 teqlif'indir.** fikrimdir ile ilgisi yoktur, buna dokunulmaz.
Repo yolu nodeDE'de `/var/www/fikrimdir.com`.

---

## Kimlik Kuralı

- **OS düzeyi: her şey `tucibeyin` kullanıcısıyla** (SSH, systemd `User=tucibeyin`, dosya sahipliği). Yeni OS kullanıcısı oluşturulmaz.
- **Yazılım düzeyi: kimlik `fikrimdir`'dir.** PG rolü ve veritabanı `fikrimdir`, Redis ACL kullanıcısı `fikrimdir` (özel örnek `redis-fikrimdir`, unix socket).
- `tucibeyin` şifresiz sudo yetkilidir. Bu yüzden fikrimdir systemd unit'lerinde `NoNewPrivileges=true`, `ProtectSystem=strict`, `ProtectHome=true`, `PrivateTmp=true`, `ReadWritePaths=` ve `MemoryMax=` zorunludur.

Sabit adlar: API `127.0.0.1:8210`, servisler `fikrimdir-api`, `fkmd` (zincir node'u, `01_architecture.md` §6), `redis-fikrimdir`. Secret dizini `/etc/fikrimdir/` (`tucibeyin`, 700; `fikrimdir.env`, `*.pass`, anahtarlar). Webroot'ta secret tutulmaz. Backup repo adı `fikrimdir-restic` (node2) ve `fikrimdir` (node102).

---

## Geliştirme İlkeleri

- **Dokümanlar her zaman günceldir:** her değişiklikte aynı commit'te `01_architecture.md`, `CLAUDE.md` ve ilgili `cluster.yaml`/`deploy/scale/V1.0/` dosyaları güncellenir.
- **Temiz kod ve temiz mimari:** katmanlar (api → services → domain, infrastructure dışarıda), bağımlılıklar yönü içeri doğru, soyutlama portlarla, testler ağ gerektirmeden (sahte gateway). Kapsam büyütülmez (YAGNI): kullanılmayan altyapı (PG, Redis) koda eklenmez.
- **Endüstri pratikleri:** sürümleri kilitli bağımlılıklar, lint (ruff), test (pytest, `go test`), 12-factor yapılandırma (ortam değişkeni), sağlık/hazırlık uçları, hız sınırı, ayrıntı sızdırmayan hata yanıtları.
- **Akış:** geliştirme lokalde, `git push` ile GitHub'a, node'larda `git pull` ile. Monorepo, her node'da klon `/var/www/fikrimdir.com`; node'lar işgal edilmez, düzenli dizin yapısı (`/project/fikrimdir/{data,config,logs}`, `/etc/fikrimdir`, `/var/lib/fikrimdir`) korunur. Sık ve küçük commit'ler.

## Deploy Workflow — ZORUNLU

```
1. Değişikliği lokalde yap
2. git push
3. nodeDE'de: fikrimdir-restart   (git fetch/reset'i çağıran kullanıcının (tucibeyin veya 2gai) GitHub anahtarıyla yapar, venv günceller, migration varsa çalıştırır,
   fikrimdir-api'yi yeniden başlatır, /api/health ile doğrular, başarısızlıkta önceki commit'e geri alır, nginx'i reload eder)
   Diğer node'larda: cd /var/www/fikrimdir.com && git pull --ff-only
   GitHub erişimi: her node'da `tucibeyin` (ve nodeDE/node102/nodeD'de `2gai`) kendi SSH anahtarıyla çeker (`~/.ssh/config` Host github.com). nodeDE'de tucibeyin'in anahtarı repo deploy key'i (salt okuma). nodeDE checkout'u `tucibeyin:2gai`, setgid, `g+rw`, `core.sharedRepository=group`; tucibeyin `2gai` grubundadır.
4. Yalnızca nginx yapılandırması değiştiyse: nginx-fikrimdir.conf canlı dosyaya yansıtılır (yedek alınarak, `nginx -t` sonrası reload)
```

**Çok dillilik (tr/en/de/ru/ar):** ayrıntı `01_architecture.md` §19. Kısa metinler `docs/i18n/*.json` (anahtar kümeleri eşit olmalı), sayfa iskeletleri `docs/pages/*.tmpl.html` (ana sayfa, gezgin, cüzdan, 404; `frontend/index.html` vb. ÜRETİLİR, elle düzenlenmez), belgeler `docs/<ad>.<dil>.md`; `build_site.py` hepsini üretir. Yalnız fikrimdir/telif/patent çevrilmez. `indir.*.md` özet tablosu 5 dosyada güncellenir. Tüm belgeler (protokol, telif, patent, kurucu fikir, indir, howto: tek örnek fikir üzerinden örnekli kullanım kılavuzu; kimlik, API yanıtları ve `fkm verify-proof` çıktısı gerçek ağdan alınmıştır, komut bayrakları `chain/cmd/fkm/main.go` ile eşleşmelidir) 5 dilde; sayılar/formüller Türkçe kaynaktan alınır (`i18n.localize_math` Türkçe `\text{}` etiketlerini çevirir), yeni bir `\text{}` kelimesi için `MATH_TOKENS` genişletilir. nginx'te `add_header` kalıtım tuzağına dikkat (özel `location`larda ortak başlıkları yinele).

**Belge sayfaları:** `docs/*.tr.md` değişince `python3 docs/build_site.py` (gerek: `pip install markdown` ve `docs/tools`ta `npm install`; formüller KaTeX ile derleme anında statik HTML olur, grafikler `docs/tools/charts.py`den gelen SVG'dir, `frontend/assets/katex/` yerel kopyadır) çalıştırılır; iki coin whitepaper'ı (`whitepaper-telif`, `whitepaper-patent`) de bu yolla üretilir; `frontend/whitepaper.html`, `kurucu-fikir.html` ve ham `.md` kopyaları commit'e girer. Ana sayfanın Tailwind CSS'i derlenmiştir (`frontend/assets/site.css`; `index.html` sınıfları değişince `cd docs/tools && npm run css`, CDN kullanılmaz). Tüm sayfaların üst/alt bilgisi TEK yerde tanımlıdır (`docs/chrome.py` `HEADER`/`FOOTER`; sayfa gövdesinde `<!--sc:header-->…<!--/sc:header-->` ve `sc:footer` işaretçileri); `build_site.py` bunları ve CSS sürümlerini (`?v=özet`; Cloudflare `/assets/` 7 gün önbellekler) tüm `frontend/*.html` sayfalarına uygular, yeni sayfaya iki işaretçi konur. `build_site.py` ayrıca `llms-full.txt` (tüm belgelerin ham metni) üretir. `llms.txt`, `robots.txt`, `sitemap.xml` elle güncellenir. **Repo HERKESE AÇIKTIR (2026-12-22, MIT; kullanıcı kararı: geçmişiyle birlikte, saklanacak bir şey yok).** Bu yüzden: secret, parola, anahtar, kurtarma ifadesi, jeton ASLA commit edilmez (geçmişten silinemez); `CLAUDE.md`, `01_architecture.md` ve `work.md` herkesçe okunur, bunlara iç kural ya da özel not yazılmaz; her push yayınlanmış olur. Ana dal korumalıdır (zorla yazma ve silme kapalı); yazma yetkisi yalnız sahibindedir, dış katkılar pull request ile gelir ve sahibi onaylamadan birleşmez. Sitede alt bilgi, indirme sayfası ve `llms.txt` kaynağa bağlanır.

**İndirmeler:** `fkmd`/`fkm` ikilileri git'e girmez; nodeD'de derlenip (5 platform, `01_architecture.md`/`work.md`) nodeDE'de `/var/lib/fikrimdir/indir/` altına ssh borusuyla konur, nginx `/indir/` ile sunar (`/var/www` yalnız proje kodu içindir; `/var/lib/fikrimdir` dizinine nginx için yalnız `o+x` geçme izni vardır, alt dizinler 750). Özetler `docs/indir.tr.md` içindedir.

**Web güvenliği (2026-12-22):** (1) Sunucu bloğunda ortak başlıklar: HSTS (`includeSubDomains`), nosniff, `X-Frame-Options`, Referrer-Policy, Permissions-Policy (kamera/mikrofon/konum/ödeme/usb kapalı), COOP `same-origin` ve sıkı site CSP'si (`script-src 'self'`, satır içi betik YOK; dış kaynak yalnız Google Fonts ve cdnjs FontAwesome, FontAwesome bağlantısı SRI'lıdır). Yeni sayfada satır içi `<script>`/`onclick=` kullanılmaz, betik `assets/js/*.js`e konur. CSP'yi değiştirince tarayıcıda ihlal denetlenir (headless Chrome + DevTools protokolü; yalnız `--dump-dom` ihlal yakalamaz). (2) Girdi doğrulama: backend yol parametrelerini regex ile doğrular (`HEX32`, `ADDRESS`), `/api/rpc` yalnız izinli beş uca vekildir; arayüzler veriyi `textContent` ile basar, `innerHTML` yalnız `doc.js`te ve aynı kaynaktan gelen belge içeriği için. (3) **Sürüm imzası:** indirilen `SHA256SUMS` dosyası ed25519 ile imzalanır (`ssh-keygen -Y sign -n fikrimdir-release`; özel anahtar yalnız yerel `secrets.env` `FKM_RELEASE_SIGN_KEY_B64`, açık anahtar `docs/indir.tr.md` ve `/indir/allowed_signers`). Yeni sürümde: nodeD'de derle → `SHA256SUMS` üret → yerelde imzala → ikililer, `SHA256SUMS`, `SHA256SUMS.sig` nodeDE `/var/lib/fikrimdir/indir/` altına ssh borusuyla → `docs/indir.tr.md` özet tablosunu güncelle. (4) Oltalama: sitede ve cüzdanda "kurtarma ifadesini kimse istemez, tek adres fikrimdir.com" uyarısı; posta SPF `-all` + DKIM + DMARC.

**Origin koruması:** nodeDE'de 80/443 başka projelerle paylaşımlıdır (nazar, thevetaris Cloudflare arkasında DEĞİL), bu yüzden ufw ile kısıtlanmaz; fikrimdir.com sunucu bloklarında `if ($fikrimdir_via_cf = 0) { return 403; }` vardır (geo: `nodeDE/nginx-fikrimdir-cf-only.conf` → `/etc/nginx/conf.d/`, Cloudflare/yerel/WG kaynakları 1; Cloudflare aralıkları değişirse güncellenir).

**Botlar ve LLM'ler için:** `/zincir` betiksiz canlı özettir (backend `app/api/summary_page.py`; kabuğu `build_site.py`nin ürettiği `frontend/zincir.shell.html`, nginx bunu SUNMAZ); `Accept: text/markdown` isteğine belge sayfaları (`nginx` rewrite → `.md`), ana sayfa (`llms.txt`) ve `/zincir` Markdown döner. Belge sayfalarında teorem kutusu (`.thm`) derleme anında üretilir. IndexNow: içerik değişince `python3 docs/tools/indexnow.py` (anahtar dosyası `frontend/<anahtar>.txt`, herkese açık). `/.well-known/security.txt` elle güncellenir (son kullanma tarihi).

**Sayfa geçişi:** belge sayfaları (`whitepaper*.html`, `kurucu-fikir.html`, `/zincir`) arasında `assets/js/doc.js` yalnızca `main.doc` içeriğini değiştirir (üst/alt bilgi yerinde kalır, `pushState`, geri düğmesi çalışır); betik yoksa her adres tam HTML sayfasıdır (botlar/LLM'ler). Ana sayfa, gezgin ve cüzdan kendi tasarımlarıyla tam yüklenir (Tailwind/koyu tema/katı CSP). Yeni belge sayfası eklenince adres `DOC_PATHS` listesine girer.

**nginx kökü `frontend/`'dir:** nodeDE'de webroot (`/var/www/fikrimdir.com`) bir git checkout'udur, nginx yalnızca `frontend/` klasörünü sunar. Canlı nginx'te `fikrimdir-frontend-v1` işaretçisi yoksa nodeDE'de `git pull` veya `fikrimdir-restart` çalıştırılmaz (backend/, deploy/, *.md internetten okunur hale gelir). Detay: `01_architecture.md` §9-7 ve §19.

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
7. **nodeM paylaşımlı değildir** (yalnız fikrimdir; kullanıcının dış VPS'i). Yine de: nodeM→nodeMonitor yönü **yalnız Loki push (10.10.0.99:3100/tcp)** ile açıktır, geri kalanı kapalı kalır: nodeM'de `ufw deny out on wg0` ve **nodeMonitor'de** `10.10.0.110` için allow 3100 + deny (blanket kuraldan önce) silinmez/gevşetilmez, WG'de nodeM'e başka peer eklenmez; **nodeM'e dışarıdan parola/root ssh denemesi yapılmaz** (crowdsec 4 saat banlar; ban olursa `ssh -J nodeD nodeM` ve `cscli decisions delete --ip <ip>`); sshd sertleştirmesi (root ve parola ssh kapalı) bozulmaz; halka açık portlar yalnız 22 ve 7717.
8. **nodeMonitor'de sudo parolalıdır:** orada yazma gerektiren her adım için script `~/` altına kopyalanır, **kullanıcı** `sudo bash` ile çalıştırır (ajan sudo parolasını bilmez ve atlatmaya çalışmaz). Örnek: `nodeMonitor/install.sh`, `nodeM/nodeMonitor_add_nodeM.sh`. Her projenin kod klonu `/www/{proje}`'dedir (nodeMonitor'da `/www/fikrimdir`; `git pull --ff-only`, ardından kullanıcı `sudo bash deploy/scale/V1.0/nodeMonitor/install.sh` çalıştırır); dosyalar scp ile taşınmaz, ayrı dizin açılmaz.
9. **Proje başına ayrı izleme yığını:** nodeMonitor birden çok projeyi izler; projeler karıştırılmaz. fikrimdir'in `fikrimdir-prometheus`/`fikrimdir-alertmanager` yığını (`nodeMonitor/monitor/`, `install_monitor.sh`) yalnız `@fikrimdir_bot`'a yazar; teqlif yığınlarına (include, ortak alıcı, etiketle yönlendirme) dokunulmaz. Makine durumu ayrı merkezi `nodemonitor-hub` yığınındadır (`nodeMonitor/hub/`, `install_hub.sh`); proje yığınları yalnız proje alarmı taşır.
10. **Temizlik zorunludur:** her kurulum/betik işi bitince kendi geçici dosyalarını siler (`/tmp` derlemeleri, `~/` altına konan betikler, kurulum paketi, eski/geri alınmış yapılandırma kalıntıları). Root gerektirenler ilgili kurulum betiğinin içinde temizlenir (idempotent). İş bitince kalıntı taraması yapılır; başkasının dosyasına dokunulmaz.

11. **Node'a özel her şey o node'un klasöründedir** (`nodeDE/`, `nodeD/`, `nodeM/`, `node2/`, `nodeMonitor/`): betik, unit, yapılandırma. `scripts/` yalnız birden çok node'u ilgilendiren ortak araçları (`_common.sh`, `wg_mesh_sync`, secret araçları, `deploy_fkmd`) tutar.

---

## Scriptler

Tüm `scripts/*.sh` **varsayılan olarak dry-run**'dır, `--apply` olmadan hiçbir şey değiştirmez. Önce dry-run çıktısı kullanıcıya gösterilir, onaydan sonra `--apply` çalıştırılır. Yeni script aynı kalıbı (`_common.sh`: `step`, `parse_apply`) kullanır.

**nodeM scriptleri** (`nodeM/`, nodeM'de root; `ssh nodeM 'sudo bash -s -- [--apply]' < script`): `nodeM_firstboot.sh` (hostname, `tucibeyin`+`2gai` şifresiz sudo, 3 GB swap, btop/curl, `/fikrimdir`, ufw; sshd sertleştirmesi ayrı adım), `nodeM_secure.sh` (WG spoke, ufw yön kuralı, node_exporter, crowdsec), `nodeM_miner.sh <fkm1…> <ikili>` (fkmd + halka açık seed). nodeMonitor tarafı: `nodeM/nodeMonitor_add_nodeM.sh` (kullanıcı çalıştırır). Telegram izleyici: `nodeMonitor/` (`agent.py`, `fikrimdir-agent.service`, `install.sh`, `install_monitor.sh`, `monitor/`). Silme komutlarında değişken her zaman `${VAR:?}` ile korunur.

---

## Secret Hijyeni

- Secret içeren dosyaları (`secrets.env`, `.env`, `restic.env`) okurken değerleri **maskele** ve maskeleme deseni `PASS`, `PASSWORD`, `KEY`, `TOKEN`, `SECRET` içeren **tüm** anahtarları kapsasın. Kısmi eşleşmeye güvenme (`REST_PASS` kolayca kaçar).
- Secret'ı sohbet çıktısına, commit mesajına veya log'a yazma. Sızarsa kullanıcıya hemen bildir ve parolanın yenilenmesini öner.
- Yeni anahtarlar `from=<kaynak IP>` ve `restrict` seçenekleriyle sınırlandırılır.
- Yeni cüzdan üretirken kurtarma ifadesi **ekrana ve sohbete yazılmaz**: `fkm new` çıktısı geçici dosyaya alınır, adres ayıklanır, parola ve 24 kelime doğrudan yerel `secrets.env`'ye yazılır, geçici dosya `shred` edilir (nodeM ödül cüzdanı `FKM_NODEM_*`, harici hesap `FKM_USER1_*` böyle üretildi). Kullanıcı sohbete token/parola yapıştırırsa hemen `secrets.env`'ye taşı, değerleri tekrar yazma.

---

## Zincir Değişmezleri (bozulmaz)

Zincir **izinsiz, dağınık, PoW tabanlı bir fikir varlık defteridir** (`01_architecture.md` §6: protokol spesifikasyonu, tek kaynak). Uygulama **Go** (`chain/`, `fkmd`, `fkm`).

1. **Fikir (metin + isteğe bağlı görsel/kısa klip + isteğe bağlı ses) işlemin içindedir.** Her sürüm **PRIVATE** (şifreli, **varsayılan**) veya **PUBLIC** (açık metin) yazılır. PRIVATE'ta düz metin zincire, loga veya sunucuya düşmez. Düz metin ≤ **10 KiB UTF-8**, açık not ≤ 512 bayt, görsel/≈1 dk klip (WebM) ≤ **12 MiB ham bayt**, ses ≤ **1 MiB ham bayt**, en çok **16 başvuru** (`refs`: film/dizi gibi fikir derlemeleri); blok ≤ **16 MiB**; 64 KiB üstü işlem hashcash ile değil **ücretle** yazılır (zincir ortamı çözmez; biçim kuralı cüzdan/site katmanındadır: Ogg/Opus, WAV, WebP/JPEG/PNG/GIF/WebM). Ayrı blob deposu yoktur. Kaldırma uygulanmaz.
2. **UTXO ve fikir korunumu:** telif coin Bitcoin benzeri UTXO'dur; her çıktı bir fikir taşıyabilir (`NEW`, `KEEP`, `REVEAL`; `UPDATE` kapalı: bir fikir bir kez yazılır, kalır). Her fikrin **zincir sayacı** vardır (`counter`, uint64): fikir bir işlemde yer aldığında (KEEP/UPDATE/REVEAL) konsensüs tarafından +1 yapılır; görüntüleme/dinleme zincire yazılmaz. Girdideki her fikir tam bir çıktıda devam eder. Aynı `fikir_id` ikinci kez `NEW` olamaz (replay koruması).
3. **Append-only:** Blok ve işlem güncellenmez, silinmez. Harcanmış çıktıyı tekrar harcayan işlem geçersizdir.
4. **Kimlik ve gizlilik kullanıcının anahtarıdır:** her girdi Ed25519 imzası taşır (ağ magic'i kapsanır). Girdisiz bedava mint hashcash ister; diğer işlemler hashcash **veya** ücret öder. Sunucuda özel anahtar, kurtarma ifadesi veya çözülmüş PRIVATE içerik tutulmaz.
5. **Tek yazıcı yoktur.** Herkes node ve madenci olabilir. fikrimdir.com ağın sahibi değil, seed node'u ve ilk madencisidir. **Madenci ödülü vardır:** telif coin (birim 10⁸ tane, blok ödülü 47.500 TELIF, 210.000 blokta yarılanır, 100'de sabitlenir ve sonsuza kadar sürer (kuyruk emisyonu, sabit arz sınırı yok); çıktıda `scheme` (0=Ed25519, kuantum için ayrılmış) ve `asset` (0=telif, 1=patent) alanları. **Patent coini** (ikinci varlık, sembol PATENT): blok ödülü telifin 1/10'u (4.750, aynı yarılanma, kuyruk 10), her blokta coinbase iki çıktı (telif + patent), kurucu payı 105 milyon; fikir kaydında `class` (0 eser, 1 buluş): buluş yazmak 1 PATENT yakar (`PatentFilingFee`), 20 yıllık süre işareti (`PatentTermBlocks`, yalnız işaret). Telif ve patent yalnızca birim adlarıdır, yasal telif/patent tescili iddiası taşımaz; genesis'te %5 kurucu payı dört dilimde kilitli: 52.500·k. blokta açılır). Değeri piyasa belirler; protokol USD kullanmaz.
6. **Kanonik serileştirme ve parametreler sabittir** (spec §6.1, §6.2; kod `chain/params.go`). Değişiklik `version` alanı ve yeni spec sürümüyle yapılır. Test vektörleri olmadan konsensüs koduna dokunulmaz.
7. **Bitcoin çıpası** (OpenTimestamps, 36 blokta bir; `backend/app/anchor.py`, saatlik timer) güvenlik katmanıdır, silinmez. Bitcoin'de onaylı çıpalar kontrol noktası dosyasına yazılır ve düğümler `fkmd -checkpoints` ile uygular (`chain/checkpoint.go`; kaynak `GET /api/v1/anchors/checkpoints`, düğümler `-checkpoints-url` ile kendileri çeker); kontrol noktasıyla çelişen blok/dal reddedilir. Çıpa kanıtları saklanır ve cüzdan paketine girer.
8. **Anahtar dosyaları ve kurtarma ifadeleri repoda ve sunucuda yoktur.** (Eski `ledger`/`witness` anahtarları kaldırıldı.)
9. Dil kuralı: sistem **kayıtlı sahiplik ve zaman kaydı** üretir. Yasal patent tescili, telif hakkı veya mülkiyet devri gibi sunulmaz (coinin adı **telif**, sembolü **TELIF** yalnızca bir birim adıdır; hukuki telif hakkı anlamı taşımaz) ("zincirde kayıtlı sahip" denir).

---

10. **Konsensüs değişikliği usulü (sert çatal):** kural değişikliği `Params` içindeki bir **aktivasyon yüksekliği** ile yapılır (örn. `StallFixHeight`; mainnet değeri `params.go`'daki `MainnetStallFixHeight`, `mainnet.go`'ya dokunulmaz); aktivasyondan önceki bloklar eski kuralla doğrulanır, böylece mevcut zincir geçerli kalır. Her değişiklik: spec (`01_architecture.md` §6 + sertleştirme tablosu), test vektörü (eski ve yeni kural ayrı test), `go test ./... -race` (nodeD), tüm düğümlere aktivasyondan ÖNCE dağıtım. **Üçüncü sert çatal (sertleştirme):** `MainnetHardenHeight`=400 (ASERT, ücretsiz işlem kotası, sahip anahtarı denetimi; bkz. `01_architecture.md` sertleştirme tablosu). Dağıtım 400'den ÖNCE dört düğümde bitmelidir. **Dördüncü sert çatal (uyarlanabilir ücretsiz hashcash):** `MainnetAdaptiveHeight`=300 (`WorkExtra`, `01_architecture.md` sertleştirme tablosu); dağıtım 300'den ÖNCE dört düğümde bitmelidir. Şu an dış katılımcı yoktur (kullanıcı doğruladı: düğümlerde yalnız kendi 4 düğümümüz bağlı); dış katılımcı çıkarsa çatallar önceden duyurulur.
11. **Düğüm ve depo ilkeleri (2026-12-20 incelemesi):** kalıcı depoya yalnız blok uygulaması yazar (kuru çalıştırmalar `overlayContent` kullanır, blok içeriği tek toplu yazım); depo hatası `ErrStorage`'dır ve bloğu GEÇERSİZ yapmaz; eş cezası yalnız nesnel geçersiz veriye verilir (`benignReject`: yerel saat/disk/yarış/dolu havuz ceza almaz); ebeveyni bilinmeyen blok önce `CheckOrphan` (PoW ve hedef tabanı) sonra sınırlı tampona girer; kanıt doğrulaması ağ parametresi ister (hedef tabanı); cüzdan para seçerken `Coin.SpendableAt` (kilit + olgunluk) kullanır.

**Kod haritası (`chain/`, Go):** `params.go` sabitler, `block.go` başlık/blok/PoW/`Params`, `chain.go` zincir (doğrulama, reorg, `requiredBits`), `state.go` UTXO/fikir durumu ve `ContentStore`, `tx.go` işlem, `crypto.go`, `proof.go`/`bundle.go` kanıt, `node/` (`node.go` düğüm, `p2p.go` ağ, `mempool.go`, `store.go` bbolt, `rpc.go` yerel JSON RPC), `wallet/` (istemci, işlemler, takas), `cmd/fkmd` düğüm, `cmd/fkm` CLI, `cmd/fkmwasm` tarayıcı cüzdanı. Test: `*_test.go` (ağ gerektirmez, `TestParams`).

## Görsel Kuralları

Fikir başına en çok 1 görsel (veya ≈1 dk WebM klip, aynı alan) ve 1 ses, işlemin içinde. Konsensüs yalnızca uzunluğa bakar (görsel/klip ≤ 12 MiB, ses ≤ 1 MiB). Ses cüzdanda Ogg/Opus veya WAV olmalıdır; tarayıcı sesi otomatik çalmaz. **Dönüştürme istemcide yapılır:** 1080p WebP önerilir (tipik 100–400 KB), EXIF silinir. Kullanıcının verdiği URL'yi çeken kod SSRF'e karşı kısıtlıdır (yalnız http/https, özel ve WG aralıkları engelli, boyut, süre ve yönlendirme limiti).

---

## Yazı ve Commit Dili

Doküman ve commit mesajları **Türkçe**dir. Commit biçimi mevcut geçmişteki gibi: `feat(landing): …`, `chore(deploy): …`, `copy(hero): …`. Commit ve push yalnızca kullanıcı istediğinde yapılır.

---

## Durum ve Devam Rehberi

**Canlıda (2026-12-21, yeni genesis; coin telif/TELIF):** mainnet (genesis `chain/mainnet.go`, kimlik `77de00a7…`, 2026-12-21 13:00 UTC, Bitcoin ref. 981060; v2 durma kuralı, UPDATE kapanışı ve sertleştirme kuralları baştan geçerli, ayrı çatal yok; değiştirilemez, `mainnet.go` sabitlerine dokunulmaz). nodeDE: nginx + FastAPI `/api/v1` + `/api/rpc/*` + fkmd seed1 (public 7717). node102: fkmd seed2 + arşiv veri `/mnt/data/fikrimdir/chain` + günlük restic yedeği (node2). nodeD: madenci. nodeMonitor izler. Tarayıcı cüzdanı (`wallet.html`, WASM), gezgin, kanıt paketi (`/api/v1/fikirler/{id}/proof`), kurucu fikir (PUBLIC) zincirde. PG ve Redis nodeDE'de kurulu ama kullanılmıyor (YAGNI).

**2026-12-20 eklemeleri:** (1) **fikrimdir-agent** nodeMonitor'de (`nodeMonitor/`): genel API'yi 60 sn'de bir okur, Telegram `@fikrimdir_bot`'a bildirir (blok 3 saat gelmezse, API/eş sorunu, transfer, yeni fikir/güncelleme/açma, ilk kez görünen adres); gerçek olayla doğrulandı. (2) **nodeM** dış VPS: ikinci madenci (`CPUQuota=200%`) ve ikinci halka açık seed `62.105.221.41:7717`; WG yalnız nodeMonitor'e tek yönlü (§18.4 `01_architecture.md`); crowdsec, node_exporter, root/parola ssh kapalı; kod `/www/fikrimdir`. (3) Genel API: `GET /api/v1/fikirler/{id}/text` (PUBLIC düz metin), ses/görsel adresleri tarayıcıda doğrudan oynar. (4) İlk harici hesap (`FKM_USER1_*`) runik metinli PUBLIC fikir yazdı (blok 35). (5) Kurucu fikir sesli, takma ad **Fuli** (Fuli değişikliği reddedildi, zincir sıfırlanmadı). Dış katılım: `fkmd -net mainnet -data <dizin> -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717` (madenci için `-mine -miner <fkm1…>`).

**2026-12-20 (akşam):** toplu kod incelemesi (9 bulgu) düzeltildi ve dağıtıldı (commit `654acfd`); **sert çatal blok 85'de** (durma kuralı v2, spec §6 ve ek tablo). Merkezi makine botu `nodemonitor-hub` (17 makine, `@node_nodeMonitor_bot`), fikrimdir'e özel izleme yığını, `nodeM/` ve `nodeD/` klasör düzeni. Mevcut fkmd: sha256 `eaef9156…` (dört düğümde aynı; uyarlanabilir hashcash çatalı 300 öncesi dağıtıldı).

**Açık işler:** uyarlanabilir blok sınırı (hard fork; talep doğunca), PG/Redis için gerçek kullanım, gezginde sayaç ve arama, whitepaper eksik bölümleri. İlk telif transferi testi (ödüller 100 blok olgunlaşınca), Grafana'da fikrimdir panosu (isteğe bağlı). **Kurucu cüzdanın 24 kelimesi çevrimdışı yedeklenmelidir** (yerel `secrets.env`, `FKM_WALLET_*`).

**Derleme kuralı (kullanıcı kararı):** TÜM derlemeler (fkmd, fkm, WASM, testler) nodeD'de yapılır ve oradan dağıtılır; yerelde yalnız kod yazılır. Yerel `fkm` CLI nodeD'de `GOOS=darwin GOARCH=arm64` ile derlenip `~/.fkm/bin/fkm` olarak indirilir (özet doğrulamalı). fkmd ikilisi nodeD'den ilgili düğüme (sha256 doğrulamalı) kurulur.

**Sık komutlar:** testler yalnız nodeD'de (`~/chain-dev`, `go test ./... -race`, ≈5 dk); WASM: `scripts/build_wasm.sh --apply`; site/API: `scripts/setup_api_nodeDE.sh --apply`; fkmd ikilisi nodeD'de derlenip ssh borusuyla her node'a (`sha256` doğrulamalı) kurulur, önce seed'ler, sonra madenci. Yerel CLI: nodeD'de `GOOS=darwin GOARCH=arm64 go build ./cmd/fkm`, `FKM_PASSPHRASE` ortam değişkeni, `-rpc https://fikrimdir.com/api/rpc`.

**fkmd dağıtım adımları (sırayla, her düğümde):** nodeD'de `cd ~/chain-dev/chain && go build -trimpath -o ~/chain-dev/bin/fkmd ./cmd/fkmd` (kaynak: yerelden `tar --no-xattrs --exclude=testdata -cf - chain | ssh nodeD 'cd ~/chain-dev && tar -xf -'`, önce `._*` sil); düğüm başına: önce/sonra `10.10.0.99:3100` probu, ikili `ssh nodeD 'cat ~/chain-dev/bin/fkmd' | ssh <node> 'sudo tee /usr/local/bin/fkmd.new'`, sha256 doğrula, `.prev` yedeği, `mv`, `systemctl restart fkmd`, 15 sn sonra `127.0.0.1:7718/status` (yükseklik, eş, mining). **Sıra:** nodeDE, node102 (seed'ler), nodeM, nodeD. **nodeD'nin kendisinde** ssh borusu takılır: ikiliyi `sudo cp ~/chain-dev/bin/fkmd /usr/local/bin/fkmd.new` ile yerelden kur. Doğrulanınca `.prev`/`.new` silinir (temizlik kuralı). nodeDE'ye ssh zaman zaman takılır: `-o ConnectTimeout=20 -o ControlMaster=auto -o ControlPath=/tmp/cm-%r@%h -o ControlPersist=300` ve `timeout`. Site/WASM: `scripts/build_wasm.sh --apply`, commit/push, nodeDE'de `/usr/local/sbin/fikrimdir-restart`, yayındaki `fkm.wasm` özetini `wallet.sha256` ile karşılaştır.

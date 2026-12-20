# fikrimdir — park notu (work.md)

Son güncelleme: 2026-12-20. Yeni oturumda **önce bu dosyayı, sonra** `deploy/scale/V1.0/CLAUDE.md` ("Durum ve Devam Rehberi") ve `README.md` okunur.

## Nerede kaldık
- Mainnet v2 canlı: genesis `69b4282e…` (13:25 UTC, Bitcoin 980800). Coin **HAYAL**, takma ad **Fully**, site fikrimdir.com. Coin/protokol adlarında "IDEA/idea" kalmadı (protokol etiketi `FKM-FIKIR-1`, API `/api/v1/fikirler`).
- Roller: nodeDE ön yüz + API + seed1; node102 seed2 + arşiv veri (`/mnt/data/fikrimdir/chain`) + günlük restic yedeği → node2; nodeD madenci; node2 offsite restic.
- **nodeD madencisi tek çekirdekte kalır** (`CPUQuota=100%`, `Nice=10`): kullanıcının kalıcı kararı. Blok süresi uzun dalgalanır (27 dk+); 2 saat blok gelmezse protokol durma kuralı hedefi kolaylaştırır.
- Kurucu fikir zincirde: PUBLIC, kimlik `6b6de156436f3a0b8e18d5ce0298215791fd6fd6bef64d4d5eca923933fdadc6` (4. blok). Metin `docs/kurucu-fikir.tr.md`.
- **Ses güncellemesi tamamlandı (2026-12-20, ≈blok 5–17 arası):** kurucu fikir artık sesli (53.102 bayt Ogg/Opus, zincirdeki dosya gönderilenle birebir), sayaç 1. Zincir yüksekliği 17'ye ilerledi (tek çekirdekle bloklar 5–35 dk aralıkla geliyor).
- Kurucu cüzdan: tek cüzdan, hem kurucu payı (1,05 milyar HAYAL, kilitli: 52.500·k. blokta açılır) hem madenci ödül adresi. Bilgiler yerel `deploy/scale/V1.0/secrets.env` (`FKM_WALLET_*`), dosya `~/.fkm/wallet.json`. Kullanıcı 24 kelimeyi ve parolayı yedekledi (2026-12-19). Çevrimdışı yedek de alındı (2026-12-20); **`secrets.env` içindeki `FKM_WALLET_*` silinmeyecek, orada kalacak (kullanıcı kararı).**

- Genel API'ye `GET /api/v1/fikirler/{id}/text` eklendi (PUBLIC düz metin; PRIVATE 400). Ses/görsel adresleri CSP `media-src 'self'; img-src 'self'` ile tarayıcıda doğrudan oynar.
- İkinci madenci: şimdilik **yok** (ek madenci merkeziyetsizlik katmaz, yalnız süreklilik; kullanıcı gelince ucuz yedek VPS düşünülür).

- **nodeM ikinci halka açık seed (2026-12-20):** `fkmd -listen 0.0.0.0:7717` + ufw 7717/tcp; dışarıdan (Mac) erişim doğrulandı, RPC yerelde kaldı. Tüm nodeM/WG/güvenlik/ajan işleri `01_architecture.md` (§6.10, §9, §10, §13, §18.4), `CLAUDE.md`, `cluster.yaml`, `README.md` ve `secrets.env.template`'e işlendi. nodeM: 1 GB RAM + 3 GB swap (kullanıcı "4 GB" derken toplamı kastetmiş; eksik bir şey yok). RAM hash hızını artırmaz (Argon2id 16 MiB/iş parçacığı sabit); madenci ≈120 MB kullanır. Fuli denemesi geri alındı (takma ad Fully).
- **nodeM** (2026-12-20): dış VPS 62.105.221.41 (3 vCPU, ≈1 GB RAM+3 GB swap), `ssh nodeM`; WG `10.10.0.110` spoke. Güvenlik nodeDE kalıbı (root/parola ssh kapalı, crowdsec, node_exporter yalnız nodeMonitor'e). **nodeM→nodeMonitor erişimi bilinçli kapalı** (`ufw deny out on wg0`). Madenci çalışıyor (`CPUQuota=200%`, ödül adresi nodeM cüzdanı, bilgiler `secrets.env` `FKM_NODEM_*`, dosya `~/.fkm/nodeM-wallet.json`). WG peer'i nodeMonitor'e eklendi (2026-12-20; el sıkışma, 22 ve 9100 erişimi doğrulandı, nodeM→nodeMonitor kapalı). Repo `/www/fikrimdir` içinde klonlu (GitHub deploy key, salt okunur; güncelleme: `git pull`). **Harici hesap denemesi (2026-12-20):** ayrı cüzdan `~/.fkm/user1-wallet.json` (bilgiler `secrets.env` `FKM_USER1_*`). Runik metinli PUBLIC fikir gönderildi: tx `f64e286f3ab36131611e4ef11e4a8da162b6a561681e8ef5dfba2a29b3938bb1`, fikir kimliği `da70c9efb5508617e75982cf556c93992096bd6d3f8f8bfa827400b57619c469`; **blok 35'e girdi** (fikir sayısı 2); `/text` runik metni zincirden döndürdü: 452 bayt, dosyadaki 453 baytın yalnızca son satır sonu kırpılmış hali (mint `$(cat)` ile verildi), runik karakterler birebir. **Bakılacak:** Telegram'a "yeni fikir" ve "ilk kez görünen adres" bildirimleri geldi mi (kullanıcıya sor). **Sıradaki:** harici hesapla fikir yaz, Telegram "ilk kez görünen adres"i gör, HAYAL transferi ödüller 100 blok olgunlaşınca.

- **Yedek düzeni (2026-12-20, kullanıcı kararı):** sıra nodeDE → node102 HDD (tier-1, `/mnt/data/projects/fikrimdir`) → node2 offsite (`/project/2g/backups/fikrimdir-restic`); proje bazlı. Zincir anlık görüntüsü nodeDE'de (6 saatte bir) tier-1 ve tier-2'ye girer; node102'nin eski günlük chain işi kaldırıldı (yineleniyordu). Saklama: `anchors` ve `chain` SINIRSIZ, `config` 14g/8h/12a/5y, `pg`/`redis` 30 gün (henüz kullanılmıyor); `--skip-if-unchanged` ile yinelenen anlık görüntü yok. Politikanın tek yeri `node2/systemd/fikrimdir-offsite-maint.service`. Diğer projelerin ortak tier-1 saklaması (48s/14g/8h/6a) değiştirilmedi. Restore tatbikatı geçti.
- **nodeM izleme (2026-12-20):** Ayrı fikrimdir-prometheus (9091) + fikrimdir-alertmanager (9095, yalnız @fikrimdir_bot; teqlif'e dokunulmaz) ve promtail (yalnız hata seviyesi → Loki) açık; nodeMonitor'de ufw: 10.10.0.110 için yalnız 3100 + deny (kullanıcı çalıştırdı). Ders: nodeM'e dışarıdan parola denemesi crowdsec banı tetikler (`ssh -J nodeD nodeM`, `cscli decisions delete --ip`).

- **Kullanıcıya not (teqlif):** `/project/teqlif/config/alertmanager.yml` diskte geçersiz (`2gai` alıcısında `__2GAI_...` yer tutucusu); teqlif sahibi gerçek bot değerleriyle düzeltmeli, yoksa yeniden başlatmada Alertmanager açılmaz. teqlif Prometheus'u nodeDE/node102/nodeD'yi de kazıyor, o alarmlar teqlif botuna gidiyor (sonra karar).
- **Temizlik kuralı (2026-12-20):** her kurulum/betik işi bitince kendi geçici dosyalarını (`/tmp`, `~/` kopyaları, eski unit/dizin kalıntıları) siler; sudo gerektirenler kurulum betiğinin içinde temizlenir.

- **Merkezi makine botu (✅ 2026-12-20):** `nodemonitor-hub` (Prometheus 9092 + Alertmanager 9096, bot `@node_nodeMonitor_bot`, token/chat `NODEMONITOR_TG_*` yerel `secrets.env`'de) 17 makinenin tamamı up; fikrimdir yığını yalnız `AgentStale` taşır; teqlif'e dokunulmadı. Kurulum paketleri silindi.
- **Klasör düzeni (2026-12-20, kullanıcı kararı):** node'a özel her şey o node'un klasöründe (`nodeD/`, `nodeM/`, `nodeDE/`, `node2/`, `nodeMonitor/`); `scripts/` yalnız ortak araçlar. nodeD/nodeM betikleri taşındı, yollar ve belgeler güncellendi.
- **Toplu kod incelemesi düzeltmeleri (2026-12-20, commit 654acfd):** 9 bulgu düzeltildi, testler geçti (nodeD, -race). **DAĞITILDI (2026-12-20 ~17:20, yükseklik 72–73):** yeni `fkmd` (sha256 `319898e7…`) nodeDE, node102, nodeM, nodeD'de çalışıyor (seed'ler önce, sonra madenciler; her adımda probe ve eş/yükseklik doğrulaması); blok 73 yeni ikiliyle bulundu. WASM cüzdan yeniden derlendi ve nodeDE'de yayında (`382ccde`). Sert çatal blok 85'te devreye girer; ondan sonra eski ikili kullanan düğüm ayrı zincirde kalır. **Dış katılımcı varsa blok 85'ten önce haberdar edilmeli.** Yerel `fkm` CLI nodeD'de derlendi ve `~/.fkm/bin/fkm` olarak kuruldu (sha256 `14cc88fe…`). Dış katılımcı YOK (kullanıcı doğruladı, düğümlerde yalnız kendi 4 düğümümüz bağlı): blok 85 çatalı güvenli.

## Kalan işler (öncelik sırasıyla)
1. (yapıldı) Ses UPDATE'i bloğa girdi.
2. (yapıldı 2026-12-20) **fikrimdir-agent** nodeMonitor'de: blok durması (3 sa), transfer, yeni fikir/adres, API ve eş uyarıları Telegram `@fikrimdir_bot`'a gider. Ayrıntı `01_architecture.md` §10. Token sohbet kaydına düştü; kullanıcı kararı: **yenilenmeyecek** (tekrar önerme).
3. (yapıldı 2026-12-20) Gezgin: fikir sorgula (kimlikle; sayaç, mod, sahip, PUBLIC metin/ses/görsel) ve adres tablosunda sayaç. Metin içinde tam metin arama yok: dizin gerektirir (madde 6, talep gelince).
4. Whitepaper (`docs/whitepaper.tr.md`): 13 bölüm + Ek A/B/Kaynaklar mevcut (durma kuralı v2 işlendi). **Tek açık nokta: başlık ve slogan** (kullanıcı kararı; yalnız yayına çıkarken gerekir, hiçbir işi engellemez).
5. Uyarlanabilir blok sınırı (medyan×2, taban 16 MiB, tavan 128 MiB): önerildi, **onaylanmadı**; hard fork; talep doğunca. Şu an yapılmaz.
6. PG/Redis (nodeDE'de kurulu, kullanılmıyor): gerçek bir kullanım (örn. fikir arama dizini) çıkana kadar açılmaz (YAGNI).
7. **Blok 100 olunca (veya talep gelince):** kurucu fikre daha yüksek kaliteli ses: ücretli UPDATE (64 KiB üstü işlem ücret ister; ses ≤ 1 MiB). Ödüller blok 100'de olgunlaşmaya başlar (ilk ödül 1. blok, `SpendableAt`: sonraki yükseklik ≥ doğum+100).
8. İsteğe bağlı: madenci ödülü için ayrı adres (kurucu payı ile ödülleri ayırmak).
9. **Blok 100 olunca (veya talep gelince): ilk HAYAL transferi testi.** Şu an kurucu cüzdanda harcanabilir 0 (genesis payları kilitli, ödüller olgunlaşmadı). Yükseklik ≥100'de `fkm pay` ile kurucu cüzdandan (`FKM_WALLET_*`, `-rpc https://fikrimdir.com/api/rpc`, yerel `~/.fkm/bin/fkm`) `FKM_USER1_ADDRESS`'e küçük tutar; fikrimdir-agent transfer bildirimini ve `fkm balance` harcanabilir/kilitli ayrımını da doğrular.
9b. **Çatal doğrulaması (blok 85, durma kuralı v2):** dört düğümde yeni fkmd (`19acf95e…`) 76'da kuruldu; yükseklik ≥86'da dört düğümün aynı uçta olduğu ve blokların ilerlediği kontrol edilir (arka plan beklemesi çalıştı; sonuç aşağıdaki satıra yazılır). **Sonuç (2026-12-20): YAPILDI** — yükseklik 87'de nodeDE, node102, nodeD, nodeM aynı uçta (`b64a1967…`), dördü `active`, bloklar çatal sonrası ilerliyor, fikir 2, UTXO 93.
10. (yapıldı 2026-12-20, teqlif sahibi) `/project/teqlif/config/alertmanager.yml` yer tutucuları dolduruldu; `amtool check-config` geçiyor. teqlif Prometheus'u `node102` ve `nodeDE`'yi izlemeye devam ediyor (teqlif'in kararı); `nodeD` çıkarıldı. teqlif'e dokunulmaz.
11. **nodeM RAM sıkışıklığı (izlenecek):** 1 GB RAM + 3 GB takas, bellek ort. %58; madenci+seed+promtail+crowdsec birlikte. Takas büyürse merkezi bottan `HighMemory` gelir; o zaman RAM artırımı ya da madenci payı gözden geçirilir.
12. **Makine envanteri (isteğe bağlı, kullanıcı onayı bekler):** 8 makinede (node101-103, nodeDE, nodeAMS, nodeD, nodeEU, nodeM) hangi servis hangi projeye ait, salt okunur çıkarılıp `01_architecture.md` node tablosuna işlenir. Maliyet notu: 8 makine toplam 125 €/yıl; bu paket korunur (dedicated nodeData 25 $/ay tamamlayıcıdır, yerine geçmez).
14b. **UPDATE kapatma (2026-12-21, kullanıcı kararı: "bir fikir bir kez yazılır, kalır"):** `MainnetUpdateOffHeight=140` sert çatalı kodlandı, testler geçti (nodeD, -race). **Dağıtım bekliyor:** fkmd dört düğümde ve WASM (update kaldırıldı) blok 140'tan ÖNCE kurulmalı; ödeme testi bloğa girince yapılır (restart mempool'u siler). Çatal doğrulaması: yükseklik ≥141'de dört düğüm aynı uçta mı, UPDATE içeren işlem reddediliyor mu.
14a. **Karar (2026-12-20, kullanıcı):** üyelik ve fikir paylaşım alanı olacak; yeni cüzdan oluşturma şimdilik herkese AÇILMAYACAK. Ana sayfa, menü, belge sayfaları ve llms.txt'ten cüzdan bağlantıları kaldırıldı; `wallet.html`'de "Yeni cüzdan oluştur" düğmesi kapalı (geri yükleme açık, sayfa doğrudan adresle erişilebilir, noindex). Kullanıcının üyelik/paylaşım fikirleri henüz anlatılmadı: sıradaki oturumda dinle.
14. **Site duyuru öncesi eksikleri (2026-12-20 taraması, yapılanlar: cüzdan bağlantıları, çıpa/cüzdan SSS düzeltmesi, whitepaper ve kurucu fikir sayfası, 404, og.png, güvenlik başlıkları, robots/llms.txt/JSON-LD/canonical):** KALANLAR: (a) başlık ve slogan kararı (şimdilik "Fikirler için bir zincir. Kalıcı, devredilebilir."); (b) madenci/düğüm (`fkmd`) ve `fkm` indirme sayfası, ilk HAYAL'in dışarıdakine nasıl verileceği kararı; (c) iletişim yolu (e-posta/kanal); (d) Tailwind CDN yerine derlenmiş CSS (nodeD'de); (e) WASM hash'li önbellek; (f) gerçek telefonda mobil görünüm denemesi; (g) Cloudflare panelinde "AI bot engelleme"/"Bot Fight" ayarı açıksa LLM tarayıcıları engellenir (kullanıcı kontrol eder); (h) Google Search Console ve Bing Webmaster'a sitemap gönderimi (kullanıcı hesabı gerekir).
13. İsteğe bağlı: Grafana'da fikrimdir panosu (ajan `/metrics` + hub); Telegram token'ları yenilenmeyecek (tekrar önerme).

## Kullanıcının kararları (bozulmaz)
- Coin adı HAYAL; küçük harfli "fikir" önerildi, HAYAL kalsın dendi.
- Arz 21 milyar; kurucu payı %5, genesis'te 4 dilimde kilitli; %51 reddedildi; premine dışında pay yok.
- Sayaç tek ve otomatik (devir/güncelleme/açma ile +1); görüntüleme/dinleme zincire yazılmaz.
- Yönetişim/devir niyeti ve pay tartışması **hiçbir dokümana yazılmaz**.
- Ses/görüntü varsa yalnızca ses kullanılır (fully.mp3'te kapak resmi vardı, atıldı).
- Commit/push Türkçe, `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`; deploy akışı CLAUDE.md'de.

## Sık komutlar
- Testler (yalnız nodeD): `tar --no-xattrs --exclude=testdata -cf - chain | ssh nodeD 'cd ~/chain-dev && tar -xf -'` sonra `go test ./... -race` (≈5 dk). `._*` dosyalarını sil.
- WASM: `deploy/scale/V1.0/scripts/build_wasm.sh --apply`; site/API: `deploy/scale/V1.0/scripts/setup_api_nodeDE.sh --apply`.
- fkmd dağıtımı: nodeD'de derle, ssh borusuyla sha256 doğrulamalı kur; önce seed'ler, sonra madenci; `10.10.0.99:3100` probu önce/sonra.
- Yerel CLI: nodeD'de `GOOS=darwin GOARCH=arm64 go build ./cmd/fkm` (çıktı `scratchpad/fkm`), `FKM_PASSPHRASE` ortamdan, `-rpc https://fikrimdir.com/api/rpc`. Ses güncellemesini yeniden göndermek için: `fkm update -public -note "Kurucu fikir" -text "$(cat docs/kurucu-fikir.tr.md)" -audio <opus> <fikir_kimliği>`.
- ffmpeg ile ses: `ffmpeg -i in.mp3 -vn -map 0:a:0 -map_metadata -1 -ac 1 -c:a libopus -b:a 32k out.opus`.

## Operasyon dersleri
- ssh nodeDE zaman zaman zaman aşımına uğrar: ControlMaster kullan (`-o ControlMaster=auto -o ControlPath=/tmp/cm-%r@%h -o ControlPersist=300`).
- Seed'leri yeniden başlatmak bellek içi peer yasaklarını temizler.
- Cüzdan istemcileri mainnet ağ kimliğiyle imzalar (`wallet.UseMainnet()`); aksi halde "serbest mint imzası geçersiz".
- macOS `tar` `._*` dosyaları üretir; nodeD'ye göndermeden `find chain -name '._*' -delete`.
- Eski zincir verisi arşivleri: `chain-mainnet-old-20261219*` (nodeDE, node102 `/mnt/data/fikrimdir/`, nodeD).

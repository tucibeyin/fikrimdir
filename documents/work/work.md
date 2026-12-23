# fikrimdir — park notu (work.md)

Son güncelleme: 2026-12-22. Yeni oturumda **önce bu dosyayı, sonra** `deploy/scale/V1.0/CLAUDE.md` ("Durum ve Devam Rehberi") ve `README.md` okunur. Bu dosya yalnız **güncel durumu ve yapılacakları** tutar; biten işler silinir (ayrıntı git geçmişinde ve `01_architecture.md`'de).

## Güncel durum
- **Ağ:** mainnet, genesis `77de00a7…` (2026-12-21 13:00 UTC), coin **telif/TELIF**, ikinci coin **patent/PATENT**, takma ad **Fuli**, ağ adı `fikir`. Blok 109 civarı (2026-12-22). PoW Argon2id.
- **Düğümler:** nodeDE (ön yüz + API + seed1), node102 (seed2 + arşiv + tier-1 yedek), nodeD (madenci, `CPUQuota=100%` kalıcı karar), nodeM (dış VPS, ikinci madenci + halka açık seed 62.105.221.41:7717, 1 GB RAM + 3 GB swap), nodeMonitor (izleme), node2 (offsite yedek, teqlif prod, ek dokunuş yok). Hepsinde `fkmd` sha256 `eaef9156…`.
- **Sert çatallar:** durma kuralı v2 / UPDATE kapanışı / sertleştirme (ASERT, ücretsiz kota 32, sahip anahtarı denetimi) baştan geçerli. **4. çatal: uyarlanabilir ücretsiz hashcash `MainnetAdaptiveHeight`=300** (son 144 blokta ortalama >8 ücretsiz işlem/blok ise +1 bit her 288'lik artışta, tavan +12). Kod, test, belge, dört düğüm, 5 platform ikilisi, WASM ve imzalı `SHA256SUMS` hazır ve yayında.
- **Site:** 5 dil (tr/en/de/ru/ar), gezgin, cüzdan, howto (canlı durum satırı `data-live-idea`, `doc.js`; tek örnek fikir `667ac34b…4873ac`, sahibi nodeM hesabı), indirme sayfası (imzalı), kurucu fikir (`e1add59e…`). Cloudflare Full (strict), origin yalnız Cloudflare'e açık, DNSSEC ve CAA açık, Search Console + Bing doğrulandı.
- **İzleme:** `fikrimdir-agent` (nodeMonitor, Telegram `@fikrimdir_bot`): blok gecikmesi, az eş, bekleyen işlem, Bitcoin çıpası, site, **sertifika bitişi (site + mail)**, **tier-2 yedek yaşı**, **ücretsiz işlem yoğunluğu**; merkezi makine botu `nodemonitor-hub`; fikrimdir'e özel Prometheus/Alertmanager.
- **Posta:** iletisim@fikrimdir.com node2 Stalwart'ta, `mail.fikrimdir.com` sertifikası Stalwart ACME ile kendini yeniler (bitiş 2027-03-21), SPF/DKIM/DMARC PASS.
- **Yedek:** nodeDE → node102 (tier-1) → node2 (tier-2, restic append-only). `anchors` ve `chain` sınırsız saklanır.
- **Kurucu cüzdan:** 24 kelime çevrimdışı yedekli; `secrets.env` içindeki `FKM_WALLET_*` silinmez (kullanıcı kararı).

## Yapılacaklar (öncelik sırasıyla)
1. **Blok 300 çatalı (≈ 2026-12-23/24):** yükseklik ≥301'de dört düğümün aynı uçta olduğunu ve blokların ilerlediğini doğrula; ajanın `free_bits_extra` metriğini izle. Yük altında düğüm günlüğünde "ek hashcash yetersiz" satırları görülürse (basamak geçişi) eş yasağı OLMADIĞINI (`ErrAdaptiveWork` ceza yazdırmaz) doğrula. Madenciler (nodeD, nodeM) 300'de yeni ikiliyle (`eaef9156…`) çalışmalı; harici katılımcı çıkarsa çatal önceden duyurulur. Doğrulamadan sonra düğümlerde varsa `.prev` ikililerini sil.
2. **Kontrol noktası:** kontrol noktası dosyasının `GET /api/v1/anchors/checkpoints` içinde güncel olduğunu ara sıra doğrula (blok 108 çıpası onaylı, howto canlı durum satırı ve gerçek `verify-proof` çıktısı yayında). Çıpalar 12 saati aşarsa `fikrimdir-anchor` günlüğüne bak.
3. **Tier-2 yedek metriği:** nodeDE tier-2 betiği ilk başarılı koşusunda (03:20 UTC) `backup-ok` dosyasına dokunur; ertesi gün `fikrimdir_backup_age_seconds` metriğinin göründüğünü doğrula.
4. **Mail sertifikası:** yenileme ~2027-02-19'da beklenir (ajan 14 günün altında uyarır); yenilendiğini bir kez `journalctl -u stalwart-mail` ile gözle doğrula.
5. **DMARC:** `p=none` → `quarantine` → `reject` (rapor biriktikten sonra, haftalar; Cloudflare DNS, kullanıcı).
6. **RU/AR hukuki uyarı metinleri:** anadil gözden geçirmesi (kullanıcı); Türkçe metin esastır.
7. **Kullanıcıyla ilgili bekleyenler:** Bing'de "Request indexing"; gerçek telefonda mobil kontrol; Cloudflare Web Analytics kapatma ve ücretsiz Bot Fight Mode ayarı; MTA-STS + TLS-RPT (isteğe bağlı); benzer alan adlarını satın alma (isteğe bağlı); teqlif ACME hesap anahtarı yenileme (kullanıcının kararı, dokunulmaz); boş nodeM/user1 cüzdanlarını `secrets.env`'den silme (yalnız kullanıcı isterse).
8. **Gezgin:** zincir sayacı gösterimi ve sitede zincir dışı (canlı) görüntüleme sayacı; **kullanıcı: şimdilik yapma, sonra karar**. Görüntüleme zincire yazılmaz (zincir görüntülemeyi göremez; olursa Redis/PG'de sitede sayılır, günlük toplam isteğe bağlı çıpalanır). Gezgin tam metin arama (dizin gerekir), whitepaper başlık/slogan (yalnız yayına çıkarken).
8a. **Sonraki indirme sürümüyle çıkacak (kodda var):** `fkm list` varlık adı + eser/buluş sınıfı, `fkm balance` patent toplamı fikir çıktısını da sayar, `fkm show` sesi `.ogg/.wav` kaydeder, `fkm verify-proof` `FKM_NET=testnet`i dikkate alır, cüzdan dosyası `O_EXCL` ile yazılır (üzerine yazma yarışı yok). (Tarayıcı cüzdanı ve howto canlı satırı düzeltmeleri yayında.)
8b. **WASM cüzdan UX:** `free_bits_extra` yüksekken (≥6) tarayıcıda ücretsiz yazım dakikalar sürer; `wallet.js`'de "yoğunluk yüksek, küçük bir ücretle anında yazın" uyarısı ve iptal düğmesi eklenebilir.
9a. **Arşiv düğümü daveti (2026-12-23):** indirme sayfasında "Zinciri saklayan düğüm" rehberi yayında (5 dil); gönüllü düğümler iletisim@ ile seed listesine eklenmeyi isteyebilir. Yapılacak: ilk dış düğüm gelince seed listesini (indirme sayfası, `fkmd` örnekleri, `llms.txt`) güncelle; isteğe bağlı ayrı `howto` bölümü ve duyuru.
9. **Disk ve budama stratejisi (ileride):** zincir içerik taşıdığı için Bitcoin'den hızlı büyür; zayıf halka nodeM (20 GB), tam arşiv node102 (984 GB). Disk alarmı %85'te Telegram'a gelir. Düğüm sayısı artınca **budama (pruning)**, arşiv düğümü rolleri ve hafif istemci için tasarım yazılır; ilk gerçek kullanıcılar gelince başlatılır.
10. **nodeM RAM:** ~300 MB boş, swap kullanımı izlenir; `HighMemory` gelirse RAM artırımı ya da madenci payı gözden geçirilir. Yeni VPS **yalnız gerçekten acilse** (kullanıcı kararı).
11. **Üyelik / fikir paylaşım alanı:** kapsam belirsiz, dış katılımcılar gelince netleşecek.
12. **İsteğe bağlı:** Grafana'da fikrimdir panosu; makine envanteri (kullanıcı onayı); madenci ödülü için ayrı adres; Stalwart `Tenant Administrator` kullanıcısı.

## Ertelenen kararlar ve tetikleri
- **PoW stratejisi:** Argon2id + Bitcoin çıpası + kontrol noktaları ile devam (herkes CPU ile katılır). Şu tetiklerden biri olunca yeniden değerlendirilir: borsa listelemesi ya da anlamlı ekonomik değer, dış madencilerin toplam hash'inin bizimkini aşması, blok ödülünün gerçek saldırı maliyetini aşması. Seçenekler: AuxPoW (merge-mining), ASERT yarı ömrü, ek onay önerisi.
- **Kalıcı UTXO snapshot'ı:** zincir 20.000 bloğu geçince ya da fkmd açılışı 5 sn'yi aşınca. Yapılırsa son 144 bloğun ücretsiz işlem sayıları (`cnode.freeTxs`, uyarlanabilir hashcash penceresi) de snapshot'a girmelidir.
- **Ücretli spam sigortası (tetik: gerçek yük ya da TELIF değer kazanınca):** `MinFeeRate`=1 tane/bayt konsensüs sabiti; 16 MiB'lık dolu blok ≈0,17 TELIF. Blok üreten saldırgan ücreti kendine geri alır, yani gerçek tavan blok boyutu (≈2,3 GB/gün). Konsensüse dokunmadan düğümde yerel `-minrelayfee` (mempool/madenci politikası) eklenebilir; kalıcı çözüm uyarlanabilir blok sınırı (aşağıda).
- **ASERT yarım ömrü (4 sa):** ağ olgunlaşıp hash gücü kararlılaşınca 24–48 saate çıkarmak zorluk salınımını azaltır (+2 sa zaman damgası şu an tek blokta hedefi ≈1,41× kolaylaştırabiliyor); yeni sert çatal gerekir.
- **State RAM eşiği:** UTXO ve fikir kayıtları bellekte; ≈250 bin fikir ya da 20 bin blokta kalıcı/disk tabanlı UTXO + son 144 bloğun `freeTxs` değerlerini taşıyan snapshot (nodeM 1 GB RAM ilk etkilenen). Tetik: fikir sayısı ya da açılış süresi.
- **İkinci istemci (Rust/C++):** Ed25519 doğrulama kuralı (RFC 8032 katı, küçük mertebe reddi `ValidOwnerKey`) spesifikasyonda birebir sabitlenmeli, yoksa konsensüs ayrışır.
- **Buluş harcı:** 1 PATENT sabit; ilk yıllarda PATENT bol (blok başına 4.750), değer kazanırsa küçük buluşçu için ağırlaşabilir. Parametre bilinçli sabit; ağ olgunlaşınca yeniden değerlendirilir.
- **PRIVATE devir sınırı:** devirde içerik anahtarı değişmez, yalnız yeniden sarılır; eski sahip zincir dışında içeriği paylaşabilir (doğa kuralı, belgelerde açık söylenmeli).
- **Kontrol noktası imzası:** yalnız anahtar çevrimdışı (M-of-N) tutulacaksa anlamlı; bekliyor.
- **Uyarlanabilir blok sınırı** (medyan×2, taban 16 MiB, tavan 128 MiB): önerildi, onaylanmadı, hard fork; talep doğunca.
- **PG/Redis** nodeDE'de kurulu ama kullanılmıyor; gerçek bir kullanım (arama dizini, görüntüleme sayacı) çıkana kadar açılmaz (YAGNI).
- **Patent cinsinden takas**, patent lisansı (süreli devir), açıklama süresi: sonraya bırakıldı. İkinci madenci: yok (kullanıcı gelince ucuz yedek VPS düşünülür).
- **İçerik yasak listesi ve moderasyon: YAPILMAYACAK** (kullanıcı: içeriği kontrol edemeyiz, etmemeliyiz). Cloudflare kuralları spam için anlamsız (CLI/P2P atlar); koruma konsensüs ve düğüm katmanındadır.

## Kullanıcının kararları (bozulmaz)
- Coin adı telif (sembol TELIF), ikinci coin patent (PATENT); telif/patent yalnız birim adıdır, yasal iddia taşımaz. Takma ad Fuli. Arz sınırsız (kuyruk emisyonu).
- Kurucu payı %5, genesis'te 4 dilimde kilitli; bunun dışında önceden dağıtım yok. İlk TELIF yalnız madencilikle, dağıtım yok.
- Sayaç tek ve otomatik (devir/açma ile +1); görüntüleme/dinleme zincire yazılmaz.
- Repo PUBLIC, MIT, geçmişiyle birlikte; topoloji bilgisi depoda KALIR, geçmiş temizlenmez. Ana dal korumalı. Secret/anahtar/ifade asla commit edilmez.
- howto'da kurucu fikir ve kurucu cüzdan KULLANILMAZ; örnek fikir sahibi nodeM hesabıdır.
- nodeD adı kalır (yeniden adlandırma iptal). nodeD madencisi tek çekirdek. Yeni VPS yalnız acilse.
- Telegram token'ları yenilenmeyecek (tekrar önerme).
- Commit/push Türkçe, `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`; deploy akışı CLAUDE.md'de.

## Sık komutlar
- Testler (yalnız nodeD): `tar --no-xattrs --exclude=testdata -cf - chain | ssh nodeD 'cd ~/chain-dev && tar -xf -'` sonra `go test ./... -race` (≈5 dk). Önce `find chain -name '._*' -delete`.
- WASM: `deploy/scale/V1.0/scripts/build_wasm.sh --apply`; site/API: `ssh nodeDE /usr/local/sbin/fikrimdir-restart` (push sonrası).
- fkmd dağıtımı: nodeD'de derle, ssh borusuyla sha256 doğrulamalı kur; sıra nodeDE, node102, nodeM (`ssh -J nodeD nodeM`), nodeD; `10.10.0.99:3100` probu önce/sonra.
- Sürüm (indirme): nodeD'de 5 platform `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"` (zip için python `zipfile`; nodeD'de `zip` yok), `SHA256SUMS` yerelde `ssh-keygen -Y sign -n fikrimdir-release` ile imzalanır (anahtar `secrets.env`, ekrana basılmaz), dosyalar nodeDE `/var/lib/fikrimdir/indir/` altına ssh borusuyla (`.new` yazıp sha doğrula, sonra `mv`), `docs/indir.*.md` özet tabloları 5 dosyada güncellenir.
- Yerel CLI: nodeD'de `GOOS=darwin GOARCH=arm64` derle, `~/.fkm/bin/fkm`; `FKM_PASSPHRASE` ortamdan, `-rpc https://fikrimdir.com/api/rpc`.
- nginx değişikliği: `ssh nodeDE 'bash -s' < <dep betiği>` (yedek al, `nginx -t`, reload).
- ffmpeg ses: `ffmpeg -i in.mp3 -vn -map 0:a:0 -map_metadata -1 -ac 1 -c:a libopus -b:a 32k out.opus`; klip: `-an -c:v libvpx-vp9 -b:v 300k out.webm`.

## Operasyon dersleri
- ssh nodeDE zaman zaman zaman aşımına uğrar: ControlMaster (`-o ControlMaster=auto -o ControlPath=/tmp/cm-%r@%h -o ControlPersist=300`) ve yeniden deneme.
- Seed'leri yeniden başlatmak bellek içi peer yasaklarını temizler.
- Cüzdan istemcileri mainnet ağ kimliğiyle imzalar (`wallet.UseMainnet()`).
- macOS `tar` `._*` dosyaları üretir; nodeD'ye göndermeden sil.
- nodeM'e dışarıdan parola denemesi crowdsec banı tetikler (`ssh -J nodeD nodeM`, `cscli decisions delete --ip`). nodeM→nodeMonitor yönü bilinçli kapalı.
- nodeMonitor'de sudo parolalı: ajan güncellemesi için ben `git pull --ff-only` (`/www/fikrimdir`), kullanıcı `sudo bash deploy/scale/V1.0/nodeMonitor/install.sh` çalıştırır.
- Coinbase ödülleri 100 blok sonra harcanır (`SpendableAt`); 64 KiB üstü işlem hashcash ile değil ücretle yazılır (≈1 tane/bayt).
- Her kurulum/betik işi kendi geçici dosyalarını siler (`/tmp`, `~/` kopyaları, eski unit/dizin kalıntıları).

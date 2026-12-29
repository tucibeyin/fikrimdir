# Madencilik ve indirme

Bu sayfa, fikrimdir ağına katılmak için gereken iki programı verir: **fkmd** (düğüm ve madenci) ve **fkm** (cüzdan ve komut satırı). Her arşivde ikisi de vardır. Ağ izinsizdir: kimseden izin ya da hesap gerekmez.

## İlk telif nasıl kazanılır

telif **dağıtılmaz**, tek kaynağı bloklardır. İlk telif'i almanın yolu madencilik yapmaktır: bir blok bulan madenci blok ödülünü (şu an 47.500 TELIF) kendi adresine alır; ödül 100 blok sonra harcanabilir olur. Argon2id her denemede 16 MiB bellek ister, bu yüzden sıradan bir işlemci yeter, ekran kartı ya da özel donanım avantaj sağlamaz.

Küçük bir fikir (metin ve küçük görsel, 64 KiB'a kadar) telif gerektirmez; yalnızca küçük bir proof-of-work çözülür. Yani fikir yazmaya başlamak için önce telif kazanmanız gerekmez.

## İndir

| Sistem | Dosya | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `707b546d91c3c8f0e3aba340a17fb785f111d15b219eab88289b6ddb615107bf` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `b6af46c90bd01fbe6940a54a1058c1369234b09f859d6e47bb4edead64aeb99e` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `d2a4e67ec2e510129d1b4281a3225875d14fb501eddbe2bc99bb854ee4c7afc5` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `2246e8d1a6be532357ff7de8cd5ba45ed1cced6cc2a651e5db824e5686ae9a53` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `2458b0e23f85b02c96efd7aa5b99118965208597391b18d7b9cfb2743516cf6a` |

Sürüm: 2026-12-29 (güncel `fkm` komutları `list`/`balance`/`show`/`verify-proof`, güvenli cüzdan yazımı, çoklu `-checkpoints-url` yedek desteği). Tüm özetler tek dosyada: [SHA256SUMS](/indir/SHA256SUMS) (imza: [SHA256SUMS.sig](/indir/SHA256SUMS.sig)).

## Doğrula: sahte yazılıma karşı

Yalnızca **fikrimdir.com** adresinden indirin. Arama sonuçlarındaki, reklamlardaki, e-postadaki ya da sohbetteki benzer adresler (fikrimdir, fikirmdir, fikrimdir.net gibi) bizim değildir. Biz hiçbir zaman 24 kelimelik kurtarma ifadenizi, parolanızı ya da özel anahtarınızı istemeyiz; isteyen herkes dolandırıcıdır.

**1. Özet.** Dosyanın indirirken bozulmadığını doğrulayın: Linux'ta `sha256sum -c SHA256SUMS`, macOS'ta `shasum -a 256 -c SHA256SUMS`, Windows'ta `certutil -hashfile fikrimdir-windows-amd64.zip SHA256` (çıkan değer yukarıdaki tabloyla aynı olmalı).

**2. İmza.** Özetler dosyası [SHA256SUMS](/indir/SHA256SUMS) bizim anahtarımızla imzalıdır ([SHA256SUMS.sig](/indir/SHA256SUMS.sig)). Sunucu ele geçirilse bile saldırgan geçerli bir imza üretemez, bu yüzden asıl koruma budur. Linux, macOS ve Windows 10+ ile gelen `ssh-keygen` yeterlidir:

```
curl -O https://fikrimdir.com/indir/SHA256SUMS
curl -O https://fikrimdir.com/indir/SHA256SUMS.sig
curl -o allowed_signers https://fikrimdir.com/indir/allowed_signers
ssh-keygen -Y verify -f allowed_signers -I fikrimdir -n fikrimdir-release -s SHA256SUMS.sig < SHA256SUMS
```

Çıktı `Good "fikrimdir-release" signature` ile başlamalıdır. İmza anahtarı (ed25519) parmak izi:

```
SHA256:tF3I8bUZy5tyhdm11w0SdGnmAUJJStR2UEJ5hPXrBuU
```

`allowed_signers` dosyasının tek satırı şudur; sayfayla ya da başka bir kanalla (örneğin [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com) ile doğrulatarak) karşılaştırın:

```
fikrimdir namespaces="fikrimdir-release" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDb7AOQZrcpFqXRxYZKY4dE9a7hARAsJBVJbBdL702TL
```

Programlar henüz işletim sistemi tarafından imzalı değildir (Apple/Microsoft kodu imzası yok): macOS ilk açılışta uyarı verebilir (`xattr -d com.apple.quarantine fkm fkmd`), Windows SmartScreen "bilinmeyen yayıncı" diyebilir. Yukarıdaki iki doğrulama bu yüzden önemlidir.

## Kaynak kod ve kendiniz derleme

Tüm kaynak herkese açıktır (MIT lisansı): <https://github.com/tucibeyin/fikrimdir>. Bu sürümün ikilileri `b81198d` işlemesinden derlenmiştir. İsterseniz kodu inceleyip kendiniz derleyebilirsiniz (Go 1.24):

```
git clone https://github.com/tucibeyin/fikrimdir
cd fikrimdir/chain
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

Kendi derlediğiniz ikili, indirdiğinizle aynı ağa aynı kurallarla katılır. Konsensüs kuralları [protokol whitepaper'ında](/whitepaper.html) yazılıdır.

## Cüzdan oluştur

```
./fkm new
```

Parola sorar ve **24 kelimelik kurtarma ifadesi** yazar. Kâğıda yazın, kimseyle paylaşmayın: kaybederseniz telif'inize ve fikirlerinize kimse erişemez, biz de kurtaramayız. Komutun son satırı adresinizdir (`fkm1…`); sonradan `./fkm addr` ile de görülür. Cüzdan dosyası `~/.fkm/wallet.json` içinde parolayla şifreli durur.

## Düğümü ve madenciyi çalıştır

```
./fkmd -net mainnet -data ./fikrimdir-veri \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -mine -miner fkm1...adresiniz
```

- `-miner` ödülün yazılacağı adrestir.
- Düğüm zinciri eşlerinden indirir ve doğrular; ilk eşitleme biraz sürebilir. Durumu görmek için başka bir pencerede `./fkm status` yazın (yükseklik, eş sayısı).
- Başkalarının size bağlanabilmesi için `-listen 0.0.0.0:7717` ekleyin ve 7717/tcp portunu açın; modemin arkasındaysanız gerekmez, madencilik yine çalışır.
- Bitcoin çıpasına bağlı kontrol noktalarını uygulamak için `-checkpoints ./kontrol-noktalari.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints` ekleyebilirsiniz.
- Düğümü kapatmadan önce Ctrl+C ile durdurun; veri dizini silinmedikçe kaldığı yerden devam eder.

Bakiyenizi görmek için `./fkm balance`. Kendi düğümünüzü çalıştırmadan yalnızca cüzdanı kullanmak isterseniz `fkm` komutlarına `-rpc https://fikrimdir.com/api/rpc` ekleyin.

## Zinciri saklayan düğüm (arşiv düğümü) çalıştır

Ağın yaşaması için zincirin tam kopyasını tutan düğümlere ihtiyaç var; bunun için madencilik yapmanız gerekmez. Tam düğüm tüm blokları (fikirlerin metin, görsel ve ses içerikleri dahil) indirir, kurallara göre doğrular ve saklar; budama yoktur. Kendi fikirlerinizin kanıtını da kimseye güvenmeden doğrulayabilirsiniz.

**Disk.** Bugün zincir birkaç MB'tır. Büyüme kullanıma bağlıdır: yalnız metinli fikirlerde yılda birkaç GB, görsel, ses ve klip arttıkça yüzlerce GB; blok başına üst sınır 16 MiB olduğundan teorik tavan yılda yaklaşık 840 GB'tır. Kalıcı bir arşiv için en az 100 GB diskle başlayın ve büyümeyi izleyin. Bellek olarak 1 GB (takasla) çalışır, 2 GB rahattır. İşlemci önemli değildir (blok başına bir 16 MiB'lık Argon2id doğrulaması).

**Komut** (madencisiz; `-listen` ve açık 7717/tcp portu ile başkaları da zinciri sizden indirebilir, modemin arkasındaysanız bu iki ayar gerekmez):

```
./fkmd -net mainnet -data /var/lib/fikrimdir-veri \
  -listen 0.0.0.0:7717 \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
```

**Sürekli çalışsın (Linux, systemd).** `fikrimdir` kullanıcısını ve veri dizinini oluşturduktan sonra `/etc/systemd/system/fikrimdir-node.service` dosyası:

```
[Unit]
Description=fikrimdir node
After=network-online.target

[Service]
User=fikrimdir
ExecStart=/usr/local/bin/fkmd -net mainnet -data /var/lib/fikrimdir-veri -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

Ardından `sudo systemctl enable --now fikrimdir-node`.

**Kontrol.** `./fkm status` yükseklik ve eş sayısını verir; yüksekliği <https://fikrimdir.com/api/v1/chain/status> ile karşılaştırın, aynı olmalı ya da birkaç blok içinde. İlk eşitleme zincirin boyutuna göre dakikalardan saatlere sürebilir. Diski `df -h` ile izleyin. Veri dizini silinse bile zincir eşlerden yeniden iner; asıl önemli olan cüzdanınız ve 24 kelimenizdir (düğümün veri dizininde değil, ayrıdır).

**Listeye girin.** Halka açık ve sürekli açık bir düğüm çalıştırıyorsanız ve başlangıç eşi (seed) olarak listeye eklenmesini isterseniz adresinizi (`IP:7717`) [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com) adresine yazın.

## Fikir yaz

```
./fkm mint -public -text "Fikrim burada."
```

`-public` vermezseniz fikir varsayılan olarak şifreli (PRIVATE) yazılır. Görsel ve ses için `-image` ve `-audio`, başka fikirlere başvuru için `-ref` kullanılır. Tüm komutlar için `./fkm` yazın. Yazılan fikir zincirde kalıcıdır ve silinemez.

## Dürüst sınırlar

- Ağ yenidir ve madencisi azdır; ilk günlerde blok süresi hedeften (10 dakika) uzun olabilir. Değerli işlemler için birkaç blok onay bekleyin.
- Bu ilk sürümdür ve yazılım henüz geniş çapta denenmemiştir. Kendi sorumluluğunuzda kullanın.
- telif ve patent yalnızca birim adlarıdır; yasal telif hakkı ya da patent tescili vermez, yatırım tavsiyesi değildir.
- Sorun bildirmek için: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).

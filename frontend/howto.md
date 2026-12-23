# Kullanım: fikir yaz, sorgula, doğrula

Bu sayfa, fikrimdir ağının nasıl kullanıldığını **tek bir örnek fikir üzerinden** (yazı + ses + klip) gösterir: bir fikri nasıl okur, dinler, sorgularsınız; zincirde olduğunu nasıl kanıtlarsınız; kendi şiirinizi, şarkınızı, filminizi ya da paylaşımınızı nasıl yazarsınız; coini nasıl kullanırsınız.

## Fikir nedir

Zincire yazılan her kayıt bir **fikirdir** ve tamamı işlemin içindedir; ayrı bir dosya sunucusu yoktur.

| Parça | Sınır |
|---|---|
| Metin | en çok 10 KiB (UTF-8) |
| Açık not | en çok 512 bayt (şifreli fikirde bile herkese açık kalır) |
| Görsel ya da klip | 12 MiB'a kadar; WebP, JPEG, PNG, GIF ya da yaklaşık 1 dk WebM |
| Ses | 1 MiB'a kadar; Ogg/Opus ya da WAV |
| Başvuru (`-ref`) | en çok 16 başka fikre işaret; film, dizi, derleme ve atıf için |

Her fikir iki kipten birinde yazılır. **PUBLIC** fikir herkese açıktır: kimlik bilen herkes okur. **PRIVATE** fikir şifreli yazılır (varsayılan): yalnızca anahtarın sahibi okur, sahibi `reveal` ile açarsa herkes görür. Fikir bir kez yazılır ve silinemez, değiştirilemez; düzeltme için yeni bir fikir yazılır ve eskisine başvurulur.

## Ne işe yarar? Gerçek dünyadan bir örnek

Bir yapımcı, bir dakikalık kısa filmini sosyal medyada paylaşıyor. Üç hafta sonra platform videoyu "hak ihlali şikâyeti" gerekçesiyle kaldırıyor; başka biri aynı videoyu kendi hesabından, kendi adıyla yüklüyor. Yapımcının elinde ne var? Dosyası bilgisayarında, ama "bunu ilk ben, şu tarihte yaptım" diyebileceği, tarafsız bir kanıtı yok.

Aynı yapımcı klibi paylaşmadan önce zincire yazmış olsaydı elinde şunlar olurdu:

- **Klibin kendisi**, platformdan bağımsız, silinemez biçimde zincirde.
- **Ne zaman yazıldığı**: kaydın girdiği blok ve o bloktan sonra eklenen, Bitcoin'e damgalanan bloklar. Bu zaman kaydı bizim sunucumuza değil, matematiğe dayanır.
- **Kimin anahtarıyla yazıldığı**: kaydı yalnızca anahtarın sahibi imzalayabilir.
- **Kanıt paketi**: itirazda tek bir dosya verilir; karşı taraf `fkm verify-proof` ile bunu kendi bilgisayarında, bize güvenmeden doğrular.

Aynı mantık başka durumlarda da işler:

- **Bir şarkı, şiir ya da fotoğraf**: yayımlanmadan önce yazılır, sonradan "bu bende şu tarihte vardı" denir.
- **Ticari sır ya da buluş**: PRIVATE yazılır; içerik şifrelidir, kimse okuyamaz ama varlığı ve zamanı kanıtlıdır. Gerektiğinde `reveal` ile açılır.
- **Alıp satma**: sahiplik bir imzayla başkasına geçer, `swap` ile bedeli karşılığında atomik olarak devredilir.
- **Derleme ve atıf**: bir film, birçok klibe `-ref` ile işaret eder; hangi parçanın kime ait olduğu görünür.

**Ne işe yaramaz:** Zincir fikrin **özgün olduğunu** söylemez. Başkasının filminden bir kesiti ondan önce zincire yazan kişi, o kesitin sahibi olmaz; yalnızca "bu bitleri ilk ben zincire yazdım" demiş olur. Zincirdeki kayıt yasal bir telif ya da patent hakkı vermez; **kanıt** olarak güçlüdür, hükmü yine mahkeme verir. Bu yüzden en iyi kullanım, kendi çalışmanızı yayımlamadan önce kayda geçirmektir.

## Örnek: yazı, ses ve klip tek fikirde

Bu sayfadaki örnek `walk_away`: tek bir fikirde **yazı** (Latince "lorem ipsum" yer tutucu metin), **ses** (110 saniyelik bir parça) ve **görüntü** (11,7 saniyelik bir klip). Kaynak dosyalar `walk_away.mp3` ve `walk_away.mp4`. Zincir yalnızca Ogg/Opus ya da WAV ses ve WebM klip kabul ettiği için önce dönüştürülür:

```
ffmpeg -i walk_away.mp3 -c:a libopus -b:a 48k walk_away.ogg
ffmpeg -i walk_away.mp4 -an -c:v libvpx-vp9 -b:v 300k walk_away.webm
```

Ses 730 KB, klip 779 KB olur (sınırlar 1 MiB ve 12 MiB). Bu boyutta işlem 64 KiB'ı aştığı için **ücret** öder: işlem baytı başına en az 1 birim, yani yaklaşık 0,016 TELIF. Yazı `lorem.txt` dosyasındadır:

```
Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
```

```
fkm mint -public -fee 0.02 -note "Örnek: yazı + ses + klip" -audio walk_away.ogg -image walk_away.webm < lorem.txt
```

Komut bir **fikir kimliği** yazar. Bu fikir yazıldı ve 102. bloğa girdi; kimliği `667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac`. Aşağıda doğrudan zincirden okunup oynatılıyor:

> Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.

<video controls preload="metadata" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image#t=0.001"></video>

<audio controls preload="none" src="/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio"></audio>

- Metin: [/text](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text)
- Klip: [/image](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/image)
- Ses: [/audio](/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/audio)

Sonraki bölümlerdeki sorgular bu fikri kullanır.

## Sorgula: tarayıcıdan, komut satırından, kendi düğümünden

Okumak için hesap ya da anahtar gerekmez. Genel API `https://fikrimdir.com/api/v1` altındadır:

| Ne istiyorsunuz | Adres |
|---|---|
| Zincirin durumu (yükseklik, fikir sayısı, eşler) | `/chain/status` |
| Bir blok ve işlemleri | `/blocks/<yükseklik>` |
| Bir fikrin kaydı (kip, sayaç, hangi bloğa girdi) | `/fikirler/<kimlik>` |
| Fikrin içeriği (hex) ve neleri olduğu | `/fikirler/<kimlik>/content` |
| PUBLIC düz metin | `/fikirler/<kimlik>/text` |
| Ses ya da görsel/klip | `/fikirler/<kimlik>/audio`, `/fikirler/<kimlik>/image` |
| Kanıt paketi | `/fikirler/<kimlik>/proof` |
| Bir adresin bakiyesi ve fikirleri | `/addresses/<fkm1… adres>` |
| Bitcoin çıpaları | `/anchors` |

Örnekler:

```
curl https://fikrimdir.com/api/v1/chain/status
curl https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/text
```

`/content` metni hex olarak verir ve fikirde ses, görsel, başvuru olup olmadığını söyler. Yanıtın yapısı şöyledir (uzun alanlar kısaltıldı):

```
{ "mode": "public", "revealed": false, "content_hash": "1c81c608…", "note": "c396726e…",
  "content": "4c6f72656d20697073756d20…", "has_image": true, "image_bytes": 779163,
  "has_audio": true, "audio_bytes": 730381, "refs": [] }
```

Hex'i metne çevirmek için:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/content | jq -r .content | xxd -r -p
```

Hangi blokta hangi fikir olduğunu bulmak için `/blocks/<yükseklik>` yanıtındaki işlem çıktılarında `fikir_id` alanına bakın. Yanıtlarda tutarlar en küçük birimdir: 1 TELIF = 100.000.000 birim; bu yüzden ödül `4750000000000` birim, yani 47.500 TELIF görünür.

API'ye güvenmek istemezseniz **kendi düğümünüzü** çalıştırın (bkz. [indir](/indir.html)): düğüm bütün blokları kendisi indirir ve doğrular, sorguları yerelde `127.0.0.1:7718` üzerinden yanıtlar. Düğümsüz denemek için `fkm` komutlarına `-rpc https://fikrimdir.com/api/rpc` ekleyin:

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Doğrula: bu fikir gerçekten zincirde mi

**Kanıt paketi**, bir fikrin yazıldığını sunucuya güvenmeden gösterir: içinde fikrin işlemi, Merkle yolu, aradaki bloklar ve Bitcoin damgası vardır. İndirip kendi bilgisayarınızda doğrulayın:

```
curl -o kanit.json https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac/proof
fkm verify-proof kanit.json
```

Gerçek çıktı bu fikir için şöyledir (etiketler Türkçedir; paket, fikir yazıldıktan sonra alınan Bitcoin çıpası eklenmiş halde indirilmiştir). `çıpa` satırı, zincirin bu bloğa kadarki kısmının Bitcoin'e damgalandığını gösterir; damgayı Bitcoin ağında bağımsız doğrulamak için `ots verify` kullanılır. Henüz çıpası alınmamış yeni bir fikrin paketinde bu satır "YOK" der: çıpa her 36 blokta bir alınır ve onaylanması birkaç saat sürer; sonra paketi yeniden indirirseniz damga da içinde olur. Zincir kanıtı (PoW ile bağlı bloklar) çıpa olmadan da doğrulanır.

```
GEÇERLİ zincir kanıtı
  fikir:   667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
  kayıt:   YENİ fikir
  işlem:   dc0ec98cf5c58d23479bef364f18c0bd98a97f2d25a271ab070dd291f3bcaef9
  blok:    #102 f0107f7fc96510e29454dfc0d46aac8fc7a83b1d6f8ddb4d3d67384fa423015a (başlık zamanı 1797915199, madenci beyanı)
  bağlı:   #108 çıpa bloğuna kadar 6 blok, her başlıkta Argon2id PoW doğrulandı
  çıpa:    #108 (7e652a314183a173eaf3bf0e1f50dd87679bcbf9c829a238e325f256eb090d52) damgası Bitcoin #981148 içinde; doğrulamak için: ots verify
```

<p class="live" data-live-idea="667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac"></p>

Bu komut düğüme, cüzdana ve internete ihtiyaç duymaz. Ne kanıtlar: bu bitlerin, bu anahtarla, yazıldığı bloğa girdiğini ve o blok zincirinin sonradan Bitcoin'e damgalandığını. Ne kanıtlamaz: fikrin özgün olduğunu ya da yasal bir hak doğurduğunu; zincir yalnız **kayıtlı sahiplik ve zaman** gösterir. Aynı kutu tarayıcı cüzdanında da vardır: [cüzdan](/wallet.html) sayfasında "Paketi indir ve doğrula".

## Sahiplik: bu fikir kimin?

Her fikrin **sahibi**, kayıtta açık anahtar olarak durur. Örnekteki fikrin sahibini sorgulamak ve o sahibin hangi fikirleri taşıdığını listelemek için:

```
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
b561775533fba3bd05ca0273a5943858a28a0ba60709482b0486b70aa4d28319

curl -s https://fikrimdir.com/api/v1/addresses/fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc | jq '.outputs[] | select(.fikir) | .fikir.id'
```

İlk komut 64 haneli **açık anahtarı** verir. Aynı anahtarın okunaklı biçimi **adrestir** (`fkm1…`): bu fikrin sahibi `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc` adresidir. `/addresses/<adres ya da açık anahtar>` ikisini de kabul eder; yanıtta bakiyeyi (TELIF ve PATENT) ve o anahtara ait her çıktıyı görürsünüz, fikir taşıyan çıktılarda `fikir` alanı doludur. Bu adres, ağda blok bulan bir madenci hesabıdır: madenci ödülleri ve fikir aynı adreste durur. Gezginde [adres sorgulama](/explorer.html) kutusu aynı bilgiyi gösterir.

Sahiplik bir **imzayla** değişir: yalnızca anahtarın sahibi fikri `fkm transfer` ile devredebilir ya da `fkm reveal` ile açabilir; devirden sonra `/fikirler/<kimlik>` yanıtındaki `owner` yeni anahtara döner ve fikrin sayacı bir artar. Kendi cüzdanınızdaki fikirleri `fkm list` listeler. Sahiplik bir hukuki hak değil, **zincirde kayıtlı sahipliktir**: kaydı yalnızca anahtar sahibi değiştirebilir.

### Hangi cüzdanda duruyor?

Bir fikrin **sizin cüzdanınızda** olup olmadığına şöyle bakarsınız: cüzdanınızın adresini alın ve fikrin sahibiyle karşılaştırın. Cüzdan, 24 kelimeden türetilen anahtarlardan oluşur; fikir hangi anahtara aitse o cüzdanda durur.

```
fkm addr                                                  # cüzdanınızın adresi
fkm list | grep 667ac34b6da59e89          # fikir bu cüzdanda mı?
curl -s https://fikrimdir.com/api/v1/fikirler/667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac | jq -r .owner
curl -s https://fikrimdir.com/api/v1/addresses/$(fkm addr) | jq -r '.outputs[] | select(.fikir) | .fikir.id'   # bu adresin tuttuğu tüm fikirler
```

`fkm list` fikir bu cüzdandaysa satırı yazar, değilse boş döner. Fikrin sahibi `fkm1k4shw4fnlw3m6pw2qfe6t9pctz3g5zaxquy5s2cys6ms4fxjsvvshwk9pc` adresiyse ve `fkm addr` çıktınız da bu adresse, fikir sizin cüzdanınızdadır. Tarayıcı cüzdanında aynısı [cüzdan](/wallet.html) sayfasındaki "Bakiye" bölümünde görünür: üstte adresiniz, altta sahip olduğunuz fikirlerin (kimlik, kip, sayaç) tablosu. Cüzdana bakmadan yalnızca bir adresin fikirlerini görmek için gezginde [adres sorgulama](/explorer.html) kutusunu kullanın.

## Başla: cüzdan ve ilk telif

1. [indir](/indir.html) sayfasından `fkm` programını alın ve özetini doğrulayın.
2. Cüzdan oluşturun: `fkm new`. Parola sorar ve **24 kelimelik kurtarma ifadesi** yazar; kâğıda yazın, kimseyle paylaşmayın, biz de kurtaramayız. Adresiniz `fkm1…` ile başlar (`fkm addr`).
3. Tarayıcıyı tercih ederseniz [cüzdan](/wallet.html) sayfası aynı işi yapar; anahtarlar tarayıcıdan çıkmaz.
4. Bakiye: `fkm balance`. Yeni cüzdan boştur.

**Fikir yazmak için önce telif gerekmez:** metin ve küçük görsel (işlem 64 KiB'a kadar) yalnızca küçük bir iş kanıtı çözer. Ses, klip ve büyük görsel **ücret** öder: işlem boyutu başına en az 1 birim, yani 1 MiB için yaklaşık 0,01 TELIF, 12 MiB için yaklaşık 0,13 TELIF. İlk telif'i almanın yolu madencilik yapmaktır (`fkmd -mine`, bkz. [indir](/indir.html)); ardından coin gönderebilirsiniz:

```
fkm pay fkm1…alici 1.5
fkm pay -asset patent fkm1…alici 10
```

## Fikir yaz: dört örnek

`-public` vermezseniz fikir şifreli yazılır. Aşağıdaki örnekler PUBLIC'tir; yazdığınız fikir kalıcıdır, göndermeden önce okuyun. Komut bir **fikir kimliği** yazar; bloğa girince kesinleşir ve yukarıdaki adreslerle okunur.

**1. Şiir** (yalnızca metin; telif gerekmez)

```
fkm mint -public -note "Sonbahar şiiri" -text "Yaprak düştü, ben kaldım."
```

Uzun şiiri dosyadan verin: `fkm mint -public -note "Sonbahar şiiri" < siir.txt` (metin standart girdiden okunur).

**2. Şarkı** (söz + ses)

Önce sesi Ogg/Opus'a çevirin (1 MiB sınırı altında kalmalı; yaklaşık 1 dk için 32 kb/sn yeter):

```
ffmpeg -i sarki.mp3 -t 60 -c:a libopus -b:a 32k sarki.ogg
fkm mint -public -fee 0.02 -note "Sarki, 1. dize" -audio sarki.ogg < sozler.txt
```

**3. Bir filmin ilk dakikası** (klip + başvuru)

Klip WebM olmalı ve 12 MiB altında kalmalıdır; bit hızını ona göre ayarlayın:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k klip.webm
fkm mint -public -fee 0.2 -note "Film adı, ilk dakika" -image klip.webm -text "Yönetmen notu ve sahne açıklaması."
```

Bir filmi bölümlere ayırırsanız her bölüm ayrı fikirdir; son fikir bölümlere `-ref` ile başvurur (en çok 16): `-ref kimlik1,kimlik2,…`. Başvuru, taşımaz, **işaret eder**.

**4. Bir sosyal medya paylaşımı** (görsel + metin + atıf)

```
fkm mint -public -fee 0.01 -note "Paylaşım, 22 Aralık 2026" -image gonderi.webp -text "Gönderinin metni ve etiketleri." -ref 667ac34b6da59e8952760dd8d001ec04b0bdc0dfc5494237130cc5c0114873ac
```

Bu örnek, daha önce yazılmış bir fikre `-ref` ile başvurur. Gönderiyi zincire yazmak, paylaşımınızın o gün, o anahtarla var olduğunu kanıtlar; platformun sizi silmesi ya da gönderiyi kaldırması bunu değiştirmez.

Aynı işlemleri [cüzdan](/wallet.html) sayfasından da yapabilirsiniz: metni yazın, görsel, klip ya da ses dosyanızı seçin; dönüştürme ve EXIF temizliği tarayıcıda yapılır.

## Fikri yönet: oku, devret, aç, sat

```
fkm list                              # cüzdanınızdaki fikirler (kimlik, kip, sayaç)
fkm show <fikir-kimliği>              # metni yazar; görsel ve sesi dosyaya çıkarır
fkm transfer <fikir-kimliği> fkm1…    # fikri başka bir adrese devreder
fkm reveal <fikir-kimliği>            # PRIVATE fikri herkese açar (geri alınamaz)
```

Satmak için **atomik takas** vardır; ya ikisi birden gerçekleşir ya hiçbiri. Alıcı teklif üretir, satıcı imzalar, alıcı tamamlar:

```
fkm swap-bid <fikir-kimliği> 5            # alıcı: 5 TELIF teklifi (teklif.json)
fkm swap-accept teklif.json               # satıcı: kısmen imzalı işlem (hex) üretir
fkm swap-finish teklif.json satici.hex    # alıcı: imzalar ve yayar
```

Her fikrin bir **sayaç**ı vardır; devir ve açma gibi işlemlerde zincir tarafından bir artar. Okumak ve dinlemek sayaca yansımaz.

## Buluş türü fikir ve patent coini

`fkm mint -bulus …` fikri **buluş** sınıfında yazar; bu 1 PATENT yakar ve 20 yıllık bir süre işareti ekler. patent ve telif yalnızca birim adlarıdır: yasal patent ya da telif tescili vermez. Gerçek bir patent başvurusu düşünüyorsanız fikri PUBLIC yazmayın; ayrıntı için [patent whitepaper'ı](/whitepaper-patent.html).

## Dürüst sınırlar

- Yazılan fikir silinemez ve değiştirilemez. PUBLIC bir fikir herkesin kalıcı olarak okuyabildiği bir kayıttır.
- PRIVATE fikrin anahtarı sizdedir: kurtarma ifadenizi kaybederseniz fikre kimse erişemez, biz de kurtaramayız. Kimse sizden bu ifadeyi istemez; isteyen dolandırıcıdır.
- Ağ yenidir; ilk günlerde blok süresi hedeften (10 dakika) uzun olabilir. Kimlik, blok onaylanınca kesinleşir.
- Zincir sahiplik ve zaman kaydı tutar; fikrin özgünlüğünü ya da yasal korunmasını söylemez.
- Sorun ve geri bildirim: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com). Kaynak kod: [GitHub](https://github.com/tucibeyin/fikrimdir) (MIT).

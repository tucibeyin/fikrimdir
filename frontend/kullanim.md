# Kullanım: fikir yaz, sorgula, doğrula

Bu sayfa, fikrimdir ağının nasıl kullanıldığını **ağdaki ilk fikir üzerinden** örneklerle gösterir: bir fikri nasıl okur, dinler, sorgularsınız; zincirde olduğunu nasıl kanıtlarsınız; kendi şiirinizi, şarkınızı, filminizi ya da paylaşımınızı nasıl yazarsınız; coini nasıl kullanırsınız. Örneklerdeki tüm sorgular canlı ağa karşı çalıştırılmıştır.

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

## Ağdaki ilk fikir

Ağın ilk fikri, [kurucu fikir](/kurucu-fikir.html): 3. blokta yazılmış, **PUBLIC**, metin ve ses içerir. Kimliği:

```
e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

Sesi buradan dinleyebilirsiniz; tarayıcı doğrudan zincirden okunan sesi çalar:

<audio controls preload="none" src="/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio"></audio>

Adresleri (tarayıcıda açabilirsiniz):

- Metin: [/api/v1/fikirler/e1add59e…14132/text](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text)
- Ses: [/api/v1/fikirler/e1add59e…14132/audio](/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/audio)
- Gezginde: [explorer.html](/explorer.html) sayfasındaki kutuya kimliği yapıştırın; metin, ses bağlantısı ve kanıt görünür.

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
curl https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/text
```

`/content` metni hex olarak verir ve fikirde ses, görsel, başvuru olup olmadığını söyler. Kurucu fikir için yanıtın yapısı şöyledir (uzun alanlar kısaltıldı):

```
{ "mode": "public", "revealed": false, "content_hash": "0cd1fc1d…13c8", "note": "",
  "content": "4b55525543552046c4b04bc4…", "has_image": false, "has_audio": true,
  "audio_bytes": 53102, "refs": [] }
```

Hex'i metne çevirmek için:

```
curl -s https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/content | jq -r .content | xxd -r -p
```

Hangi blokta hangi fikir olduğunu bulmak için `/blocks/<yükseklik>` yanıtındaki işlem çıktılarında `fikir_id` alanına bakın. Kurucu fikir 3. bloktadır. Yanıtlarda tutarlar en küçük birimdir: 1 TELIF = 100.000.000 birim; bu yüzden ödül `4750000000000` birim, yani 47.500 TELIF görünür.

API'ye güvenmek istemezseniz **kendi düğümünüzü** çalıştırın (bkz. [indir](/indir.html)): düğüm bütün blokları kendisi indirir ve doğrular, sorguları yerelde `127.0.0.1:7718` üzerinden yanıtlar. Düğümsüz denemek için `fkm` komutlarına `-rpc https://fikrimdir.com/api/rpc` ekleyin:

```
fkm status -rpc https://fikrimdir.com/api/rpc
yükseklik 75, fikir 1, mempool 0, eş 5
```

## Doğrula: bu fikir gerçekten zincirde mi

**Kanıt paketi**, bir fikrin yazıldığını sunucuya güvenmeden gösterir: içinde fikrin işlemi, Merkle yolu, aradaki bloklar ve Bitcoin damgası vardır. Kurucu fikir için indirip kendi bilgisayarınızda doğrulayın:

```
curl -o kanit.json https://fikrimdir.com/api/v1/fikirler/e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132/proof
fkm verify-proof kanit.json
```

Gerçek çıktı (kısaltılmamıştır):

```
GEÇERLİ zincir kanıtı
  fikir:   e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
  kayıt:   YENİ fikir
  işlem:   fb817b65d55fc33beb40bac72c3a01ec4e51e26347fae0cf4c474cfce551c50e
  blok:    #3 8d2b19a3a16040f6c40c7f4b57634479c2489543c20ee65a27840fb78a850a87 (başlık zamanı 1797862833, madenci beyanı)
  bağlı:   #36 çıpa bloğuna kadar 33 blok, her başlıkta Argon2id PoW doğrulandı
  çıpa:    #36 (23ac01a9…2acf) damgası Bitcoin #981106 içinde; doğrulamak için: ots verify
```

Bu komut düğüme, cüzdana ve internete ihtiyaç duymaz. Ne kanıtlar: bu bitlerin, bu anahtarla, 3. blokta yazıldığını ve o blok zincirinin sonradan Bitcoin'e damgalandığını. Ne kanıtlamaz: fikrin özgün olduğunu ya da yasal bir hak doğurduğunu; zincir yalnız **kayıtlı sahiplik ve zaman** gösterir. Aynı kutu tarayıcı cüzdanında da vardır: [cüzdan](/wallet.html) sayfasında "Paketi indir ve doğrula".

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

Kurucu fikir de böyle yazıldı: metin ve yaklaşık 53 KB'lık bir ses.

**3. Bir filmin ilk dakikası** (klip + başvuru)

Klip WebM olmalı ve 12 MiB altında kalmalıdır; bit hızını ona göre ayarlayın:

```
ffmpeg -i film.mp4 -t 60 -c:v libvpx-vp9 -b:v 1200k -c:a libopus -b:a 48k klip.webm
fkm mint -public -fee 0.2 -note "Film adı, ilk dakika" -image klip.webm -text "Yönetmen notu ve sahne açıklaması."
```

Bir filmi bölümlere ayırırsanız her bölüm ayrı fikirdir; son fikir bölümlere `-ref` ile başvurur (en çok 16): `-ref kimlik1,kimlik2,…`. Başvuru, taşımaz, **işaret eder**.

**4. Bir sosyal medya paylaşımı** (görsel + metin + atıf)

```
fkm mint -public -fee 0.01 -note "Paylaşım, 22 Aralık 2026" -image gonderi.webp -text "Gönderinin metni ve etiketleri." -ref e1add59ed8399e67dc2cecd562df53e8e6e776d994e427265ae8d0f7a5714132
```

Bu örnek, ağdaki ilk fikre başvuru verir. Gönderiyi zincire yazmak, paylaşımınızın o gün, o anahtarla var olduğunu kanıtlar; platformun sizi silmesi ya da gönderiyi kaldırması bunu değiştirmez.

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

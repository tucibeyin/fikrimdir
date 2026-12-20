# fikrimdir: Fikirler İçin Eşler Arası Bir Kayıt Defteri

**Fully** · fikrimdir.com · Taslak 0.5 · 19 Aralık 2026

---

## Özet

İnsanın bir fikri ifade etme biçimi, bir an için, yazı, görüntü ve sestir: bir şiir, bir şarkı sözü ve ezgisi, bir fotoğraf ve ona eşlik eden birkaç cümle, bir çizim, bir buluşun tarifi. Bu bit dizileri (metin, bir sayfa görüntü, kısa bir ses) birbirini tamamlayarak anlamı oluşturur; görüntü ve ses isteğe bağlıdır, boş da bırakılabilir. Biz bu ifadenin **kendisini**, bir kuruma ya da otoriteye bağlı kalmadan, yıllar sonra bile gösterilebilecek biçimde dijital dünyaya yazmak istiyoruz. Bunun için fikri (en çok 10 KiB metin, 12 MiB'a kadar bir görsel ya da yaklaşık bir dakikalık klip ve 1 MiB ses) iş kanıtıyla korunan bir zincirin içine yazan, merkezi bir yazıcısı olmayan, eşler arası bir defter öneriyoruz. Kayıt, onu taşıyan HAYAL çıktısıyla birlikte devredilebilir ve satılabilir. Fikir **özel** (şifreli; yalnızca sahibi açar) ya da **açık** yazılır; özel bir kayıt sonradan, geri alınamaz biçimde açıklanabilir. Defterin başlıkları günlük olarak Bitcoin'e damgalanır; böylece kaydın zamanı bağımsız olarak doğrulanabilir. Protokol ve kurallar belgelenmiştir.

---

## 1. Giriş

İnsanlık fikirlerini hep bir şeyle ifade etti: bir söz, bir ezgi, bir resim, bir çizim, bir tarif. Dijital çağda bunların hepsi ortak bir özelliği paylaşır: **bit'tir**. Bir fikrin bir insandaki anlık ifadesi, bir **metin** (bir şiir, bir şarkı sözü, bir açıklama, bir buluşun anlatımı) ve ona eşlik eden **bir sayfa görüntüden** (bir fotoğraf, bir çizim, bir şema) ve **kısa bir sesten** (bir ezgi, bir okuyuş, bir kayıt) oluşur. Bunlar birbirini tamamlar: gerçek dünyadan bir fotoğraf, onu anlatan birkaç cümleyle bir anlam bütünü olur; bir şiir, okunuşuyla tamamlanır. Görüntü ve ses gerekmiyorsa boş bırakılabilir; yalnızca metin de bir fikirdir.

Bu ifadeyi, ne zaman ve kimin elinde olduğuyla birlikte, bir gün göstermek isteyebiliriz. Bugünkü yollar üç gruba ayrılır ve her birinin zayıf bir noktası vardır.

- **Kurumsal kayıt** (noter, tescil ofisi, platform): kayıt, kurumun varlığına, iyi niyetine ve arşivinin ömrüne bağlıdır. Kurum kapanabilir, hata yapabilir, baskı görebilir, erişimi kapatabilir; onay vermek de reddetmek de onun elindedir.
- **Kendi elimizdeki kayıtlar** (dosya tarihi, e-posta, bulut belgesi): tarih, sahibin ya da servisin beyanıdır ve sonradan değiştirilebilir.
- **Yalnızca özet (hash) damgalayan zaman damgası servisleri:** zamanı iyi kanıtlar, ama içerik başka bir yerde durur. O kaybolursa elde anlamsız bir özet kalır; devir ve gizlilik yönetimi de yoktur.

Bitcoin [1], paranın el değiştirmesinden güvenilir üçüncü tarafı çıkardı: kimsenin izni gerekmez, kimsenin onayı beklenmez, kural herkes için aynıdır. Biz aynı yöntemi bir fikrin en yalın biçimine uyguluyoruz: **bir fikir, bir metin, bir sayfa görüntü ve kısa bir sesten oluşan bir bit dizisidir.** Bu diziyi ortak bir defterin içine yazarsak içerik, sahiplik ve zaman tek bir yerde, tek bir kuralla durur; defter kimsenin mülkiyetinde olmadığı için, onu başlatan kurum kapansa da kayıt kalır.

Bu belgenin katkıları şunlardır:

1. **Fikrin kendisi defterdedir**, yalnızca özeti değil: metin, görüntü ve ses işlemin içinde, kalıcıdır.
2. **Özel ya da açık yazım ve sonradan açıklama:** özel kayıt şifreli durur; sahibi dilediği an, içeriğin *o gün* yazılmış olduğunu herkese doğrulatarak açıklayabilir.
3. **Devir ve atomik satış:** fikir, onu taşıyan çıktıyla el değiştirir; fikir ve ödeme aynı işlemde, aracısız gerçekleşir.
4. **Bitcoin çıpası ve taşınabilir kanıt paketi:** küçük bir ağın zayıflığı, defterin Bitcoin'e günlük bağlanmasıyla giderilir; kayıt, tek bir dosyayla bağımsız olarak doğrulanır.

Sistem, Bitcoin gibi, hiçbir otoriteye dayanmaz ve bir otoritenin tanımasına ihtiyaç duymaz: kayıt, kuralları sağlayan herkesçe doğrulanabilir. Sınırımız da açıktır: defter, bir içeriğin defterde *ilk ne zaman yazıldığını* ve hangi anahtarın sahibi olduğunu kanıtlar; fikri ilk düşüneni göstermez. HAYAL coininin değeri garanti değildir. Bu sınırlar §12'de ayrıntılıdır. Protokol ve kurallar belgelenmiştir.

Belgenin geri kalanı şöyle ilerler: §2–§5 defterin çekirdeğini (fikir çıktıları, bloklar, iş kanıtı, ağ ve teşvik), §6–§7 gizliliği ve devri, §8–§9 Bitcoin çıpasını ve kanıt paketini, §10–§11 spam, maliyet ve anahtarları, §12 tehdit modelini ve sınırları anlatır. Parametreler lansman sürümü (protokol sürümü 2) içindir.

## 2. Fikir çıktıları

Bitcoin gibi, zincirin yerel coini **HAYAL** bir **çıktı** (UTXO) zinciridir: her işlem önceki çıktıları harcar, yeni çıktılar yaratır. Fark şudur: her çıktı **değer + sahip + isteğe bağlı bir fikir kaydı** taşır.

```
çıktı = { değer, sahip (Ed25519 açık anahtar), [fikir kaydı] }
```

Bir fikir kaydı dört türdendir:

| Tür | Anlamı |
|---|---|
| **NEW** | Yeni bir fikri ilk kez yazar. İçerik (not + metin + görüntü + ses) işlemin içindedir. |
| **KEEP** | Fikir aynen devam eder. Çıktı el değiştirirken (devir) kullanılır. |
| **UPDATE** | Fikrin yeni bir sürümünü yazar; eski sürümler zincirde kalır, güncel olan en son sürümdür. |
| **REVEAL** | Özel bir fikri herkese açar (bkz. §6). |

Bir fikre ilk yazımda, değişmeyecek bir kimlik verilir:

```
fikir_kimliği = SHA-256("FKM-FIKIR-1" ‖ işlem_kimliği ‖ çıktı_sırası)
```

**Fikir korunumu:** girdilerdeki her fikir, çıktılarda tam olarak bir yerde devam etmek zorundadır. Bir fikir yok edilemez, ikiye bölünemez, aynı kimlik ikinci kez yaratılamaz. Böylece fikrin sahibi her an tek ve tartışmasızdır: onu taşıyan çıktının sahibi.

**Sınırlar.** Bir fikir, en çok üç parçadan oluşur: düz metin ≤ **10 KiB** (UTF-8; sıkı yazılmış tam bir A4 sayfası), ses ≤ **1 MiB** (yaklaşık bir dakikalık kaliteli ses) ve görüntü alanı ≤ **12 MiB** (tek bir görüntü ya da yaklaşık bir dakikalık 1080p klip); açık not ≤ 512 bayt. Metin boş bırakılamaz, görüntü ve ses bırakılabilir. Bu sınırlar bilinçlidir: bir fikrin anlık ifadesini (söz, ses ve görüntü) taşır. Daha büyük çalışmalar (bir kitap, bir kaynak kod ağacı, uzun metrajlı bir film) kendi yerinde durur; defterde onların **özeti ve tanıtım sayfası** yazılır.

**Başvurular.** Bir fikir, zincirde zaten var olan en çok 16 başka fikre **başvurabilir** (`refs`). Böylece fikirler birleşir: bir film, bir dizi, bir kısa film, bir portre, bir ticari fikir; kendisi birçok fikrin bileşimi olabilir. Başvurulan fikrin sahibi olmak gerekmez; başvuru bir bağdır, sahiplik vermez. Yinelenen, kendine ya da zincirde olmayan bir fikre başvuru geçersizdir.

**Sayaç.** Her fikrin zincirde tutulan bir **sayacı** vardır: fikir yeni yazıldığında 0'dır; her devirde, güncellemede ve açıklamada kural gereği bir artar. Sayacı kimse elle değiştiremez. (Fikrin görüntülenmesi ya da dinlenmesi zincire yazılmaz; bunlar defterin bilemediği olaylardır.)

Görüntü alanı, cüzdan düzeyinde tek bir görüntü yerine **yaklaşık bir dakikalık bir klip** (WebM; AV1/VP9) de taşıyabilir. 1080p bir dakika, AV1 ile yaklaşık 11 MB tutar. Böylece bir fikir **metin, görüntü (ya da kare dizisi) ve ses** olarak, bir insanın dünyayı algıladığı biçime yakın bir bütünlükte yazılabilir. Zincir görüntünün, klibin ve sesin ne olduğuna bakmaz, yalnızca uzunluklarını sınırlar. **Ses**: cüzdan düzeyinde Ogg kabındaki **Opus** (açık bir standart, RFC 6716) ve en ilkel biçim olarak **WAV** kabul edilir. Biçim ve çözünürlük önerisi (1080p, WebP/AV1, üstveri temizlenmiş) cüzdana aittir; bu sayede defterin bir görüntü çözücü kütüphanenin güvenlik açıklarından etkilenmesi önlenir. Tam medyalı tipik bir fikir yaklaşık 12 MB tutar.

## 3. Zaman damgası defteri: bloklar

Çıktıları sıraya koymak ve çifte harcamayı engellemek için Bitcoin'deki çözümü kullanırız: işlemler **bloklarda** toplanır, her blok bir öncekinin kimliğine bağlanır, blok başlığı işlemlerin Merkle kökünü [2] taşır.

```
başlık (92 bayt): sürüm | yükseklik | önceki_blok | merkle_kökü | zaman | zorluk | nonce
blok_kimliği   = SHA-256(başlık)
```

İşlemlerin Merkle ağacı RFC 6962/9162 biçimindedir: yaprak ve düğümler farklı önek alır, tek kalan düğüm çoğaltılmaz. Bu, bir işlemin bir blokta olduğunu yalnızca birkaç yüz baytlık bir denetim yoluyla göstermeyi mümkün kılar (§9).

Bir bloğun gövdesi en çok 16 MiB'dir; hedef blok süresi 10 dakikadır. Zorluk 144 blokta bir ayarlanır (bir seferde en çok dört kat); ağ aniden küçülürse, bir önceki bloktan sonra 240 dakika geçmişse (her tam 240 dakika için) o bloğun hedefi yarı zorluğa iner (durma kuralı). Kolaylaşma yalnız o bloğa uygulanır, sonraki blok taban hedefe döner; aralık, blok zaman damgasının gelecekte olabileceği 2 saatlik sınırdan uzun seçilmiştir, böylece bir madenci zaman damgasıyla zorluğu düşüremez.

## 4. İş kanıtı

Bir blok, başlığının **Argon2id** [3] özetinin zorluk hedefinin altında olmasıyla geçerlidir:

```
Argon2id(başlık; tuz="fikrimdir-pow-v1", t=1, m=16 MiB, p=1) ≤ hedef
```

Argon2id bellek-yoğun bir işlevdir: her deneme 16 MiB bellek ister. Bunu bilinçli olarak seçtik: amaç, birkaç özel donanım sahibinin değil, sıradan bilgisayar sahiplerinin de madencilik yapabildiği bir ağdır. Parametreler kasten hafiftir (bir deneme ≈ 50 ms); defterin güvenliğini bu parametrelere tek başına yüklemeyiz, ikinci bir katmanla (§8, Bitcoin çıpası) tamamlarız. Lansman zorluğu blok başına ≈ 63.000 denemedir ve kodlanmıştır.

En iyi zincir, kümülatif işi en çok olandır. Bu node'larda ek bir **politika** olarak, 144 bloktan derin bir yeniden düzenleme (reorg) reddedilir; bu bir konsensüs kuralı değil, kendi node'unuzun kendini koruma ayarıdır.

## 5. Ağ ve teşvik

Ağ Bitcoin'inkine benzer şekilde işler:

1. Yeni işlemler tüm düğümlere yayılır.
2. Her madenci, geçerli işlemleri bir bloğa toplar ve iş kanıtı arar.
3. Bulan, bloğu yayar; düğümler bloğu yalnızca tüm işlemler geçerliyse kabul eder.
4. Düğümler, kabul ettikleri bloğun üzerine yeni blok aramaya geçerek onu onaylar.

Kimse ağın "sahibi" değildir. fikrimdir.com yalnızca ağın ilk seed düğümü, ilk madencisi, web cüzdanı ve gezgini olarak başlar; herkes kendi düğümünü, cüzdanını ve madencisini çalıştırabilir.

**Teşvik.** Her bloğun ilk işlemi (coinbase) madenciye yeni HAYAL basar: **47.500 HAYAL**, her 210.000 blokta (≈ 4 yıl) yarıya iner. Toplam arz **21 milyar HAYAL**'ı geçmez: bunun 19,95 milyarı blok ödülüyle çıkar, **1,05 milyarı (%5) kurucu payıdır**. Kurucu payı genesis bloğunda açıkça yazılıdır, tek bir adrese aittir ve dört eşit dilimde **kilitlidir**: her dilim, 52.500, 105.000, 157.500 ve 210.000. blokta (yaklaşık yılda bir) harcanabilir hale gelir. Genesis'te başka coin yoktur. Ödüller 100 blok sonra harcanabilir. Madenciye ayrıca işlemlerin ücretleri gider. HAYAL'in değerini piyasa belirler; protokol hiçbir fiyata (dolar dahil) güvenmez ve değer vaadinde bulunmaz.

## 6. Gizlilik, taahhüt ve açıklama

Her fikir sürümü iki moddan biriyle yazılır.

**PUBLIC.** Metin açık yazılır, herkes okur. `içerik_özeti = SHA-256(metin)`.

**PRIVATE (varsayılan).** Metin, rastgele bir içerik anahtarı `K` ile **XChaCha20-Poly1305** ile şifrelenir. Zincirde yalnızca şifreli bayt, bir **taahhüt** ve sahibine sarılı `K` bulunur:

```
taahhüt       = SHA-256("FKM-COMMIT-1" ‖ tuz ‖ metin)
şifreli_içerik = nonce ‖ XChaCha20-Poly1305(K, tuz ‖ metin)
sarılı_anahtar = ECIES-benzeri(K, sahibin X25519 anahtarı)   # 104 bayt
```

Görüntü ve ses, `K`'dan türetilmiş ayrı anahtarlarla şifrelenir. Sarılı anahtar da çıktının içinde durduğu için, **fikrin sahibi yalnızca kurtarma ifadesiyle** (24 kelime) fikrin tamamına, hiçbir sunucuya veya dosyaya ihtiyaç duymadan ulaşır.

**Açık not.** İsteğe bağlı, ≤ 512 bayt, PRIVATE'ta da açıktır: bir alıcıya "bu bir bildiri taslağıdır, kategorisi şudur" demenizi, içeriği açmadan sağlar.

**REVEAL.** Sahip, özel bir fikri **geri dönüşsüz** olarak herkese açabilir. İşlem `K`'yı ve tuzu zincire yazar; düğümler `taahhüt` ile şifrelenmiş içeriğin birbirini tuttuğunu doğrular. Böylece şu iş akışı mümkün olur: fikri özel yazın, tarihi zincire işlenmiş olsun; ilerde gerektiğinde (bir başvuru, bir anlaşmazlık, bir yayın) açıklayın ve herkes, içeriğin *o gün* yazılmış olduğunu doğrulasın.

**Dürüst sınır.** Düğümler, PRIVATE içerikte taahhüdün şifreli metinle uyumunu kendileri doğrulayamaz (anahtarı bilmezler); bu doğrulama REVEAL anında yapılır. Bir alıcı, özel fikri satın almadan önce cüzdanıyla taahhüdü kontrol eder.

## 7. Devir ve atomik alışveriş

Bir fikrin devri, onu taşıyan çıktının yeni bir sahibe harcanmasıdır. PRIVATE fikirde işlem, `K`'yı yeni sahibin anahtarına yeniden sarar; eski sahibin sarılı anahtarı çıktıdan düşer. Fikir kıt bir şey değildir: satıcı fikri bilmeye devam eder. Devredilen şey, **zincirde kayıtlı hak ve öncelik tarihidir**; bunun ötesinde bir anlamı taraflar kendi aralarında (sözleşmeyle) belirler.

**Atomik alışveriş.** Bir işlem birden çok sahibin girdisini birleştirebilir ve her sahip yalnızca kendi girdisini imzalar. Satıcının fikir çıktısı ile alıcının HAYAL çıktıları aynı işlemde yer alır: ya hepsi geçer ya hiçbiri. Akış üç adımdır: alıcı bir **teklif** hazırlar; satıcı işlemi kurup fikir girdisini imzalar (PRIVATE'ta anahtarı alıcıya sarar); alıcı işlemin teklifine uyduğunu denetler (fazla ödeme yok, fikir gerçekten kendisine geliyor), kendi girdilerini imzalar ve yayar. Ne satıcı ödenmeden fikri vermiş, ne alıcı fikri almadan ödemiş olur. Aracı, emanetçi gerekmez.

## 8. Bitcoin çıpası

Küçük bir ağda iş kanıtı tek başına zayıftır: birkaç madencili bir ağda çoğunluğu alan biri geçmişi yeniden yazabilir. Bunu gizlemek yerine ikinci bir güvence katmanı ekliyoruz.

Her **144 blokta bir** (yaklaşık günde bir) defterin o blok kimliği **OpenTimestamps** [4] aracılığıyla Bitcoin'e damgalanır. 32 baytlık bir özet, takvim sunucuları aracılığıyla bir Bitcoin işlemine toplanır ve birkaç saat içinde Bitcoin zincirine sabitlenir. Sonuç, bu bloğun (ve dolayısıyla önceki tüm blokların) **o Bitcoin bloğundan daha geç olmadığının** kanıtıdır. Bu kanıt, onu doğrulamak isteyen herkesin kendi Bitcoin düğümüyle bağımsız denetleyebileceği bir `.ots` dosyasıdır; bize güvenmenizi gerektirmez.

Bu iki şeyi sağlar:

1. **Zaman:** blok başlığındaki zaman damgası madenci beyanıdır (Bitcoin'deki gibi gevşektir). Güçlü zaman kanıtı, kaydın bağlandığı çıpalı blok üzerinden Bitcoin'den gelir.
2. **Yeniden yazmaya direnç:** çıpalı bloğu içermeyen bir geçmiş, Bitcoin'in iş gücünü yenmedikçe geçersiz sayılır. Defterin bu noktaya kadar olan geçmişi için güvenlik, defterin kendi küçük iş gücünden değil Bitcoin'den kiralanır.

Çıpa konsensüs değil politikadır: güvenlik duvarıdır, ama ağı belirleyen kural değildir.

## 9. Kanıt paketi ve basitleştirilmiş doğrulama

Bir kaydı doğrulamak için tüm zinciri indirmek gerekmez. **Kanıt paketi**, tek bir JSON dosyasıdır:

- kaydı taşıyan **ham işlem**,
- işlemin blokta bulunduğunu gösteren **Merkle denetim yolu**,
- o bloktan en yakın çıpalı bloğa kadar **blok başlıkları** (her biri 92 bayt; en çok 144),
- çıpalı bloğun **Bitcoin damgası** (`.ots`).

Doğrulayıcı (ağa ve bize ihtiyaç duymaz) şunları denetler: işlem gerçekten bu fikri taşıyor; Merkle yolu ilk başlığın köküne varıyor; başlıklar birbirine bağlı ve her birinin Argon2id iş kanıtı kendi hedefini sağlıyor; `.ots` dosyasının damgaladığı özet çıpalı bloğun kimliğine eşit. Son adım, Bitcoin'deki onayın kendisidir ve bağımsız bir `ots verify` ile yapılır.

Paket, sahibinin elindeki taşınabilir bir **kayıt belgesidir**: fikrimdir.com kapansa bile, defter başka düğümlerde yaşadığı sürece ve paket elinizdeyse, kaydınızı kanıtlayabilirsiniz. Hafif istemciler yalnızca başlıkları izler: yılda yaklaşık 5 MB.

## 10. Spam ve maliyet

Defterde yazı yazmak bedavaysa defter çöp doldurulur; ücret zorunluysa HAYAL'i olmayan yeni biri giremez. Bu iki ucu şöyle dengeliyoruz: bir işlem **hashcash [5] kanıtı veya ücret** taşır; biri yeter.

- **Hashcash:** işlem boyutuna göre 20–24 bitlik küçük bir iş kanıtı (sıradan bir bilgisayarda saniyeler mertebesinde bir hesap); yalnızca **64 KiB'a kadar** işlemlerde geçerlidir. Elinde hiç HAYAL olmayan bir kullanıcı, **girdisiz bir "serbest mint"** ile ilk fikrini yazabilir. Ağa girmenin kapısı budur.
- **Ücret:** bayt başına en az 1 tane (1 HAYAL = 10⁸ tane). **64 KiB'tan büyük işlemler (ses ve video içerenler) yalnızca ücretle yazılır**; 12 MB'lık tam bir fikir ≈ 0,12 HAYAL öder. Ücret ödeyen hashcash çözmez.

**Büyüme.** En kötü durumda (bütün bloklar tamamen dolu) defter yılda ≈ 840 GB büyür (günde ≈ 2,3 GB; tam medyalı yaklaşık 190 fikir). Bunu bayt başına ücret ve blok sınırı sınırlar. Bu bilinçli bir sınırdır: defter dünyanın bütün sesini ve görüntüsünü değil, **seçilmiş fikirleri** taşır. Devirler (≈ 300 bayt) ucuzdur. Kaldırma (pruning) kayıtların kalıcılığını bozduğundan arşiv düğümleri her şeyi tutar; düğüm işletme yükünü hafifletmek için ileride budanmış düğüm türü eklenebilir.

## 11. Anahtarlar, cüzdan ve kurtarma

Kimlik, bir **Ed25519** anahtarıdır. Cüzdan, **24 kelimelik BIP-39** [6] kurtarma ifadesinden SLIP-0010 [7] ile anahtar türetir; aynı anahtardan şifreleme için X25519 çıkar. Adresler `fkm1…` biçimindedir (Bech32m [8], sağlama toplamlı).

Cüzdan, tarayıcıda çalışan bir WebAssembly (anahtarlar sayfadan çıkmaz) ya da komut satırı aracı olarak çalışır; **sunucu hiçbir zaman özel anahtarı, kurtarma ifadesini veya çözülmüş özel içeriği görmez**. Kurtarma defterden yapılır: fikrin sarılı anahtarı çıktının içindedir; 24 kelimeyle tüm bakiye ve fikirler bulunur. Kelimeleri kaybeden, fikrine erişimi kaybeder; bunu geri getirecek kimse yoktur.

## 12. Tehdit modeli ve açık sınırlar

Bir kayıt defteri, hangi iddiaları **yapmadığını** da açıkça söylemelidir.

1. **Öncelik, ilk kaydedeni gösterir; ilk düşüneni değil.** Defter, bir içeriğin defterde ilk kez *ne zaman yazıldığını* ve hangi anahtarın sahibi olduğunu kanıtlar. Sizin kaydınızdan sonra aynı içeriği yazan biri öncelik kazanamaz; ama fikri sizden duyan ya da başka bir yerde okuyan biri, siz yazmadan önce onu buraya yazabilir. Bu yüzden değerli ve henüz paylaşılmamış fikirlerin **özel** yazılması ve sızıntıdan önce kaydedilmesi önerilir.
2. **Otoriteye bağlı değildir; otoriteden bir şey de vaat etmez.** Bitcoin'in bir devletin parası olmadığı gibi, bu defter de bir kurumun tescili değildir: hiçbir makamın onayına ihtiyaç duymaz ve hiçbir makamın onayını vaat etmez. Ürettiği şey **kayıtlı sahiplik ve zaman kaydıdır**; bunun bir ortamda ne kadar ağırlık taşıdığına o ortam karar verir.
3. **Kalıcılık iki yönlüdür.** Yazılan şey silinemez. PUBLIC içerik sonsuza dek herkese açıktır; PRIVATE içerik şifrelidir ama şifreli hâliyle sonsuza dek herkesin elindedir. Bugünün şifrelemesi gelecekte kırılırsa şifreli kayıtlar açılabilir. Gerçekten çok uzun ömürlü sırlar için içeriğin kendisini değil, özetini yazmak daha güvenlidir.
4. **Küçük ağ riski.** Lansmanda ağ tek bir madenci (kurucu) ve iki seed düğümüyle başlar. Bu durumda defterin güvenliği esas olarak Bitcoin çıpasına dayanır (§8); çıpadan önceki son 144 blok iş kanıtı bakımından zayıftır. Önemli devir ve ödemeler için 6 onay beklenmesi önerilir. Madenci sayısı arttıkça bu sınır gevşer.
5. **Zaman.** Blok zamanı madenci beyanıdır; güçlü kanıt çıpalı bloktan gelir, bu da günlük bir çözünürlüktür.
6. **Kaybedilen anahtar kaybedilmiş fikirdir.** Kurtarma ifadesi için merkezi bir geri yükleme yoktur.
7. **Ağın değeri garanti değildir.** HAYAL coininin değerini piyasa belirler.

## 13. Sonuç

Bir ifadenin değeri, çoğu zaman, *ne zaman ve hangi elde yazıldığını* gösterebilmeye bağlıdır. Burada, bu iki bilgiyi (içerik ve kayıt zamanı) üçüncü bir tarafa ihtiyaç duymadan, iş kanıtıyla korunan ortak bir defterde, sahibinin anahtarıyla kilitleyen; özel ya da açık yazılabilen, devredilebilen, satılabilen ve yıllar sonra bağımsız olarak doğrulanabilen bir sistem önerdik. Defter, ağın kendi güvenliğini Bitcoin'e dayayarak başlar ve katılımcı sayısı arttıkça kendi ayakları üzerinde durur.

Bu bir başlangıçtır: fikrimdir'deki bitler, bir insanın bir fikri ifade ediş biçiminin, yazının, görüntünün ve sesin, dijital dünyada kaybolmayacak biçimde var olmasının zeminidir.

---

## Ek A. Protokol parametreleri (sürüm 2)

| | |
|---|---|
| Ağ | mainnet, ağ kimliği `FKMD`; P2P TCP 7717 |
| İmza / özet | Ed25519 / SHA-256 (etiket ayrımlı) |
| Blok iş kanıtı | Argon2id, t=1, m=16 MiB, p=1 |
| Blok süresi | hedef 600 sn; zorluk 144 blokta bir (en çok ×4 / ÷4); durma kuralı 24×600 sn (yalnız o bloğa) |
| Blok gövdesi | ≤ 16 MiB |
| Madenci ödülü | 47.500 HAYAL, her 210.000 blokta yarılanır; üst sınır 21 milyar HAYAL; %5 kurucu payı genesis'te kilitli (dört dilim, yaklaşık yılda bir açılır) |
| Coinbase olgunlaşma | 100 blok |
| Fikir | metin ≤ 10 KiB UTF-8; açık not ≤ 512 bayt; görüntü/klip ≤ 12 MiB; ses ≤ 1 MiB; ≤ 16 başvuru; sayaç uint64 |
| İşlem | ≤ 12 MiB + 1 MiB + 96 KiB; ≤ 128 girdi; ≤ 64 çıktı |
| Spam kuralı | ≤ 64 KiB: hashcash (20–24 bit) **veya** ücret ≥ 1 tane/bayt; 64 KiB üstü: yalnızca ücret |
| Onay | 1 = bloğa girdi; 6 = kesin (devir ve ödeme için önerilir) |
| Çıpa | her 144 blokta bir, OpenTimestamps (Bitcoin) |
| Adres / kurtarma | Bech32m `fkm1…` / BIP-39 24 kelime, SLIP-0010 `m/7717'/0'/i'` |

## Ek B. Genesis

Genesis bloğu **19 Aralık 2026**'da sabitlenmiştir. Bloğun mesajı, 170 baytlık bir cümledir (zincirin kendisinde okunur); Bitcoin referansı olarak **980800. blok** ve hash'i (`0000000000000000000081946f9e07170e4be595c861e9ebcff4dd60c4690fde`) içerilir. Bitcoin blok hash'i önceden bilinemeyeceği için, zincirin bu tarihten önce kurulamayacağının kanıtıdır. Genesis'te yalnızca kurucu payı vardır (arzın %5'i, dört dilimde kilitli). Genesis blok kimliği: `69b4282eaead7c1a852c877b1d4f368e78a18fb1eb78baadcc16e63877c5238e`.

## Kaynaklar

[1] S. Nakamoto, *Bitcoin: A Peer-to-Peer Electronic Cash System*, 2008.
[2] RFC 6962 / RFC 9162, *Certificate Transparency* (Merkle ağacı ve denetim yolları).
[3] RFC 9106, *Argon2 Memory-Hard Function*.
[4] *OpenTimestamps*, Peter Todd, opentimestamps.org.
[5] A. Back, *Hashcash: A Denial of Service Counter-Measure*, 2002.
[6] BIP-39, *Mnemonic code for generating deterministic keys*.
[7] SLIP-0010, *Universal private key derivation from master private key*.
[8] BIP-350, *Bech32m*; RFC 8032, *Ed25519*; RFC 8439 / XChaCha20-Poly1305.

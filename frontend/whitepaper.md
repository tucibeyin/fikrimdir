# fikrimdir: Fikirler İçin Eşler Arası Bir Kayıt Defteri

**Fuli** · fikrimdir.com · Taslak 0.6 · 20 Aralık 2026

---

## Özet

İnsanın bir fikri ifade etme biçimi, bir an için, yazı, görüntü ve sestir: bir şiir, bir şarkı sözü ve ezgisi, bir fotoğraf ve ona eşlik eden birkaç cümle, bir çizim, bir buluşun tarifi. Bu bit dizileri (metin, bir sayfa görüntü, kısa bir ses) birbirini tamamlayarak anlamı oluşturur; görüntü ve ses isteğe bağlıdır, boş da bırakılabilir. Biz bu ifadenin **kendisini**, bir kuruma ya da otoriteye bağlı kalmadan, yıllar sonra bile gösterilebilecek biçimde dijital dünyaya yazmak istiyoruz. Bunun için fikri (en çok 10 KiB metin, 12 MiB'a kadar bir görsel ya da yaklaşık bir dakikalık klip ve 1 MiB ses) iş kanıtıyla korunan bir zincirin içine yazan, merkezi bir yazıcısı olmayan, eşler arası bir defter öneriyoruz. Kayıt, onu taşıyan telif çıktısıyla birlikte devredilebilir ve satılabilir. Fikir **özel** (şifreli; yalnızca sahibi açar) ya da **açık** yazılır; özel bir kayıt sonradan, geri alınamaz biçimde açıklanabilir. Defterin başlıkları günlük olarak Bitcoin'e damgalanır; böylece kaydın zamanı bağımsız olarak doğrulanabilir. Protokol ve kurallar belgelenmiştir.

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

Sistem, Bitcoin gibi, hiçbir otoriteye dayanmaz ve bir otoritenin tanımasına ihtiyaç duymaz: kayıt, kuralları sağlayan herkesçe doğrulanabilir. Sınırımız da açıktır: defter, bir içeriğin defterde *ilk ne zaman yazıldığını* ve hangi anahtarın sahibi olduğunu kanıtlar; fikri ilk düşüneni göstermez. telif coininin değeri garanti değildir. Bu sınırlar §12'de ayrıntılıdır. Protokol ve kurallar belgelenmiştir.

Belgenin geri kalanı iki bölümdür. **Bölüm I** (§2–§12) protokolü anlatır: fikir çıktıları, bloklar, iş kanıtı, ağ ve teşvik (§2–§5), gizlilik ve devir (§6–§7), Bitcoin çıpası ve kanıt paketi (§8–§9), spam, maliyet ve anahtarlar (§10–§11), tehdit modeli ve sınırlar (§12). **Bölüm II** (§13–§22) aynı protokolü matematiksel olarak modeller ve kanıtlar: durum modeli ve değişmezler, iş kanıtı süreci, zorluk ayarı ve canlılık, arz takvimi, çifte harcama olasılığı, çıpanın güvenlik indirgemesi, gizlilik, atomik takas ve depolama ekonomisi. Okuyucu yalnızca protokolü merak ediyorsa Bölüm I yeter. Parametreler lansman sürümü (protokol sürümü 2) içindir.

## 2. Fikir çıktıları

**Ad ve semboller.** Ağın adı **fikir**'dir; zincirin yerel coini **telif**, borsa sembolü **TELIF**'tir. İnsanların hayal ettiği, düşündüğü ve ifade ettiği şeyler (yazı, görüntü, ses) fikir ağına yazılır, sahibinin anahtarında kayıtlı kalır ve telif coiniyle el değiştirir. Ağda **iki coin** vardır: telif (sembol TELIF; eser fikirlerin serbest dolaşan birimi, işlem ücreti ve ödeme) ve **patent** (sembol PATENT; buluş türü fikirlerin birimi). Buluş türü bir fikir yazmak **1 PATENT başvuru harcı yakar** ve kayıt 20 yıllık bir **süre işareti** taşır (yalnız işaret; yasal koruma süresi değildir). Gerçek bir patent başvurusu düşünen biri buluşunu herkese açık (PUBLIC) yazmamalıdır: kamuya açıklama yeniliği bozabilir; PRIVATE kayıt yalnızca taahhüt ve zaman damgası bırakır. Bu, **dijital sahiplik ve zaman kaydıdır**; yasal telif hakkı ya da patent tescilinin yerine geçmez (§12).

Bitcoin gibi, zincirin yerel coini **telif** bir **çıktı** (UTXO) zinciridir: her işlem önceki çıktıları harcar, yeni çıktılar yaratır. Fark şudur: her çıktı **değer + sahip + isteğe bağlı bir fikir kaydı** taşır.

```
çıktı = { değer, sahip (Ed25519 açık anahtar), [fikir kaydı] }
```

Bir fikir kaydı dört türdendir (UPDATE kapalıdır):

| Tür | Anlamı |
|---|---|
| **NEW** | Yeni bir fikri ilk kez yazar. İçerik (not + metin + görüntü + ses) işlemin içindedir. |
| **KEEP** | Fikir aynen devam eder. Çıktı el değiştirirken (devir) kullanılır. |
| **UPDATE** | **Kapalıdır.** Fikrin yeni bir sürümünü yazma işlemidir; genesis'ten itibaren UPDATE içeren işlem geçersizdir. |
| **REVEAL** | Özel bir fikri herkese açar (bkz. §6). |

Bir fikre ilk yazımda, değişmeyecek bir kimlik verilir:

```
fikir_kimliği = SHA-256("FKM-FIKIR-1" ‖ işlem_kimliği ‖ çıktı_sırası)
```

**Değişmezlik: bir fikir bir kez yazılır, kalır.** Yazılmış içerik değiştirilemez ve yeni sürümle üzerine yazılamaz. Bir fikri düzeltmek ya da genişletmek isteyen, yeni bir fikir yazar ve eskisine başvurur (`refs`); iki kaydın zamanı ayrı ayrı korunur. Bunun nedeni basittir: okuyucunun, alıcının ve bir ihtilafta kayda bakanın "bu hangi sürüm?" sorusunu sormaması gerekir. Bir kayıtta yalnızca sahip ve (PRIVATE için) açıklanmışlık durumu değişebilir; içerik değişmez.

**Fikir korunumu:** girdilerdeki her fikir, çıktılarda tam olarak bir yerde devam etmek zorundadır. Bir fikir yok edilemez, ikiye bölünemez, aynı kimlik ikinci kez yaratılamaz. Böylece fikrin sahibi her an tek ve tartışmasızdır: onu taşıyan çıktının sahibi.

**Sınırlar.** Bir fikir, en çok üç parçadan oluşur: düz metin ≤ **10 KiB** (UTF-8; sıkı yazılmış tam bir A4 sayfası), ses ≤ **1 MiB** (yaklaşık bir dakikalık kaliteli ses) ve görüntü alanı ≤ **12 MiB** (tek bir görüntü ya da yaklaşık bir dakikalık 1080p klip); açık not ≤ 512 bayt. Metin boş bırakılamaz, görüntü ve ses bırakılabilir. Bu sınırlar bilinçlidir: bir fikrin anlık ifadesini (söz, ses ve görüntü) taşır. Daha büyük çalışmalar (bir kitap, bir kaynak kod ağacı, uzun metrajlı bir film) kendi yerinde durur; defterde onların **özeti ve tanıtım sayfası** yazılır.

**Başvurular.** Bir fikir, zincirde zaten var olan en çok 16 başka fikre **başvurabilir** (`refs`). Böylece fikirler birleşir: bir film, bir dizi, bir kısa film, bir portre, bir ticari fikir; kendisi birçok fikrin bileşimi olabilir. Başvurulan fikrin sahibi olmak gerekmez; başvuru bir bağdır, sahiplik vermez. Yinelenen, kendine ya da zincirde olmayan bir fikre başvuru geçersizdir.

**Sayaç.** Her fikrin zincirde tutulan bir **sayacı** vardır: fikir yeni yazıldığında 0'dır; her devirde ve açıklamada kural gereği bir artar. Sayacı kimse elle değiştiremez. (Fikrin görüntülenmesi ya da dinlenmesi zincire yazılmaz; bunlar defterin bilemediği olaylardır.)

Görüntü alanı, cüzdan düzeyinde tek bir görüntü yerine **yaklaşık bir dakikalık bir klip** (WebM; AV1/VP9) de taşıyabilir. 1080p bir dakika, AV1 ile yaklaşık 11 MB tutar. Böylece bir fikir **metin, görüntü (ya da kare dizisi) ve ses** olarak, bir insanın dünyayı algıladığı biçime yakın bir bütünlükte yazılabilir. Zincir görüntünün, klibin ve sesin ne olduğuna bakmaz, yalnızca uzunluklarını sınırlar. **Ses**: cüzdan düzeyinde Ogg kabındaki **Opus** (açık bir standart, RFC 6716) ve en ilkel biçim olarak **WAV** kabul edilir. Biçim ve çözünürlük önerisi (1080p, WebP/AV1, üstveri temizlenmiş) cüzdana aittir; bu sayede defterin bir görüntü çözücü kütüphanenin güvenlik açıklarından etkilenmesi önlenir. Tam medyalı tipik bir fikir yaklaşık 12 MB tutar.

## 3. Zaman damgası defteri: bloklar

Çıktıları sıraya koymak ve çifte harcamayı engellemek için Bitcoin'deki çözümü kullanırız: işlemler **bloklarda** toplanır, her blok bir öncekinin kimliğine bağlanır, blok başlığı işlemlerin Merkle kökünü [2] taşır.

```
başlık (92 bayt): sürüm | yükseklik | önceki_blok | merkle_kökü | zaman | zorluk | nonce
blok_kimliği   = SHA-256(başlık)
```

İşlemlerin Merkle ağacı RFC 6962/9162 biçimindedir: yaprak ve düğümler farklı önek alır, tek kalan düğüm çoğaltılmaz. Bu, bir işlemin bir blokta olduğunu yalnızca birkaç yüz baytlık bir denetim yoluyla göstermeyi mümkün kılar (§9).

Bir bloğun gövdesi en çok 16 MiB'dir; hedef blok süresi 10 dakikadır. Zorluk her blokta ASERT ile ayarlanır (mutlak bir programa göre, yarım ömür 4 saat; ayrıntı §16.5): ağ aniden küçülürse hedef zamanla kendiliğinden kolaylaşır, büyürse zorlaşır; bir madenci zaman damgasıyla zorluğu kalıcı olarak düşüremez (zaman damgası ileri sınırı 2 saattir). Yalnız ilk iki blok (ASERT çıpası oluşana kadar) başlangıç hedefini kullanır.

**Sertleştirme kuralları (genesis'ten).** Blok 2'den itibaren zorluk her blokta **ASERT** ile ayarlanır (144'lük pencere ve durma kuralı kalkar; §16.5), blokta ücret ödemeyen işlem sayısı en çok 32'dir (§10) ve çıktı sahibi geçerli, küçük mertebesiz bir Ed25519 anahtarı olmalıdır. Kurallar zincirin başından geçerlidir; ayrı bir çatal yoktur.

## 4. İş kanıtı

Bir blok, başlığının **Argon2id** [3] özetinin zorluk hedefinin altında olmasıyla geçerlidir:

$$\mathrm{Argon2id}\bigl(\text{başlık};\ \text{tuz}=\texttt{fikrimdir-pow-v1},\ t=1,\ m=16\ \text{MiB},\ p=1\bigr)\ \le\ \text{hedef}$$

Argon2id bellek-yoğun bir işlevdir: her deneme 16 MiB bellek ister. Bunu bilinçli olarak seçtik: amaç, birkaç özel donanım sahibinin değil, sıradan bilgisayar sahiplerinin de madencilik yapabildiği bir ağdır. Parametreler kasten hafiftir (bir deneme ≈ 50 ms); defterin güvenliğini bu parametrelere tek başına yüklemeyiz, ikinci bir katmanla (§8, Bitcoin çıpası) tamamlarız. Lansman zorluğu blok başına ≈ 63.000 denemedir ve kodlanmıştır.

En iyi zincir, kümülatif işi en çok olandır. Bu node'larda ek bir **politika** olarak, 144 bloktan derin bir yeniden düzenleme (reorg) reddedilir; bu bir konsensüs kuralı değil, kendi node'unuzun kendini koruma ayarıdır.

## 5. Ağ ve teşvik

Ağ Bitcoin'inkine benzer şekilde işler:

1. Yeni işlemler tüm düğümlere yayılır.
2. Her madenci, geçerli işlemleri bir bloğa toplar ve iş kanıtı arar.
3. Bulan, bloğu yayar; düğümler bloğu yalnızca tüm işlemler geçerliyse kabul eder.
4. Düğümler, kabul ettikleri bloğun üzerine yeni blok aramaya geçerek onu onaylar.

Kimse ağın "sahibi" değildir. fikrimdir.com yalnızca ağın ilk seed düğümü, ilk madencisi, web cüzdanı ve gezgini olarak başlar; herkes kendi düğümünü, cüzdanını ve madencisini çalıştırabilir.

**Teşvik.** Her bloğun ilk işlemi (coinbase) madenciye yeni telif basar: **47.500 TELIF**, her 210.000 blokta (≈ 4 yıl) yarıya iner. Ödül, **100 TELIF**'e inene kadar yarılanır (9. yarılanma, ≈ 36 yıl) ve sonra **sonsuza kadar 100 TELIF/blok olarak sabit kalır** (kuyruk emisyonu): madenci ödülü hiç bitmez, zincirin güvenliği ücretlere muhtaç kalmaz. Arzın sabit bir üst sınırı yoktur; ilk 36 yılda ≈ 19,91 milyar blok ödülüyle çıkar, ardından yılda ≈ 5,3 milyon eklenir (yıllık enflasyon %0,03'ten başlayıp sıfıra yaklaşır). **1,05 milyar (≈ %5) kurucu payıdır**. Kurucu payı genesis bloğunda açıkça yazılıdır, tek bir adrese aittir ve dört eşit dilimde **kilitlidir**: her dilim, 52.500, 105.000, 157.500 ve 210.000. blokta (yaklaşık yılda bir) harcanabilir hale gelir. Genesis'te başka coin yoktur. Ödüller 100 blok sonra harcanabilir. Madenciye ayrıca işlemlerin ücretleri gider. telif'in değerini piyasa belirler; protokol hiçbir fiyata (dolar dahil) güvenmez ve değer vaadinde bulunmaz.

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

**Atomik alışveriş.** Bir işlem birden çok sahibin girdisini birleştirebilir ve her sahip yalnızca kendi girdisini imzalar. Satıcının fikir çıktısı ile alıcının telif çıktıları aynı işlemde yer alır: ya hepsi geçer ya hiçbiri. Akış üç adımdır: alıcı bir **teklif** hazırlar; satıcı işlemi kurup fikir girdisini imzalar (PRIVATE'ta anahtarı alıcıya sarar); alıcı işlemin teklifine uyduğunu denetler (fazla ödeme yok, fikir gerçekten kendisine geliyor), kendi girdilerini imzalar ve yayar. Ne satıcı ödenmeden fikri vermiş, ne alıcı fikri almadan ödemiş olur. Aracı, emanetçi gerekmez.

## 8. Bitcoin çıpası

Küçük bir ağda iş kanıtı tek başına zayıftır: birkaç madencili bir ağda çoğunluğu alan biri geçmişi yeniden yazabilir. Bunu gizlemek yerine ikinci bir güvence katmanı ekliyoruz.

Her **36 blokta bir** (yaklaşık altı saatte bir; 144'ün katları da bu kümededir) defterin o blok kimliği **OpenTimestamps** [4] aracılığıyla Bitcoin'e damgalanır. 32 baytlık bir özet, takvim sunucuları aracılığıyla bir Bitcoin işlemine toplanır ve birkaç saat içinde Bitcoin zincirine sabitlenir. Sonuç, bu bloğun (ve dolayısıyla önceki tüm blokların) **o Bitcoin bloğundan daha geç olmadığının** kanıtıdır. Bu kanıt, onu doğrulamak isteyen herkesin kendi Bitcoin düğümüyle bağımsız denetleyebileceği bir `.ots` dosyasıdır; bize güvenmenizi gerektirmez.

Bu iki şeyi sağlar:

1. **Zaman:** blok başlığındaki zaman damgası madenci beyanıdır (Bitcoin'deki gibi gevşektir). Güçlü zaman kanıtı, kaydın bağlandığı çıpalı blok üzerinden Bitcoin'den gelir.
2. **Yeniden yazmaya direnç:** çıpalı bloğu içermeyen bir geçmiş, Bitcoin'in iş gücünü yenmedikçe geçersiz sayılır. Defterin bu noktaya kadar olan geçmişi için güvenlik, defterin kendi küçük iş gücünden değil Bitcoin'den kiralanır.

Çıpa konsensüs değil politikadır: güvenlik duvarıdır, ama ağı belirleyen kural değildir. Uygulamada Bitcoin'de onaylanan çıpalar bir **kontrol noktası** dosyasına yazılır; node, bu noktalarla çelişen bir bloğu ya da noktayı geri alacak bir yeniden düzenlemeyi (daha çok iş taşısa bile) reddeder. Böylece çıpalı geçmiş fiilen Bitcoin kadar sağlam olur; çıpadan sonraki bloklar yine yalnız iş kanıtıyla korunur.

## 9. Kanıt paketi ve basitleştirilmiş doğrulama

Bir kaydı doğrulamak için tüm zinciri indirmek gerekmez. **Kanıt paketi**, tek bir JSON dosyasıdır:

- kaydı taşıyan **ham işlem**,
- işlemin blokta bulunduğunu gösteren **Merkle denetim yolu**,
- o bloktan en yakın çıpalı bloğa kadar **blok başlıkları** (her biri 92 bayt; en çok 144),
- çıpalı bloğun **Bitcoin damgası** (`.ots`).

Doğrulayıcı (ağa ve bize ihtiyaç duymaz) şunları denetler: işlem gerçekten bu fikri taşıyor; Merkle yolu ilk başlığın köküne varıyor; başlıklar birbirine bağlı ve her birinin Argon2id iş kanıtı kendi hedefini sağlıyor; `.ots` dosyasının damgaladığı özet çıpalı bloğun kimliğine eşit. Son adım, Bitcoin'deki onayın kendisidir ve bağımsız bir `ots verify` ile yapılır.

Paket, sahibinin elindeki taşınabilir bir **kayıt belgesidir**: fikrimdir.com kapansa bile, defter başka düğümlerde yaşadığı sürece ve paket elinizdeyse, kaydınızı kanıtlayabilirsiniz. Hafif istemciler yalnızca başlıkları izler: yılda yaklaşık 5 MB.

## 10. Spam ve maliyet

Defterde yazı yazmak bedavaysa defter çöp doldurulur; ücret zorunluysa telif'i olmayan yeni biri giremez. Bu iki ucu şöyle dengeliyoruz: bir işlem **hashcash [5] kanıtı veya ücret** taşır; biri yeter.

- **Hashcash:** işlem boyutuna göre 20–24 bitlik küçük bir iş kanıtı (sıradan bir bilgisayarda saniyeler mertebesinde bir hesap); yalnızca **64 KiB'a kadar** işlemlerde geçerlidir. Elinde hiç telif olmayan bir kullanıcı, **girdisiz bir "serbest mint"** ile ilk fikrini yazabilir. Ağa girmenin kapısı budur.
- **Ücret:** bayt başına en az 1 tane ($1\ \text{TELIF}=10^{8}$ tane). **64 KiB'tan büyük işlemler (ses ve video içerenler) yalnızca ücretle yazılır**; 12 MB'lık tam bir fikir ≈ 0,12 TELIF öder. Ücret ödeyen hashcash çözmez.
- **Kota:** blok 2'den itibaren bir blokta ücret ödemeden (yalnız hashcash ile) girebilen işlem sayısı en çok **32**'dir (≈ 2 MiB). Hashcash kısa ve ucuz olduğundan, kota olmadan bir saldırgan blokları bedava işlemlerle doldurabilirdi; ücret ödeyen işlemler bu kotadan etkilenmez. Düğümlerin bellek havuzu da ücretsiz işlemlere en çok onda birini ayırır ve dolunca bayt başına ücreti en düşük işlemi tahliye eder.
- **Uyarlanabilir hashcash:** blok 300'den itibaren ücretsiz (yalnız hashcash'li) işlemlerden istenen iş, son 144 bloktaki yoğunluğa göre artar: blok başına ortalama 8 ücretsiz işlemin üstünde her 288'lik artış +1 bit ekler, en çok +12 bit (kota dolu pencerede küçük bir işlem birkaç CPU dakikası ister). Yük kalkınca ek iş kendiliğinden sıfırlanır. Ücret ödeyen işlem etkilenmez; içerik süzgeci yoktur.

**Büyüme.** En kötü durumda (bütün bloklar tamamen dolu) defter yılda ≈ 0,88 TB (≈ 820 GiB) büyür (günde ≈ 2,25 GiB; tam medyalı yaklaşık 190 fikir). Bunu bayt başına ücret ve blok sınırı sınırlar. Bu bilinçli bir sınırdır: defter dünyanın bütün sesini ve görüntüsünü değil, **seçilmiş fikirleri** taşır. Devirler (≈ 300 bayt) ucuzdur. Kaldırma (pruning) kayıtların kalıcılığını bozduğundan arşiv düğümleri her şeyi tutar; düğüm işletme yükünü hafifletmek için ileride budanmış düğüm türü eklenebilir.

## 11. Anahtarlar, cüzdan ve kurtarma

Kimlik, bir **Ed25519** anahtarıdır. Cüzdan, **24 kelimelik BIP-39** [6] kurtarma ifadesinden SLIP-0010 [7] ile anahtar türetir; aynı anahtardan şifreleme için X25519 çıkar. Adresler `fkm1…` biçimindedir (Bech32m [8], sağlama toplamlı).

Cüzdan, tarayıcıda çalışan bir WebAssembly (anahtarlar sayfadan çıkmaz) ya da komut satırı aracı olarak çalışır; **sunucu hiçbir zaman özel anahtarı, kurtarma ifadesini veya çözülmüş özel içeriği görmez**. Kurtarma defterden yapılır: fikrin sarılı anahtarı çıktının içindedir; 24 kelimeyle tüm bakiye ve fikirler bulunur. Kelimeleri kaybeden, fikrine erişimi kaybeder; bunu geri getirecek kimse yoktur.

## 12. Tehdit modeli ve açık sınırlar

Bir kayıt defteri, hangi iddiaları **yapmadığını** da açıkça söylemelidir.

1. **Öncelik, ilk kaydedeni gösterir; ilk düşüneni değil.** Defter, bir içeriğin defterde ilk kez *ne zaman yazıldığını* ve hangi anahtarın sahibi olduğunu kanıtlar. Sizin kaydınızdan sonra aynı içeriği yazan biri öncelik kazanamaz; ama fikri sizden duyan ya da başka bir yerde okuyan biri, siz yazmadan önce onu buraya yazabilir. Bu yüzden değerli ve henüz paylaşılmamış fikirlerin **özel** yazılması ve sızıntıdan önce kaydedilmesi önerilir.
2. **Otoriteye bağlı değildir; otoriteden bir şey de vaat etmez.** Bitcoin'in bir devletin parası olmadığı gibi, bu defter de bir kurumun tescili değildir: hiçbir makamın onayına ihtiyaç duymaz ve hiçbir makamın onayını vaat etmez. Ürettiği şey **kayıtlı sahiplik ve zaman kaydıdır**; bunun bir ortamda ne kadar ağırlık taşıdığına o ortam karar verir.
3. **Kalıcılık iki yönlüdür.** Yazılan şey silinemez. PUBLIC içerik sonsuza dek herkese açıktır; PRIVATE içerik şifrelidir ama şifreli hâliyle sonsuza dek herkesin elindedir. Bugünün şifrelemesi gelecekte kırılırsa şifreli kayıtlar açılabilir. Gerçekten çok uzun ömürlü sırlar için içeriğin kendisini değil, özetini yazmak daha güvenlidir.
4. **Küçük ağ riski.** Lansmanda ağ tek bir madenci (kurucu) ve iki seed düğümüyle başlar. Bu durumda defterin güvenliği esas olarak Bitcoin çıpasına dayanır (§8); son çıpadan sonraki bloklar (en çok 36 blok ve çıpa derinliği) iş kanıtı bakımından zayıftır. Önemli devir ve ödemeler için 6 onay beklenmesi önerilir. Madenci sayısı arttıkça bu sınır gevşer.
5. **Zaman.** Blok zamanı madenci beyanıdır; güçlü kanıt çıpalı bloktan gelir, bu da günlük bir çözünürlüktür.
6. **Kaybedilen anahtar kaybedilmiş fikirdir.** Kurtarma ifadesi için merkezi bir geri yükleme yoktur.
7. **Ağın değeri garanti değildir.** telif coininin değerini piyasa belirler.

---

**Bölüm II: Matematiksel model ve analiz**

Bu bölüm, yukarıda anlatılan protokolün özelliklerini **kanıtlar**. Kanıtlar, protokolün kodlanmış kurallarına (Ek A) ve §13'te sayılan açık varsayımlara dayanır; her teorem hangi varsayıma dayandığını söyler. Kanıtı yalnızca bir eskiz olan ya da bilinen bir sonuca dayanan yerler bunu belirtir. Sayısal değerler belgeyle birlikte yeniden üretilebilir hesaplarla bulunmuştur.

## 13. Gösterim, varsayımlar ve saldırgan modeli

**Gösterim.**

| Simge | Anlamı |
|---|---|
| $H$ | SHA-256 (etiket ayrımlı kullanılır: $H(\text{etiket}\,\Vert\,\dots)$) |
| $\tau$ | hedef blok süresi $=600$ sn |
| $T$ | blok hedefi (başlıktaki `bits`'ten çözülür); geçerli blok: $\mathrm{Argon2id}(\text{başlık})\le T$ |
| $W$ | bir blok için beklenen deneme sayısı (iş), $W = 2^{256}/(T+1)$ |
| $N$, $S_0$ | yarılanma aralığı $N=210\,000$ blok; $S_0=47\,500$ TELIF $=47\,500\cdot 10^{8}$ tane |
| $q$, $p$ | saldırganın ve dürüst ağın hesaplama gücü oranları, $p+q=1$ |
| $\Delta$ | bir bloğun ağa yayılma gecikmesi |
| $\sigma_n$ | ilk $n$ bloğun işlenmesinden sonraki **durum** (§14) |

**Varsayımlar.** Aşağıdaki sonuçlar şu varsayımlar altında geçerlidir; hiçbiri protokole özgü değildir.

- **(V1) SHA-256 çarpışma ve ön-görüntü dirençlidir.** Çarpışma bulmak $\approx 2^{128}$, ön-görüntü bulmak $\approx 2^{256}$ işlem ister. Gizlilik analizinde (§19) $H$ ayrıca *rastgele kehanet* olarak modellenir.
- **(V2) Ed25519 imzaları seçilmiş-mesaj saldırısı altında taklit edilemez (EUF-CMA)** [RFC 8032].
- **(V3) XChaCha20-Poly1305 bir AEAD'dir** (IND-CPA gizlilik ve şifreli metin bütünlüğü); 192 bitlik rastgele nonce kullanılır.
- **(V4) Argon2id**, iş kanıtı için rastgele kehanet gibi davranır: her deneme bağımsızdır, başarı olasılığı yalnızca hedefe bağlıdır ve deneme maliyeti sabittir (bir çekirdekte $\approx 50$ ms, 16 MiB bellek).
- **(V5) Eşzamanlılık:** yayılma gecikmesi blok süresinden çok küçüktür ($\Delta \ll \tau$). Bu, Bitcoin analizinin de standart varsayımıdır [1][11].
- **(V6) Saldırgan,** toplam hesaplama gücünün $q$ oranına sahiptir, ağı (ağ zamanını) keyfi bozamaz, V1–V4'ü kıramaz; dürüst düğümlerin saatleri doğru zamandan en çok birkaç dakika sapar.

**Hedef.** Bu varsayımlar altında şunlar gösterilir: (i) durum geçişleri fikri ve değeri korur, tek sahip belirler; (ii) iş kanıtı süreci ölçülebilir bir Poisson sürecidir ve zorluk ayarı bunu hedefte tutar; (iii) ağ küçülse bile zincir ilerler (canlılık); (iv) bir saldırganın onaylanmış bir kaydı geri alma olasılığı onay sayısıyla üstel azalır; (v) Bitcoin çıpası eski geçmişin güvenliğini Bitcoin'e indirger; (vi) gizlilik, taahhüt ve atomik takas iddiaları kriptografik ilkellere indirgenir.

## 14. Durum modeli ve değişmezler

**Tanım 1 (durum).** Defterin durumu $\sigma = (U, F, h)$ üçlüsüdür:

- $U$: harcanmamış çıktılar. Her $u \in U$ bir *çıktı noktası* $(\text{işlem\_kimliği},\ \text{sıra})$ ile anılır ve $(\text{değer},\ \text{sahip},\ \text{kilit},\ [\text{kayıt}])$ taşır.
- $F$: fikir tablosu. Her fikir kimliği $i$ için $F(i) = (\text{sahip},\ \text{çıktı noktası},\ \text{mod},\ \text{sayaç},\ \text{açıklandı})$ tutulur. **$F$'nin anahtar kümesi asla küçülmez:**

$$\operatorname{dom}F_{n} \subseteq \operatorname{dom}F_{n+1}.$$

- $h$: yükseklik.

**Tanım 2 (geçiş).** $\mathrm{Uygula}(\sigma, tx)$, geçerli bir işlemi durum üzerine uygular: girdileri $U$'dan siler, çıktıları ekler, fikir kayıtlarına göre $F$'yi günceller. Geçersiz işlem durumu değiştirmez. Bir blok, sıralı işlemlerin uygulanmasıdır; ilk işlem ödül işlemidir (coinbase). Durum $\sigma_n$, **yalnızca** ilk $n$ bloğun sırasının işlevidir:

$$\sigma_n \;=\; \mathrm{Uygula}\bigl(\cdots\mathrm{Uygula}(\sigma_0, B_1)\cdots,\ B_n\bigr).$$

Aynı blok dizisini işleyen her düğüm aynı $\sigma_n$'yi bulur (kural belirleyicidir, rastgelelik ve yerel saat içermez).

**Teorem 1 (fikir korunumu).** Geçerli her işlemde, girdilerin taşıdığı her fikir, çıktıların **tam olarak bir** tanesinde devam eder; bir fikir yok edilemez ve iki çıktıya bölünemez.

*İspat.* Kural gereği her çıktı kaydı $\mathrm{claimed}[i]$'yi işaretler ve bir fikri ikinci kez işaretleyen işlem "fikir iki çıktıda" hatasıyla reddedilir (bölünme yok). İşlem sonunda girdilerdeki her fikir için $\mathrm{claimed}[i]$ doğru değilse işlem "fikir yok edilemez" hatasıyla reddedilir (yok oluş yok). Geçerli işlem bu iki denetimi de geçtiğinden girdideki fikir kümesi, çıktıdaki devam eden fikir kümesine bire bir eşlenir. ∎

**Sonuç 1 (tek sahip).** Her an, bir fikrin sahibi onu taşıyan harcanmamış çıktının sahibidir ve böyle çıktı tam olarak bir tanedir. Fikri devretmenin tek yolu, o çıktıyı harcamaktır; bu da sahibin Ed25519 imzasını gerektirir (V2). Dolayısıyla V2 altında sahip olmayan biri, sahibin rızası olmadan fikri devredemez, güncelleyemez, açıklayamaz.

**Teorem 2 (kimlik benzersizliği, tekrar oynatılamazlık).** Bir fikir kimliği zincirin tarihinde en çok bir kez yaratılır; yaratıldığı işlem bir daha uygulanamaz.

*İspat.* Fikir kimliği

$$i \;=\; H\bigl(\text{“FKM-FIKIR-1”}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{çıktı\_sırası}\bigr)$$

ile türetilir. NEW kaydı yalnızca $i \notin F$ iken geçerlidir ("fikir zaten var" kuralı) ve $F$'nin anahtar kümesi küçülmediğinden, $i$ bir kez yaratıldıktan sonra sonsuza dek $F$ içindedir. Aynı işlem (girdisiz serbest mint dahil) yeniden uygulanırsa aynı kimliği türetir ve reddedilir. İki farklı $(\text{işlem},\text{sıra})$ çiftinin aynı kimliği vermesi, $H$'de çarpışma demektir (V1: $\approx 2^{-128}$ olasılıkla). ∎

*Not.* Bu teorem, girdisiz bir mint işleminin, sahipliği el değiştirdikten sonra bile yeniden oynatılıp geri alınamayacağını söyler (kodda bunu sınayan bir test vardır).

**Teorem 3 (sayaç).** Bir fikrin sayacı, o fikir üzerinde zincirde gerçekleşmiş KEEP ve REVEAL olaylarının sayısına eşittir; NEW'de $0$'dır ve hiçbir geçişte azalmaz. Sayaç, zincirin belirleyici bir işlevidir; kimse onu elle değiştiremez.

*İspat.* Sayaç yalnızca $\mathrm{Uygula}$ içinde, fikri taşıyan çıktının her harcanışında $c \leftarrow c+1$ ile artırılır; başka yazma yolu yoktur. $\sigma_n$ yalnızca blok dizisinin işlevi olduğundan (Tanım 2) sayaç da öyledir. ∎

**Teorem 4 (değer korunumu).** Her normal işlemde girdi değerleri toplamı çıktı değerleri toplamından küçük değildir; fark madenci ücretidir:

$$\sum_{a\,\in\,\text{girdi}} v_a \;\ge\; \sum_{b\,\in\,\text{çıktı}} v_b,\qquad \varphi \;=\; \sum v_a - \sum v_b \;\ge\; 0 .$$

Ödül işleminin değeri tam olarak $\text{Ödül}(h) + \Phi_B$ olmak zorundadır ($\Phi_B$ = o bloktaki ücretler toplamı). Hiçbir işlem, harcanabilir toplam değeri, ödül işlemi dışında artıramaz.

*İspat.* Doğrudan kural: ücret negatif olamaz; ödül işlemi için `ApplyCoinbase`, değerin $\text{Ödül}(h)+\Phi_B$ olduğunu denetler, aksi halde blok reddedilir. ∎

**Sonuç 2 (çifte harcama yok).** Geçerli bir zincirde bir çıktı en çok bir kez harcanır; çünkü harcama çıktıyı $U$'dan siler ve silinmiş bir çıktıya başvuran işlem "bilinmeyen girdi" ile reddedilir. Çifte harcama ancak *iki farklı zincir* arasında mümkündür; o da zincir seçimine (§15, §18) bağlı bir olasılık sorunudur, durum modelinin değil.

## 15. İş kanıtı süreci: Poisson modeli

**Tanım 3.** Bir Argon2id denemesi, hedef $T$ için başarı olasılığı

$$\pi \;=\; \frac{T+1}{2^{256}}$$

olan bağımsız bir Bernoulli denemesidir (V4). $W = 1/\pi$ beklenen deneme sayısıdır. Mainnet'te başlangıç hedefi $W_0 = 63\,000$'dir.

**Teorem 5 (blok aralığı üsteldir).** Ağın toplam deneme hızı $R$ (deneme/sn) ise sonraki bloğa kadar geçen süre $\mathrm{Exp}(\mu)$ dağılır, $\mu = R/W$. Beklenen süre $W/R$'dir; bir $t$ aralığındaki blok sayısı ortalaması $\mu t$ olan Poisson dağılır.

*İspat.* Küçük bir $dt$ aralığında $R\,dt$ deneme yapılır; hiçbirinin başarılı olmama olasılığı

$$(1-\pi)^{R\,dt} \;\longrightarrow\; e^{-\pi R\,dt}$$

(burada $\pi \approx 1{,}6\cdot 10^{-5}$ çok küçüktür). Denemeler bağımsız ve geçmişsiz olduğundan bekleme süresi belleksizdir; belleksiz sürekli dağılım üsteldir. Üstel bekleme sürelerinin toplamı Poisson sayım sürecini verir. ∎

**Sonuç 3.** Aralık için kuyruk olasılığı

$$P(\text{aralık} > t) \;=\; e^{-\mu t}.$$

Hedefte ($\mu = 1/\tau$): 10 dakikalık ortalamada blok aralıklarının $\%36{,}8$'i ($e^{-1}$) 10 dakikadan, $\%13{,}5$'i ($e^{-2}$) 20 dakikadan, $\%0{,}25$'i ($e^{-6}$) 1 saatten uzundur. Bu, sistemin hatası değil, iş kanıtının doğasıdır.

**Maliyet.** $W_0 = 63\,000$ ve deneme başına $\approx 50$ ms ile, 600 sn'lik ortalama için ağın toplam hızı

$$R \;=\; \frac{W}{\tau} \;=\; \frac{63\,000}{600} \;=\; 105\ \text{deneme/sn}$$

gerekir; bu $\approx$ **5,25 çekirdek**'tir ($105 \times 0{,}05$). Yani lansman zorluğu, sıradan birkaç bilgisayarla sürdürülebilecek biçimde seçilmiştir.

**Teorem 6 (yetim blok oranı).** Yayılma gecikmesi $\Delta$ ise bir bloğun, başka bir blokla çakışıp yetim kalma olasılığı

$$1 - e^{-\Delta/\tau} \;\approx\; \frac{\Delta}{\tau}$$

olur.

*İspat.* Bir blok, $\Delta$ süre içinde bir başka blok bulunursa çakışır; Teorem 5'e göre bu olasılık $1 - e^{-\Delta/\tau}$'dur. ∎

*Örnek:* $\Delta = 2,\,10,\,30$ sn için yetim oranı $\%0{,}33$, $\%1{,}65$, $\%4{,}9$. İş kanıtı doğrulaması $\approx 50$ ms sürdüğünden doğrulama gecikmesi bu hesapta ihmal edilebilir.

## 16. Zorluk ayarı, durma kuralı ve canlılık

*Bu bölümün ASERT'ten önceki kuralları (144'lük pencere, durma kuralı) yalnızca blok 0 ve 1 için, yani ASERT çıpası oluşana kadar geçerlidir; blok 2'den itibaren §16.5 geçerlidir.*

**Zorluk ayarı.** Her 144 blokta bir ($h \equiv 0 \pmod{144}$) yeni hedef şöyle bulunur. $A$, önceki 144 bloğun penceresindeki gerçek süredir (ilk ve son blok zaman damgasının farkı, 143 aralık); $E = 143\cdot 600 = 85\,800$ sn beklenen süredir:

$$T' \;=\; T\cdot\frac{\operatorname{clamp}\!\bigl(A,\ E/4,\ 4E\bigr)}{E}\qquad(\text{genesis hedefini aşamaz}).$$

**Teorem 7 (ayar, ortalama).** Ağın hızı bir pencere boyunca sabit ve sıkıştırma devrede değilse, ayardan sonraki ilk pencerede beklenen blok aralığı

$$\tau\cdot\frac{143}{142}\;\approx\;604{,}2\ \text{sn}$$

olur.

*İspat.* $A$, 143 bağımsız $\mathrm{Exp}(\mu)$ değişkeninin toplamıdır: $A \sim \mathrm{Gama}(143,\,1/\mu)$. Yeni iş $W' = W\cdot E/A$ olduğundan yeni ortalama aralık $W'/R = (E/A)/\mu$. Gama dağılımı için $\mathbb{E}[1/A] = \mu/142$, dolayısıyla

$$\mathbb{E}\!\left[\frac{E/A}{\mu}\right] \;=\; \frac{E}{142} \;=\; 600\cdot\frac{143}{142}. \qquad ∎$$

*Yorum.* Küçük bir sistematik yavaşlık ($\%0{,}7$) vardır; Jensen eşitsizliğinden doğar ve Bitcoin'deki (2015 aralığıyla $\approx\%0{,}05$) benzeridir. Penceredeki aralık sayısı küçük olduğundan ayar gürültüsü de büyüktür: $A$'nın göreli standart sapması $1/\sqrt{143}\approx\%8{,}4$'tür.

**Teorem 8 (değişim sınırı).** Tek bir ayarda hedef en çok 4 kat zorlaşır ya da kolaylaşır. Hızı ani olarak $f<1$ oranına düşen bir ağda, bir sonraki ayara kadar beklenen blok aralığı $\tau/f$'dir; 144 blokluk pencere $144\,\tau/f$ sürer. (Örnek: $f = 0{,}1$ iken 10 gün.)

*İspat.* Sıkıştırma tanımı gereği; ikincisi Teorem 5'ten. ∎

Bu bekleme, küçük ağlar için kabul edilemez olabilir; bu yüzden **durma kuralı** vardır.

**Durma kuralı (v2).** Bir blok, ebeveyninin zaman damgası $t_p$'den $D = 24\cdot 600 = 14\,400$ sn (240 dk) ya da daha geç damgalanmışsa, hedefi her tam $D$ aralığı için iki kat kolaylaşır:

$$T_{\text{eff}} \;=\; T\cdot 2^{\lfloor (t - t_p)/D\rfloor}\qquad(\text{genesis hedefini aşamaz}).$$

**Kolaylaşma yalnızca o bloğa uygulanır**; sonraki blok taban hedefe döner.

**Teorem 9 (canlılık).** Ağın, kalibre edildiği hızın $f>0$ katına düştüğünü varsayalım ($\mu = f/\tau$). Ebeveynden sonra $s$ saniye geçmişken blok bulma hızı

$$\lambda(s) \;=\; \mu\cdot 2^{\lfloor s/D\rfloor}$$

olur. Hiçbir blok bulunmama olasılığı, $k=\lfloor t/D\rfloor$ için

$$P(\text{bekleme} > t) \;=\; \exp\!\Bigl(-\mu\,\bigl[\,D\,(2^{k}-1) + (t-kD)\,2^{k}\,\bigr]\Bigr)$$

olur; bu, $t$ büyüdükçe **çift üstel** hızla sıfıra gider. Dolayısıyla her $f>0$ için beklenen bekleme sonludur: zincir, ağ ne kadar küçülürse küçülsün ilerler.

*İspat.* Zamana bağlı tehlike hızı $\lambda(s)$ olan bir süreçte yaşam olasılığı $\exp\!\bigl(-\int_0^t \lambda(s)\,ds\bigr)$'dir. $\lambda$ parçalı sabit olduğundan integral

$$\mu\Bigl[D\,\bigl(1+2+\dots+2^{k-1}\bigr) + (t-kD)\,2^{k}\Bigr] \;=\; \mu\bigl[D(2^{k}-1) + (t-kD)\,2^{k}\bigr]$$

verir. Üstteki $2^{k}$ terimi $t$ ile üstel büyüdüğünden tüm $t$ için kuyruk yakınsaktır. ∎

*Sayısal sonuç* (kural dahil, ayar henüz yapılmamışken beklenen blok aralığı):

| Ağ hızı ($f$) | Kural olmadan | Kural ile (beklenen) | Kuralın devreye girme olasılığı (blok başına) |
|---|---|---|---|
| $1$ (normal) | 10 dk | 10 dk | $e^{-24}\approx 3{,}8\cdot 10^{-11}$ |
| $0{,}5$ | 20 dk | 20 dk | $e^{-12}\approx 6\cdot 10^{-6}$ |
| $0{,}1$ | 100 dk | 96 dk | $\%9$ |
| $0{,}01$ | 16,7 saat | 7,7 saat | $\%79$ |
| $0{,}001$ | 6,9 gün | 18,5 saat | $\%98$ |

Normal işleyişte kural **yok denecek kadar nadir** tetiklenir ($e^{-24}$); yalnızca ağın büyük kısmı çekildiğinde devreye girer.

**Teorem 10 (zaman damgasıyla zorluk düşürülemez).** Bir madenci, yalnızca zaman damgasını ileri alarak durma kolaylaşması elde edemez: bir bloğun kolaylaşması için $t \ge t_p + D$ gerekir, bloğun kabulü için ise $t \le \text{şimdi} + 7200$ sn (gelecek sınırı). Bu ikisi birlikte

$$\text{şimdi} \;\ge\; t_p + D - 7200 \;=\; t_p + 7200$$

verir: doğrulayıcının kendi saatine göre ebeveynin damgasından en az **2 saat** geçmiş olmalıdır. Kolaylaşma ayrıca yalnızca o blokta geçerlidir.

*İspat.* Eşitsizliklerin birleşimi; $D>7200$ seçimi ($D=14\,400$) bunu garanti eder. ∎

*Not.* Eski (v1) kuralda $D=7200$ idi ve kolaylaşan hedef sonraki bloklara taşınıyordu; bu, zaman damgasını ileri alan bir madencinin zorluğu kademeli düşürmesine izin veriyordu. v2 her iki açığı kapatır (blok 85'te etkinleşti; öncesi eski kuralla doğrulanır). Zaman geri alma saldırısına karşı ayrıca: pencere sınırındaki blok ebeveyninden en çok 600 sn geri damgalanabilir ve her blok önceki 11 bloğun **medyanından** (MTP) kesin büyük damgalanmak zorundadır.

**16.5 ASERT (blok 2 ve sonrası).** Küçük bir ağda hesaplama gücü ani değişir (bir madenci gelir ya da ayrılır); 144 blokluk pencere ve $\times 4$ sınırı bu salınımları geç yakalar. Blok 2'den itibaren sonraki bloğun hedefi, mutlak bir programa göre her blokta şöyle hesaplanır:

$$\text{hedef}(h) \;=\; \text{hedef}(A)\cdot 2^{\,\frac{(t_p - t_a^{-})\;-\;600\,(h_p - h_A + 1)}{\tau_{1/2}}} .$$

Burada $A$ çıpa blok (1. blok); $t_p,\,h_p$ yeni bloğun ebeveyninin zamanı ve yüksekliği; $t_a^{-}$ çıpanın ebeveyninin zamanı; $\tau_{1/2} = 14\,400$ sn (4 saat) **yarım ömürdür** (§13'teki blok süresi $\tau=600$ sn'den ayrı bir sabit).

Hesap tamsayı ve sabit noktadır ($2^x$'in kesri 3. derece polinomla, bağıl hata $<\%0{,}013$), tüm düğümlerde birebir aynı sonucu verir ve genesis hedefini aşamaz.

> *Şekil: ASERT hash gücü bir anda dörtte birine düşünce hedefi her blokta üstel olarak kolaylaştırır; blok süresi yaklaşık bir günde hedefe döner.*

**Teorem 16a (program değişmezliği).** Blokların hepsi tam programdaysa ($t_p - t_a^{-} = 600\,(h_p - h_A + 1)$), hedef $A$'nınkine eşittir. Program $\tau_{1/2}$ kadar gerideyse hedef 2 kat kolay, $\tau_{1/2}$ kadar öndeyse yarı kolaydır.

*İspat.* Üs $0$ iken kesir $0$ ve çarpan $65\,536 = 2^{16}$'dır; hedef $2^{16}$ ile çarpılıp 16 bit kaydırılınca aynı kalır. Üs $\pm\tau_{1/2}/\tau_{1/2} = \pm 1$ iken kaydırma $\pm 1$'dir. ∎

**Teorem 16b (hata birikmez; zaman damgası tek bloğu etkiler).** Bir bloğun hedefi yalnız ebeveyninin zaman damgasına, yüksekliğine ve çıpaya bağlıdır. Bir madenci kendi bloğunun zaman damgasını en çok $\mathrm{MaxFutureSeconds} = 2$ saat ileri koyabilir; bu, *sonraki* bloğun hedefini en çok

$$2^{7200/14\,400} \;=\; \sqrt{2} \;\approx\; 1{,}41$$

kat kolaylaştırır ve sonraki dürüst blok programa döner. Sürekli saldırı kazanç sağlamaz: ASERT mutlak programa baktığından zaman damgalarını hep ileride tutmak yalnızca bir kez, sabit bir kayma yaratır (zaman damgalarının ilerleme hızı yine blok başına 600 sn'ye oturur), ve zaman damgası medyan kuralına (§3) ve ileri sınıra bağlıdır. Ayrıca kolaylaştırılmış bloğun iş yükü de küçüktür; en çok iş kuralı (§15) bu zinciri tercih etmez, yani çatal seçiminde bir üstünlük elde edilmez. Bu, eski v1 durma kuralındaki "kolaylaşma sonraki bloklara taşınıyordu" zafiyetini yapısal olarak ortadan kaldırır.

**Teorem 16c (kararlılık).** Sabit hesaplama gücünde, programın gerisi $L_n$ (kümülatif gecikme) için

$$\mathbb{E}\bigl[L_{n+1}-L_n \mid L_n\bigr] \;=\; 600\Bigl(2^{-(L_n - L^{*})/\tau_{1/2}} - 1\Bigr)\;\approx\;-\frac{600\ln 2}{\tau_{1/2}}\,\bigl(L_n - L^{*}\bigr).$$

Yani $L_n$, $L^{*}$ etrafında blok başına

$$1-\frac{600\ln 2}{\tau_{1/2}}\;\approx\;0{,}97$$

çarpanıyla toparlanır (zaman sabiti $\approx 35$ blok, $\approx 6$ saat); durağan sapma

$$\sigma_L \;\approx\; \sqrt{\frac{600^{2}}{2\cdot 0{,}029}}\;\approx\;2{,}5\cdot 10^{3}\ \text{sn},$$

yani hedef gürültüsü yaklaşık $\pm\%13$'tür. Hesaplama gücü $k$ kat düşerse programın $\tau_{1/2}\log_2 k$ kadar geriye gitmesi gerekir: $k=10$ için $\approx 13$ saat, $k=3$ için $\approx 6{,}3$ saat. Yarım ömür bir uzlaşmadır: uzun seçilirse zaman damgası kaldıracı ve gürültü azalır ama küçük bir ağın madenci kaybından toparlanması yavaşlar (Bitcoin Cash 48 saat kullanır, çünkü ağı büyüktür).

*İspat taslağı.* Hedef $T_n = T_0\cdot 2^{L_n/\tau_{1/2}}$ ve ortalama blok süresi hedefle ters orantılıdır; doğrusallaştırma yukarıdaki kararlı geri besleme katsayısını verir. ∎

ASERT, blok 2'den itibaren durma kuralının yerini alır: uzun bir durmanın ardından ilk blokun zaman damgası programdan çok geride olduğundan hedef kendiliğinden üstel olarak kolaylaşır.

## 17. Teşvik, arz ve takvim

**Tanım 4.** Blok ödülü ve kuyruk ödülü

$$\text{Ödül}(h) \;=\; \max\!\Bigl(\Bigl\lfloor \frac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_{\text{kuyruk}}\Bigr)\ \text{tane},\qquad T_{\text{kuyruk}} = 100\cdot 10^{8}$$

olarak tanımlanır ($S_0/2^{8} = 185{,}5 > 100 > S_0/2^{9} = 92{,}8$ olduğundan ödül 9. yarılanma döneminden itibaren $T_{\text{kuyruk}}$'tur). Kurucu payı $F_0 = 1\,050\,000\,000$ telif'tir ve genesis'te dört eşit dilimde kilitlidir: dilim $k \in \{1,2,3,4\}$, $h \ge 52\,500\cdot k$ yüksekliğinde harcanabilir.

**Teorem 11 (arz büyümesi).** $h \ge 9N$ için, $h$ yüksekliğine kadar blok ödülüyle çıkan toplam

$$E(h) \;\le\; N\,S_0\,\bigl(2 - 2^{-8}\bigr) + (h - 9N)\,T_{\text{kuyruk}}$$

olur ($N S_0 (2-2^{-8}) \approx 19{,}91$ milyar telif). Toplam arz $E(h)+F_0$'dır. Yıllık yeni arz oranı

$$\frac{T_{\text{kuyruk}}\cdot 52\,560}{E+F_0}$$

monoton azalır ve $0$'a yakınsar; arzın sabit bir üst sınırı yoktur. Tutar gösterimi 63 bitle (`MaxMoney`) sınırlı olduğundan bu sınıra $\approx 13\,000$ yılda ulaşılır.

*İspat.* Teorem 4'e göre arz yalnızca ödül işlemleriyle artar. İlk dokuz dönemde ($N$ blok) ödül $\lfloor S_0/2^k\rfloor \le S_0/2^k$'dır; toplam

$$\sum_{k=0}^{8} \frac{N S_0}{2^{k}} \;=\; N S_0\,\bigl(2 - 2^{-8}\bigr).$$

$N S_0 = 210\,000 \cdot 47\,500 = 9\,975\,000\,000$ telif olduğundan bu $\approx 19{,}91$ milyardır. Sonraki her blok tam $T_{\text{kuyruk}}$ basar. Tam sayı kırpması ve yükseklik 0'ın (genesis) ödülünün basılmaması toplamı yalnızca azaltır. Oran: payda büyüdükçe küçülür. ∎

> *Şekil: TELIF blok ödülü. Her 210.000 blokta (≈ 4 yıl) yarılanır, tabana (T) inince sonsuza kadar sabit kalır.*

> *Şekil: TELIF toplam arzı. İlk 36 yılda ≈ 19,9 milyar blok ödülüyle çıkar; sonra arz doğrusal ve çok yavaş büyür, sabit bir tavan yoktur.*

**Sonuç 4 (yayılım takvimi).** Yılda $\approx 52\,560$ blok varsayımıyla blok ödülüyle çıkan toplam miktar (milyar TELIF):

| Yıl | 1 | 2 | 4 | 8 | 12 | 16 | 20 | 40 |
|---|---|---|---|---|---|---|---|---|
| Birikimli | 2,50 | 4,99 | 9,98 | 14,97 | 17,46 | 18,71 | 19,33 | 19,93 |

36. yıldan sonra kuyruk ödülü yılda $\approx 0{,}005$ milyar ekler (100. yılda toplam $\approx 20{,}25$ milyar).

**Patent coini.** Her blokta madenciye telifle birlikte patent de basılır: başlangıç ödülü $S_0/10 = 4\,750$, aynı yarılanma, $T_{\text{kuyruk}}/10 = 10$ PATENT kuyruk ödülüyle sonsuza kadar sürer; arzın sabit üst sınırı yoktur. Genesis'te kurucuya 105 milyon PATENT (telif payının onda biri), aynı dört dilimde kilitli. **Varlık korunumu:** her işlemde telif dışındaki her varlık $a$ için

$$\sum_{\text{girdi}} v^{(a)} \;=\; \sum_{\text{çıktı}} v^{(a)} \;+\; \text{yakılan}^{(a)}$$

geçerlidir; tek istisna, buluş türü her yeni fikir için yakılan $1$ PATENT'tir (**Teorem 11a**). Telif ile patent birbirine dönüşemez ve patent yalnızca blok ödülüyle doğar. İşlem ücreti her zaman telif iledir.

(Kurucu payı ayrıca, 52.500, 105.000, 157.500 ve 210.000. bloklarda açılan dörde bölünmüş 1,05 milyardır.) Yılda çıkan yeni miktar ilk dört yıl $\approx 2{,}50$ milyar, sonraki dört yıl $\approx 1{,}25$ milyar, sonra yarıya düşerek devam eder. Yarılanma, Bitcoin'deki gibi düşen bir yayılım hızı yaratır: yıllık **yeni arz / mevcut arz** oranı monoton azalır.

**Teorem 12 (kilit sertliği).** Kilitli bir kurucu çıktısını, kilit yüksekliğinden önce harcayan hiçbir işlem geçerli blokta yer alamaz.

*İspat.* $\mathrm{Uygula}$, çıktının harcandığı yüksekliği $\text{Kilit}$ ile karşılaştırır ve $h<\text{Kilit}$ ise reddeder; kilit çıktının içindedir ve değiştirilemez (çıktı yalnızca harcanarak değişir). ∎

**Madencilik ekonomisi (model, teorem değil).** Bir madencinin deneme başına maliyeti $e$ (elektrik ve donanım amortismanı) ve bir telif'in fiyatı $P$ ise, bir deneme başına beklenen gelir $\pi\cdot P\cdot(\text{Ödül}+\text{ücret})$'tir. Katılımın serbest olduğu bir dengede, ağ, marjinal madencinin kârı sıfır olana dek büyür:

$$P\cdot\bigl(\text{Ödül}+\text{ücret}\bigr) \;=\; W\cdot e\qquad(\text{blok başına sıfır-kâr koşulu}).$$

Sağ taraf bir bloğu bulmanın toplam maliyetidir; sol taraf bloğun getirisidir. Buradan çıkan şey şudur: ağın **güvenlik bütçesi**, blok başına $P\cdot(\text{Ödül}+\text{ücret})$'tir ve fiyat düştükçe iş kanıtı güvenliği (zorluk) de düşer. Bu yüzden küçük bir ağda güvenliğin bir kısmı dışarıdan, Bitcoin çıpasından kiralanır (§18). Dürüst madenciliğin teşvik uyumluluğu konusunda bilinen sonuç şudur: $q$ küçük olduğunda ($\gamma=0$ için $q<1/3$) dürüst madencilik bencil madenciliğe (selfish mining) karşı en iyi yanıttır [10]; bu sonucu burada yeniden kanıtlamıyoruz.

## 18. Güvenlik analizi: çifte harcama ve Bitcoin çıpası

**Model.** Bir saldırgan, alıcıya bir işlem gösterir; alıcı $z$ onay bekledikten sonra malı teslim eder. Saldırgan bu sırada gizli bir zincirde aynı çıktıyı kendine harcar ve sonra dürüst zinciri geçmeye çalışır. Her yeni blok bağımsız olarak olasılık $p$ ile dürüst ağdan, $q$ ile saldırgandan gelir (Teorem 5; $p+q=1$).

**Teorem 13 (yakalama olasılığı).** Saldırgan dürüst zincirin $z$ blok gerisindeyse ve $q<p$ ise, bir gün onu yakalama olasılığı

$$P_{\text{yakala}}(z) \;=\; \Bigl(\frac{q}{p}\Bigr)^{z}\qquad(q\ge p\ \text{ise}\ 1)$$

olur.

*İspat.* Aradaki fark $D_n$ bir rastgele yürüyüştür: dürüst blokta $+1$ (olasılık $p$), saldırgan blokta $-1$ (olasılık $q$). $r$, farkın bir kademe azalma olasılığı olsun. İlk adımda ya saldırgan hemen bulur ($q$) ya da dürüst bulur ($p$) ve fark bir artar; sonra iki kademe düşmesi gerekir:

$$r \;=\; q + p\,r^{2}.$$

Kökler $r=1$ ve $r=q/p$'dir; $q<p$ iken yürüyüşün sürüklenmesi dürüst tarafa olduğundan geçerli kök küçük olan $q/p$'dir. $z$ kademe, birbirinden bağımsız $z$ kademenin ardışık düşmesi olduğundan olasılık $r^{z}$'dir. $q\ge p$ ise yürüyüş sıfıra mutlaka döner. ∎

**Teorem 14 (Nakamoto, Poisson incelemesi).** Dürüst ağın $z$ bloğu bulması sırasında saldırganın gizli zincirde yaptığı ilerleme, $\lambda = z\,q/p$ ortalamalı Poisson olarak yaklaşıklanır. Saldırganın sonunda başarılı olma olasılığı

$$P(z,q) \;=\; 1 - \sum_{k=0}^{z} \frac{e^{-\lambda}\lambda^{k}}{k!}\Bigl(1 - \Bigl(\frac{q}{p}\Bigr)^{z-k}\Bigr).$$

*İspat eskizi.* Saldırganın $k$ blok bulma olasılığı Poisson'dur; $k\ge z$ ise zaten yakalamıştır, $k<z$ ise Teorem 13'ten $(q/p)^{z-k}$ ile yakalar. Toplam olasılık kuralı yukarıdaki ifadeyi verir [1]. ∎

*Sayısal sonuç.* Aşağıda $P(z,q)$ değerleri verilmiştir (bu belgenin hesaplarıyla üretilmiştir; $q=0{,}1$, $z=6$ için Nakamoto'nun orijinal tablosundaki $0{,}0002428$ ile örtüşür):

| $q$ ↓ / $z$ → | 1 | 3 | 6 | 12 | 24 |
|---|---|---|---|---|---|
| $0{,}10$ | $0{,}205$ | $0{,}0132$ | $0{,}000243$ | $9\cdot 10^{-8}$ | $1\cdot 10^{-14}$ |
| $0{,}20$ | $0{,}416$ | $0{,}103$ | $0{,}0143$ | $0{,}00029$ | $1{,}4\cdot 10^{-7}$ |
| $0{,}30$ | $0{,}628$ | $0{,}325$ | $0{,}132$ | $0{,}0236$ | $0{,}00081$ |
| $0{,}40$ | $0{,}829$ | $0{,}664$ | $0{,}504$ | $0{,}306$ | $0{,}120$ |
| $0{,}45$ | $0{,}920$ | $0{,}844$ | $0{,}766$ | $0{,}651$ | $0{,}490$ |

> *Şekil: Nakamoto'nun hesabı (Teorem). Hash gücünün oranı q arttıkça güvenli olmak için gereken onay sayısı z hızla artar.*

Başarı olasılığını $0{,}001$'in altına düşürmek için gereken onay sayısı: $q=0{,}10$ için $z=5$, $0{,}20$ için $11$, $0{,}30$ için $24$, $0{,}40$ için $89$. **Yorum:** önerdiğimiz 6 onay, saldırganın ağ gücü $\%10$'a kadar olduğunda güvenli sayılabilir; $\%30$'da yeterli değildir. Çoğunluğu ($q\ge 1/2$) elinde tutan bir saldırgan her zaman başarır; iş kanıtı bu durumda hiçbir güvence vermez.

**Küçük ağ gerçeği.** Lansmanda iş gücünün büyük kısmı tek bir tarafın (kurucu) elindedir; yani $q$ küçük olduğunun garantisi **yoktur**. Bu yüzden önceki iki teoremin sonuçlarına tek başına güvenmiyoruz ve ikinci bir katman ekliyoruz.

**Tanım 5 (çıpa).** Çıpalar 36 blokta bir atılır; aşağıdaki analiz bunların alt kümesi olan 144'ün katlarını kullanır (daha sık çıpalama yalnızca daha sıkı bir sınır verir). $j$'inci çıpa, $B = \text{blok}_{144j}$ kimliğinin OpenTimestamps ile bir Bitcoin işlemine toplanıp $\beta_j$ Bitcoin bloğuna girmesidir.

**Teorem 15 (çıpa).** V1 altında, $\beta_j$ Bitcoin zincirinde $d$ blok derinliğinde onaylıysa, $B$'den ($\le 144j$. yükseklik) farklı bir blok $B'$ için geçerli bir çıpa kanıtı üretmek, ya SHA-256'da çarpışma ($\approx 2^{128}$) ya da Bitcoin'i $d$ bloktan derin yeniden yazmak gerektirir. Dolayısıyla çıpalı bir geçmişi, çıpayı kontrol eden bir doğrulayıcıya karşı yeniden yazmanın maliyeti, fikrimdir'in kendi iş gücünden bağımsız olarak, Bitcoin'in güvenliğiyle sınırlıdır: Teorem 13'e göre Bitcoin'in kendi $q_{\mathrm{BTC}}$ oranı için

$$\Bigl(\frac{q_{\mathrm{BTC}}}{p_{\mathrm{BTC}}}\Bigr)^{d}.$$

*İspat.* OpenTimestamps kanıtı, $B$'nin özetinden Bitcoin işlemine ve $\beta_j$'nin Merkle köküne uzanan bir $H$ zinciridir. Farklı $B'$ için aynı kanıtı üretmek ya zincirin bir halkasında çarpışma ya da farklı bir Bitcoin bloğunu (farklı içerikle) geçerli kılmak demektir. İkincisi $\beta_j$'yi $d$ blok derinden değiştirmeyi gerektirir; olasılığı Teorem 13'ün Bitcoin'e uygulanmasıdır. ∎

**Sonuç 5 (zaman).** $B$'den önce yazılmış her kayıt, $\beta_j$'nin zamanından **önce** var olmuştur ($\pm$ Bitcoin zaman damgası toleransı, yaklaşık iki saat). Çıpa yalnızca "en geç şu zamanda var" der; "şu zamandan önce yoktu" demez ve çıpadan sonraki son $\le 144$ blok için güvence vermez; o aralıkta güvenlik iş kanıtına (Teorem 13–14) ve 144 blokluk yeniden düzenleme sınırı politikasına dayanır.

## 19. Gizlilik, taahhüt ve açıklama

**Tanım 6 (taahhüt).** Taahhüt

$$\text{taahhüt} \;=\; H\bigl(\text{“FKM-COMMIT-1”}\,\Vert\,\text{tuz}\,\Vert\,\text{metin}\bigr),$$

$\text{tuz}$ 256 bitlik düzgün rastgele bir değerdir. PRIVATE kayıtta zincire

$$C \;=\; \text{nonce}\,\Vert\,\mathrm{AEAD}_{K}\bigl(\text{tuz}\,\Vert\,\text{metin}\bigr),$$

taahhüt ve $K$'nın sahibin X25519 anahtarına sarılmış hâli yazılır.

**Teorem 16 (bağlayıcılık).** Geçerli bir REVEAL, zincirdeki şifreli içeriğin **tam olarak** açıklanan metne ait olduğunu ve açıklanan metnin, şifreli içeriğin yazıldığı bloktan beri değişmediğini gösterir; aksi, V1 altında $H$'de çarpışma bulmayı gerektirir.

*İspat.* REVEAL, düğümlerin $K$ ve $\text{tuz}$'u zincire yazar ve $\mathrm{AEAD}$'in $C$ içeriğini $K$ altında başarıyla çözdüğünü, çözülen $(\text{tuz}\,\Vert\,\text{metin})$'in kayıtlı taahhüt ile eşleştiğini denetler. İki farklı $(\text{tuz}',\text{metin}')\ne(\text{tuz},\text{metin})$ aynı taahhüdü verirse bu $H$ çarpışmasıdır (V1: olasılık $\le 2^{-128}$). AEAD bütünlüğü (V3), $C$'nin $K$ altında başka bir düz metne çözülmesini engeller. $C$ ve taahhüt yazıldığı bloğun içinde olduğundan, metin o bloktan sonra değişmemiş, o blokta (ya da öncesinde) var olmuştur. ∎

**Sonuç 6.** Bir fikri PRIVATE yazıp yıllar sonra açıklayan sahip, içeriğin yazıldığı **gün** var olduğunu herkese kanıtlar (zaman, blok ve çıpa üzerinden; Teorem 15). Anahtarın açıklanma tarihi, içeriğin var oluş tarihini etkilemez.

**Teorem 17 (gizlilik).** $K$'yı ve sahibin anahtarını bilmeyen bir saldırgan, aynı uzunlukta iki seçilmiş metinden hangisinin yazıldığını, aşağıdaki üç terimin toplamından fazla bir avantajla ayırt edemez:

$$\text{Avantaj}\;\le\;\mathrm{Adv}_{\mathrm{AEAD}}^{\text{XChaCha20-Poly1305}} \;+\; q_H\cdot 2^{-256} \;+\; \mathrm{Adv}_{\mathrm{CDH}}^{\text{X25519}}.$$

*Eskiz.* (i) Şifreli içerik, rastgele ve bağımsız bir $K$ altında AEAD IND-CPA'dır (V3). (ii) Taahhüt $H(\dots\Vert\,\text{tuz}\,\Vert\,\text{metin})$'dir; tuz 256 bit düzgün ve gizli olduğundan, $H$ rastgele kehanet iken taahhüdü metinden ayırt etmek, tuzu tahmin etmek (en çok $q_H\cdot 2^{-256}$, $q_H$ kehanet sorgu sayısı) demektir. (iii) $K$'nın sarılı hâli bir ECIES yapısıdır (kısa ömürlü X25519 + AEAD); gizliliği Hesaplamalı Diffie-Hellman varsayımına indirgenir. Üç bileşen bağımsız anahtar/rastgelelikle kullanıldığından hibrit argümanla avantajlar toplanır. ∎

**Dürüst sınırlar (ispatın kapsamı dışı).** Şifreli içeriğin **uzunluğu** (sabit 72 baytlık ek yük dışında) ve açık not, tasarımı gereği sızar. Gelecekteki kuantum bilgisayarlara karşı Ed25519 ve X25519 güvenli değildir (her çıktıda bir **varlık kimliği** (bugün yalnızca telif) ve bir **imza şeması** alanı vardır: bugün yalnızca Ed25519 geçerlidir, kuantum dirençli bir şema ileride çatalsız eklenebilir); SHA-256 ve AEAD ise yalnızca güvenlik payı yarıya iner. Şifreli kayıtlar sonsuza dek herkesin elindedir (§12-3).

**Teorem 18 (anahtarsız kurtarma).** Sahibin yalnızca 24 kelimelik tohumu varsa, tüm fikirlerinin $K$ anahtarları zincirdeki çıktılardan belirleyici olarak yeniden üretilir.

*İspat.* Tohum, SLIP-0010 ile Ed25519 ve X25519 anahtarlarını türetir; her çıktı $K$'nın sahibe sarılı halini taşır:

$$K \;=\; \mathrm{Çöz}\bigl(\text{sahibin gizli X25519 anahtarı},\ \text{sarılı anahtar}\bigr).$$

Başka hiçbir durum gerekmez. ∎

## 20. Atomik takas

**Teorem 19 (atomiklik).** Bir takas işleminde, satıcının fikir çıktısının devri ile alıcının ödemesi ya birlikte gerçekleşir ya da hiçbiri gerçekleşmez; hiçbir taraf, diğerinin imzasından sonra işlemi değiştiremez.

*İspat.* (1) *Hep ya da hiç:* bir işlem, geçerlilik denetimini bir bütün olarak geçer ve durum geçişi tek adımda uygulanır ($\mathrm{Uygula}$, hata durumunda geri alır). (2) *Değiştirilemezlik:* her imzanın mesajı

$$m_j \;=\; H\bigl(\text{“FKM-SIG-2”}\,\Vert\,\text{ağ}\,\Vert\,\text{işlem\_kimliği}\,\Vert\,\text{nonce}\,\Vert\,\text{girdi\_sırası}\bigr)$$

biçimindedir; işlem kimliği işlemin **tüm** girdilerini ve çıktılarını kapsar. Bir imza atıldıktan sonra herhangi bir girdi veya çıktının değiştirilmesi işlem kimliğini, dolayısıyla imza mesajını değiştirir; V2 altında yeni bir geçerli imza üretilemez. (3) *Çaprazlama yok:* alan ayrımı etiketi ve ağ kimliği, imzanın başka bir bağlamda (ör. test ağı) yeniden kullanılmasını önler. ∎

**Sonuç 7 (ne garanti edilmez).** Takas, *zincirde kayıtlı hakkın* devrini garanti eder; satıcının PRIVATE içeriği gerçekten sunduğunu **otomatik** garanti etmez, çünkü düğümler anahtarı bilmeden taahhüdü şifreli metinle karşılaştıramaz (§6). Alıcı cüzdanı, ödemeden önce sarılı anahtarın içeriği açtığını ve taahhütle eşleştiğini denetler (takas tamamlama adımında `verifyHandoverKey`).

## 21. Kanıt paketi, hafif doğrulama ve depolama ekonomisi

**Teorem 20 (kanıt paketi boyutu ve doğrulama maliyeti).** Bir kanıt paketi, işlem, bir Merkle yolu, en çok 144 başlık ve bir `.ots` dosyası içerir. Merkle yolu $\lceil \log_2 n\rceil\cdot 32$ bayttır ($n$ bloktaki işlem sayısı; 16 MiB'lık bir blokta $n\le 2^{17}$ $\Rightarrow$ yol $\le 544$ bayt). Başlıklar $\le 144\cdot 92 = 13\,248$ bayttır. Doğrulama $\le 144$ Argon2id hesabıdır, yani yaklaşık 7 sn.

*İspat.* İkili ağaçta yol uzunluğu derinliğe eşittir; başlık boyutu ve sayısı protokol sabitidir; her başlığın iş kanıtı bir Argon2id çağrısıdır ($\approx 50$ ms). ∎

**Teorem 21 (sağlamlık).** Doğrulayıcı bir paketi kabul ederse, paketteki kayıt ya gerçekten çıpalı zincirdedir ya da saldırgan (V1 altında) şunlardan birini yapmıştır: bir Merkle çarpışması, 144 başlığa kadar iş kanıtını yeniden yapmak ($\approx 144\cdot W$ deneme) ya da Teorem 15'teki Bitcoin yeniden yazımı.

*İspat.* Kabul, üç denetimin geçmesidir: (a) Merkle yolu başlığın köküne varır (aksi halde $H$'de çarpışma); (b) başlıklar bağlıdır ve her birinin iş kanıtı kendi hedefini sağlar (aksi halde iş yeniden yapılmış demektir); (c) `.ots` özeti çıpalı bloğun kimliğine eşittir ve Bitcoin'e varır (Teorem 15). ∎

**Hafif istemci.** Yalnızca başlıkları izleyen bir istemci yılda $52\,560\cdot 92 \approx 4{,}84$ MB indirir.

**Teorem 22 (depolama büyümesi).** Bir blok gövdesi en çok 16 MiB olduğundan defter, en kötü durumda günde $144\cdot 16\ \text{MiB}\approx 2{,}25$ GiB, yılda $\approx 820$ GiB ($\approx 0{,}88$ TB) büyür. Normal kullanımda (devir $\approx 300$ bayt; metin $\approx 10$ KiB) büyüme bunun çok altındadır.

*İspat.* $16\ \text{MiB}\cdot 144\cdot 365 \;=\; 8{,}82\cdot 10^{11}$ bayt. ∎

**Spam ekonomisi.** Bir işlemin kabulü için gerekli **hashcash** iş yükü $2^{b}$ SHA-256 hesabıdır ($b=20$ bit $\le$ 16 KiB işlemlerde, $b=22$ bit 16–64 KiB işlemlerde); yani $\approx 10^{6}$ ve $\approx 4\cdot 10^{6}$ hash. Bir CPU bunu saniyeler içinde, bir GPU milisaniyeler içinde yapar. Bu nedenle hashcash güçlü bir spam engeli **değil**, kazara ya da en basit toplu yazımı engelleyen bir giriş eşiğidir. Gerçek üst sınırı iki şey çizer: (i) blok kapasitesi (Teorem 22) ve (ii) 64 KiB üstündeki her işlemin bayt başına en az 1 tane ($1\ \text{GiB}\approx 10{,}7$ TELIF) ücret ödemesi. Ücret ödeyen işlemlere madenci politikasıyla öncelik tanınabilir; bu bir konsensüs kuralı değildir.

*Depolamanın ekonomik anlamı:* bir fikrin ömür boyu saklama bedeli, boyutla doğru orantılı ve sabit bir tabana sahiptir (12 MB $\approx 0{,}12$ TELIF). telif'in değeri arttıkça fikir başına gerçek maliyet artar; protokol bunu otomatik ayarlamaz (ücret tabanı tane/bayt olarak sabittir). Bu bilinçli bir sadelik tercihidir; ileride bir konsensüs sürümüyle değiştirilebilir.

## 22. Teoremlerin özeti ve ölçeğin dürüstlüğü

| # | İddia | Dayanak |
|---|---|---|
| T1 | Fikir korunumu (yok olmaz, bölünmez) | durum kuralı |
| T2 | Fikir kimliği benzersiz, işlem tekrar oynatılamaz | V1 |
| T3 | Sayaç belirleyici ve azalmaz | durum kuralı |
| T4 | Değer korunumu; ödül $=$ ödül $+$ ücret | durum kuralı |
| T5 | Blok aralığı üstel, blok sayısı Poisson | V4 |
| T6 | Yetim oranı $\approx \Delta/\tau$ | T5, V5 |
| T7 | Ayardan sonra beklenen aralık $604{,}2$ sn | Gama dağılımı |
| T8 | Ayar başına en çok $\times 4$; ağ çekilirse $144\,\tau/f$ | kural |
| T9 | Canlılık: çift üstel kuyruk | T5 |
| T10 | Zaman damgasıyla zorluk düşürülemez | $D>7200$ |
| T11 | Arz: ilk 36 yılda $\approx 19{,}91$ milyar, sonra yılda $\approx 5{,}3$ milyon (kuyruk emisyonu); sabit üst sınır yok | T4 |
| T12 | Kilit sertliği | durum kuralı |
| T13 | Yakalama olasılığı $(q/p)^{z}$ | yürüyüş analizi |
| T14 | Nakamoto Poisson formülü | T5, T13 |
| T15 | Çıpa: eski geçmişin güvenliği Bitcoin'e indirgenir | V1, Bitcoin |
| T16 | Taahhüt bağlayıcılığı | V1, V3 |
| T17 | Gizlilik | V3, V1 (RO), CDH |
| T18 | Anahtarsız kurtarma | SLIP-0010 |
| T19 | Takas atomikliği | V2, durum kuralı |
| T20–21 | Paket boyutu, doğrulama maliyeti, sağlamlık | V1, T15 |
| T22 | Depolama büyümesi üst sınırı | blok sınırı |

**Ölçeğin dürüstlüğü.** Bu teoremler *protokolün* doğru çalıştığını gösterir; *ağın* güvenli olduğunu göstermez. Güvenlik $q$'ya, yani dürüst hesaplama gücünün oranına bağlıdır ve lansmanda $q$'nun küçük olduğu **bilinmez**; bu yüzden güvenliğin bir bölümü çıpaya (T15) yüklenmiştir, çıpa da son $\le 144$ bloğu korumaz (Sonuç 5). Beklentilerimizi bu cümlelerle ölçüyoruz: ağ büyüdükçe T13–T14'ün $q$'su küçülür ve tablolardaki rakamlar fiilen geçerli olur.

## 23. Sonuç

Bir ifadenin değeri, çoğu zaman, *ne zaman ve hangi elde yazıldığını* gösterebilmeye bağlıdır. Burada, bu iki bilgiyi (içerik ve kayıt zamanı) üçüncü bir tarafa ihtiyaç duymadan, iş kanıtıyla korunan ortak bir defterde, sahibinin anahtarıyla kilitleyen; özel ya da açık yazılabilen, devredilebilen, satılabilen ve yıllar sonra bağımsız olarak doğrulanabilen bir sistem önerdik. Defter, ağın kendi güvenliğini Bitcoin'e dayayarak başlar ve katılımcı sayısı arttıkça kendi ayakları üzerinde durur.

Bu bir başlangıçtır: fikrimdir'deki bitler, bir insanın bir fikri ifade ediş biçiminin, yazının, görüntünün ve sesin, dijital dünyada kaybolmayacak biçimde var olmasının zeminidir.

---

## Ek A. Protokol parametreleri (sürüm 2)

| | |
|---|---|
| Ağ | mainnet, ağ kimliği `FKMD`; P2P TCP 7717 |
| İmza / özet | Ed25519 / SHA-256 (etiket ayrımlı) |
| Blok iş kanıtı | Argon2id, t=1, m=16 MiB, p=1 |
| Blok süresi | hedef 600 sn; blok 0–1 için 144'lük pencere kuralı; **blok 2'den itibaren her blokta ASERT** (yarım ömür 4 saat) |
| Blok gövdesi | ≤ 16 MiB |
| Madenci ödülü | 47.500 TELIF, her 210.000 blokta yarılanır; ödül 100 TELIF'te sabitlenir ve sonsuza kadar sürer (sabit arz sınırı yok); ≈ %5 kurucu payı genesis'te kilitli (dört dilim, yaklaşık yılda bir açılır) |
| Coinbase olgunlaşma | 100 blok |
| Değişmezlik | UPDATE geçersiz: bir fikir bir kez yazılır, kalır |
| Fikir | metin ≤ 10 KiB UTF-8; açık not ≤ 512 bayt; görüntü/klip ≤ 12 MiB; ses ≤ 1 MiB; ≤ 16 başvuru; sayaç uint64 |
| İşlem | ≤ 12 MiB + 1 MiB + 96 KiB; ≤ 128 girdi; ≤ 64 çıktı |
| Spam kuralı | ≤ 64 KiB: hashcash (20–24 bit) **veya** ücret ≥ 1 tane/bayt; 64 KiB üstü: yalnızca ücret; blok 2'den itibaren blokta ücretsiz işlem ≤ 32 |
| Onay | 1 = bloğa girdi; 6 = kesin (devir ve ödeme için önerilir) |
| Çıpa | her 36 blokta bir, OpenTimestamps (Bitcoin) |
| Adres / kurtarma | Bech32m `fkm1…` / BIP-39 24 kelime, SLIP-0010 `m/7717'/0'/i'` |

## Ek B. Genesis

Genesis bloğu **21 Aralık 2026**'da sabitlenmiştir. Bloğun mesajı, 170 baytlık bir cümledir (zincirin kendisinde okunur); Bitcoin referansı olarak **981060. blok** ve hash'i (`000000000000000000019564838255ae372a00476ebf2b1872f7915a8f8e10ff`) içerilir. Bitcoin blok hash'i önceden bilinemeyeceği için, zincirin bu tarihten önce kurulamayacağının kanıtıdır. Genesis'te yalnızca kurucu payı vardır (arzın %5'i, dört dilimde kilitli). Genesis blok kimliği: `77de00a700290cf877dc798a5bba9d225243d8595ed7edf9f6741c2556203b47`.

## Kaynaklar

[1] S. Nakamoto, *Bitcoin: A Peer-to-Peer Electronic Cash System*, 2008.
[2] RFC 6962 / RFC 9162, *Certificate Transparency* (Merkle ağacı ve denetim yolları).
[3] RFC 9106, *Argon2 Memory-Hard Function*.
[4] *OpenTimestamps*, Peter Todd, opentimestamps.org.
[5] A. Back, *Hashcash: A Denial of Service Counter-Measure*, 2002.
[6] BIP-39, *Mnemonic code for generating deterministic keys*.
[7] SLIP-0010, *Universal private key derivation from master private key*.
[8] BIP-350, *Bech32m*; RFC 8032, *Ed25519*; RFC 8439 / XChaCha20-Poly1305.
[9] C. Decker, R. Wattenhofer, *Information Propagation in the Bitcoin Network*, 2013.
[10] I. Eyal, E. G. Sirer, *Majority is not Enough: Bitcoin Mining is Vulnerable*, 2014.
[11] J. Garay, A. Kiayias, N. Leonardos, *The Bitcoin Backbone Protocol: Analysis and Applications*, 2015.
[12] M. Rosenfeld, *Analysis of Hashrate-Based Double Spending*, 2014.

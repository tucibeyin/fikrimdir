# patent coin: matematiksel whitepaper

**Fuli** · fikrimdir.com · Sürüm 1.0 · 21 Aralık 2026

**Özet.** patent (sembol **PATENT**), **fikir** ağındaki ikinci coindir: **buluş** türü fikirlerin birimi. Telif eserin kendiliğinden doğan, bol ve serbest dolaşan hakkını temsil eder; patent ise süreli, başvuru gerektiren ve açıklama karşılığı verilen bir ayrıcalığa benzer. Bu yüzden PATENT bir **harç ve süre** birimidir: buluş türü bir fikir yazmak **1 PATENT yakar** ve kayıt 20 yıllık bir **süre işareti** taşır. Arzı telif gibi **sınırsızdır** (kuyruk emisyonu) ama ölçeği onda birdir. Bu belge, kuralları denklemler, teoremler ve grafiklerle verir. PATENT ve telif yalnızca birim adlarıdır; **zincir yasal patent tescili ya da telif hakkı sunmaz**, kayıtlı sahiplik ve zaman kaydı tutar. Telif için bkz. [telif coin whitepaper](whitepaper-telif.html), ağın tamamı için [protokol belgesi](whitepaper.html).

## 1. Telif ile patent: neden iki coin

| | **telif** (eser) | **patent** (buluş) |
|---|---|---|
| Hukuktaki karşılığı | eserle birlikte kendiliğinden doğar | kurum incelemesi ve tescil gerektirir |
| Süre | yaşam + 70 yıl | $\approx 20$ yıl |
| Konu | yazı, müzik, görüntü, ses, kod | teknik çözüm, yöntem, cihaz |
| Zincirde rolü | serbest para: ücret ve ödeme | **başvuru harcı** ve süre işareti |
| Arz | sınırsız, ödül 47.500 → 100 | sınırsız, ödül 4.750 → 10 |
| Dönüşüm | **yok** (aralarında takas yoktur) | **yok** |

Zincirin kendisi bir kurum değildir; "yenilik" ya da "buluş basamağı" incelemesi yapamaz. Patent coininin işlevi bu yüzden hukuki bir tescil değil, **ekonomik ve zamansal bir kayıttır**: kayıt tarihi (öncelik), bir harç ve bir süre işareti.

## 2. Notasyon

| Simge | Anlam | Değer |
|---|---|---|
| $N$ | yarılanma aralığı | $210\,000$ blok |
| $S_P$ | ilk patent ödülü | $4\,750$ PATENT |
| $T_P$ | kuyruk (taban) ödülü | $10$ PATENT |
| $F_P$ | kurucu payı (genesis) | $105\,000\,000$ PATENT |
| $\beta$ | başvuru harcı | $1$ PATENT / buluş |
| $L$ | süre işareti | $1\,051\,200$ blok ($20$ yıl) |
| $f(t)$ | buluş yazma hızı | buluş / blok |

## 3. Varlık başına değer korunumu (doğrusal cebir)

Her çıktı bir **varlık kimliği** taşır: $a=0$ telif, $a=1$ patent. Bir işlemde $a$ varlığının girdi değerleri $x_a$, çıktı değerleri $y_a$ ise:

$$\mathbf{1}^{\top}x_0 = \mathbf{1}^{\top}y_0+\varphi,\qquad \mathbf{1}^{\top}x_1 = \mathbf{1}^{\top}y_1 + \beta\,n_{\text{buluş}} .$$

Burada $\varphi\ge 0$ telif ücreti, $n_{\text{buluş}}$ işlemdeki yeni **buluş** fikirlerinin sayısıdır. Matris biçiminde, $z=(x_0;-y_0;\,x_1;-y_1)$ ve varlık seçici matrisi

$$M=\begin{pmatrix}\mathbf{1}^{\top} & \mathbf{1}^{\top}&0&0\\ 0&0&\mathbf{1}^{\top}&\mathbf{1}^{\top}\end{pmatrix},\qquad M\,z=\begin{pmatrix}\varphi\\ \beta\,n_{\text{buluş}}\end{pmatrix}.$$

Denklemin iki satırı birbirinden bağımsızdır; yani iki varlığın **bakiye vektörleri doğrusal olarak ayrışır**.

**Teorem 1 (dönüşümsüzlük).** Hiçbir geçerli işlem telifi patente (ya da tersine) çevirmez; patent yalnızca blok ödülüyle (ve genesis payıyla) doğar ve yalnızca buluş harcıyla yok olur.

*İspat.* Satırlar bağımsız olduğundan $\mathbf{1}^\top y_1=\mathbf{1}^\top x_1-\beta n_{\text{buluş}}\le\mathbf{1}^\top x_1$. Dolayısıyla bir işlem patent toplamını ancak azaltabilir (yakım). Telif girdisi $x_0$ patent çıktısı $y_1$'i besleyemez, çünkü $y_1$ ancak $x_1$'den gelir. ∎

Bunun sonucu: patent ve telifin fiyat oranı serbestçe oluşur, zincir ikisi arasında bir sabit kur dayatmaz; dönüşüm borsada olur.

## 4. Emisyon

Patent ödülü, telif ödülünün tam onda biri ve aynı yarılanmaya uyar:

$$R_P(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_P}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T_P\Bigr),\qquad \dfrac{R_P(h)}{R_T(h)}=\dfrac{1}{10}.$$

Her blokta madenciye iki ödül birden verilir: bir telif çıktısı ve bir patent çıktısı (coinbase iki çıktılıdır).

> *Şekil: PATENT blok ödülü. Her 210.000 blokta (≈ 4 yıl) yarılanır, tabana (T) inince sonsuza kadar sabit kalır.*

**Teorem 2 (birikimli ihraç).** $h\ge 9N$ için blok ödülüyle çıkan toplam

$$E_P(h)\;=\;N S_P\,(2-2^{-8})\;+\;(h-9N)\,T_P\;\approx\;1{,}991\ \text{milyar}\;+\;(h-9N)\cdot 10 .$$

*İspat.* İlk dokuz dönem geometrik seridir, $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. Sonrası $T_P$'lik sabit adımdır. ∎

Genesis'te kurucu payı $F_P=105$ milyon PATENT'tir (telif payının onda biri), aynı dört dilimde kilitli: dilim $k$, $h\ge 52\,500\,k$ yüksekliğinde açılır. Toplam arz $S_P(h)=F_P+E_P(h)-\mathcal{B}(h)$, burada $\mathcal{B}$ yakılan toplam harçtır.

## 5. Net arz: ihraç ve yakım

$f(h)$ blok başına yazılan buluş sayısı ise, sürekli zaman yaklaşımında net arz değişimi

$$\dfrac{dS_P}{dh}\;=\;R_P(h)\;-\;\beta\,f(h).$$

Net arzı küçülten **eşik**:

$$f^{\ast}(h)\;=\;\dfrac{R_P(h)}{\beta}\ \Longrightarrow\ f^{\ast}\big|_{h<N}=4750,\qquad f^{\ast}\big|_{h\ge 9N}=10\ \ \text{buluş/blok}\ (\approx 1440\ \text{buluş/gün}).$$

> *Şekil: net arzı küçülten (deflasyonist) eşik. Bir blokta f*(h)'den çok buluş yazılırsa o blokta yakım ihracı aşar. Kuyruk döneminde eşik yalnızca 10 buluş/blok'tur.*

Kuyruk döneminde yıllık net değişim $\Delta S_P/\text{yıl}=52\,560\,\bigl(T_P-\beta f\bigr)$'dir. Dünya patent başvuru hızı ($\approx 9\,300$ buluş/gün, yaklaşık $64{,}6$ buluş/blok) alınırsa arz yılda $\approx 2{,}9$ milyon azalır; bu, $\approx 2{,}1$ milyar arzın $\%\,0{,}14$'üdür: **hafif deflasyon**. Yani yoğun kullanımda patent arzı küçülür, düşük kullanımda yavaşça büyür.

> *Şekil: PATENT'in kuyruk dönemindeki net arz değişimi. Günde 1.440'tan fazla buluş yazılırsa yakım ihracı aşar ve arz küçülür (dünya patent başvuru hızında yılda ≈ 2,9 milyon, arzın ≈ %0,14'ü).*

**Sonuç 1.** Arzın sabit bir üst sınırı yoktur: blok ödülü $T_P>0$ sonsuza kadar basılır. Yoğun kullanımda ($f>f^{\ast}$) net arz küçülür ama sıfırın altına inemez, çünkü yakım yalnızca eldeki PATENT'ten yapılabilir (yakılacak bakiyesi olmayan kimse buluş harcını ödeyemez). Düşük kullanımda ($f<f^{\ast}$) arz yavaşça büyür.

## 6. Başvuru harcı ve öncelik

Bir buluşçunun fikri kaydetme kararı basit bir beklenti modeliyle yazılabilir. $v$ kaydın öncelik tarihinden gelen beklenen değeri (uyuşmazlıkta "bunu önce ben kaydettim" kanıtı), $p_\beta$ bir PATENT'in değeri, $c$ kaydın diğer maliyeti (telif ücreti, hazırlık) olsun. Kayıt ancak şu koşulda yapılır:

$$v\;>\;\beta\,p_\beta+c .$$

Buradan **patent fiyatı arttıkça** yalnızca daha değerli buluşlar kaydedilir; fiyat düşünce ucuz kayıt çoğalır. Harç, fiyatla birlikte ayarlanan doğal bir spam filtresidir (telifteki hashcash/ücret mantığının patent karşılığı).

**Teorem 3 (öncelik sırası).** Aynı taahhüdü ($C=\mathrm{SHA}\text{-}256(\text{salt}\,\Vert\,\text{metin})$) taşıyan iki kayıttan zincirde **önce** onaylanan, $(h,\text{sıra})$ sözlükbilimsel sırasıyla küçük olandır; bu sıra kesindir (eşitlik olmaz).

*İspat.* Her işlemin bloktaki sırası ve bloğun yüksekliği tektir; ikili $(h,i)$ zincir üzerinde tam sıralıdır. Aynı taahhütle iki farklı kayıt aynı $(h,i)$'yi paylaşamaz. ∎

Bitcoin çıpası (her 36 blokta bir) bu sırayı Bitcoin'in zamanına bağlar; yani öncelik, zinciri sonradan yeniden yazan bir saldırgana karşı da kanıtlanabilir.

## 7. Süre işareti

Buluş türü bir fikir $h_0$ yüksekliğinde yazıldıysa, **süre işareti** yüksekliği $h_0+L$'dir ($L=20\cdot 52\,560=1\,051\,200$ blok). Kalan süre

$$\rho(h)\;=\;\max\bigl(0,\ h_0+L-h\bigr)\ \text{blok}.$$

> *Şekil: buluş kaydının süre işareti. 20 yıl (1.051.200 blok) dolunca kayıt gezginde 'süresi doldu' görünür; bu yasal koruma süresi değil, yalnız bir işarettir.*

Bu bir **işarettir**: konsensüs kaydı silmez ya da devretmeyi engellemez; gezgin yalnızca "süre işareti doldu" gösterir. **Yasal patent koruma süresi değildir.**

## 8. Açıklama ve yenilik: önemli uyarı

Gerçek bir patent başvurusu düşünen biri için kritik nokta şudur: buluşunu herkese açık (PUBLIC) yazmak **kamuya açıklama** sayılabilir ve çoğu ülkede patent için aranan "yenilik" şartını bozabilir. Bu yüzden iki mod vardır:

- **PRIVATE (varsayılan):** metin şifrelenir, zincirde yalnızca $C=\mathrm{SHA}\text{-}256(\text{salt}\Vert\text{metin})$ taahhüdü ve zaman damgası kalır. Taahhüt **gizleyici** (salt ile) ve **bağlayıcıdır**: sonradan farklı bir metin aynı $C$'yi veremez (SHA-256 çarpışma direnci).
- **PUBLIC:** metin herkesin okuyabileceği biçimde yazılır; öncelik kanıtı en güçlüsüdür ama açıklama yapılmış olur.

Sonuç: patent düşünen biri buluşunu **PRIVATE** yazar, hukuki başvurusunu yapar, ve ancak sonradan isterse REVEAL ile açar. Cüzdanda buluş seçeneğinin yanında bu uyarı yer alır.

## 9. Güvenlik ve kuantum

PATENT, telifle **aynı zincirde, aynı blokta ve aynı PoW'la** korunur; çifte harcama, zorluk ve ASERT analizi [telif belgesi](whitepaper-telif.html)'ndeki Bölüm 5 ve 6 ile birebir aynıdır. Kuantum bilgisayarlara karşı: PoW tarafında Grover yalnızca karekök hızlanma verir; imza tarafında Ed25519 Shor ile kırılabilir, bu yüzden her çıktıda bir **imza şeması** alanı vardır ve kuantum dirençli bir şema ileride yalnızca kural eklenerek getirilebilir. Çıktıda ayrıca **varlık kimliği** alanı vardır; ileride üçüncü bir birim eklenebilir.

## 10. Sabitler

| Sabit | Değer |
|---|---|
| Varlık kimliği | 0 telif, 1 patent |
| Başlangıç ödülü | 4.750 PATENT/blok, her 210.000 blokta yarılanır |
| Kuyruk ödülü | 10 PATENT/blok, sonsuza kadar |
| Kurucu payı | 105 milyon PATENT, 4 dilim, 52.500·$k$. blokta açılır |
| Başvuru harcı | 1 PATENT (yakılır) her buluş fikri için |
| Süre işareti | 1.051.200 blok (20 yıl), yalnız işaret |
| İşlem ücreti | telif ile ödenir (PATENT ile ücret yok) |

## 11. Dürüst sınırlar

- **Yasal patent tescili değildir.** Zincir yenilik ya da buluş basamağı incelemesi yapamaz; yalnızca kayıtlı sahiplik ve zaman kaydı tutar. Gerçek bir patent için ilgili kuruma ayrıca başvurmak gerekir.
- **PUBLIC yazmak açıklamadır** ve yeniliği bozabilir; buluşlar için PRIVATE kullanın.
- **Süre işareti yasal koruma süresi değildir.**
- **Değer garanti değildir.** PATENT'in değerini piyasa belirler. Kullanım olmazsa yakım da olmaz ve patent yalnızca yavaşça büyüyen bir birim olarak kalır.
- **İki coin dikkati böler.** Telif zincirin ana birimidir; patent ancak buluş kaydı gerçekten kullanılırsa anlam kazanır.

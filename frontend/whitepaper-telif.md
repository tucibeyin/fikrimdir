# telif coin: matematiksel whitepaper

**Fuli** · fikrimdir.com · Sürüm 1.0 · 21 Aralık 2026

**Özet.** telif (sembol **TELIF**), **fikir** ağının serbest dolaşan birimidir: işlem ücreti, madenci ödülü ve fikirlerin alım satımında ödeme aracı. Arzı **sınırsızdır**: blok ödülü her 210.000 blokta yarılanır, 100 TELIF'e inince sonsuza kadar sabit kalır (kuyruk emisyonu). Bu belge, birimin tüm kurallarını denklemler, teoremler ve grafiklerle verir: değer korunumunu doğrusal cebirle, arzı seri ve limitlerle, zorluk ayarını fark denklemiyle, güvenliği olasılıkla. Telif ve patent yalnızca birim adlarıdır; **zincir yasal telif hakkı ya da patent tescili sunmaz**, kayıtlı sahiplik ve zaman kaydı tutar. İkinci coin için bkz. [patent coin whitepaper](whitepaper-patent.html), ağın tamamı için [protokol belgesi](whitepaper.html).

## 1. Notasyon

| Simge | Anlam | Değer |
|---|---|---|
| $h$ | blok yüksekliği | $0,1,2,\dots$ |
| $N$ | yarılanma aralığı | $210\,000$ blok ($\approx 4$ yıl) |
| $S_0$ | ilk blok ödülü | $47\,500$ TELIF |
| $T$ | kuyruk (taban) ödülü | $100$ TELIF |
| $F_0$ | kurucu payı (genesis) | $1\,050\,000\,000$ TELIF, 4 dilimde kilitli |
| $u$ | birim | $1\ \text{TELIF}=10^8$ tane |
| $\Delta$ | hedef blok süresi | $600$ sn |
| $b_y$ | yıl başına blok | $\approx 52\,560$ |

## 2. Çıktı modeli ve değer korunumu

Zincirin durumu, harcanmamış çıktıların (UTXO) kümesidir. Bir işlem $m$ girdi değerini $x\in\mathbb{N}^{m}$, $n$ çıktı değerini $y\in\mathbb{N}^{n}$ ile gösterir. Durum geçişi

$$U_{h+1} = \bigl(U_h \setminus I\bigr)\ \cup\ O,$$

burada $I$ harcanan, $O$ üretilen çıktılardır. Telifte geçerli bir işlem, **doğrusal bir eşitsizliği** sağlar:

$$\mathbf{1}^{\top}x \;=\; \mathbf{1}^{\top}y \;+\; \varphi,\qquad \varphi\ \ge\ 0,$$

yani girdilerin toplamı çıktıların toplamına eşit ya da fazladır; fark $\varphi$ **ücrettir** ve bloğu bulan madenciye gider. Bir blok $B$ için ücretler toplamı $\Phi_B=\sum_{t\in B}\varphi_t$'dir.

**Teorem 1 (arz korunumu).** $h$ yüksekliğindeki toplam telif $S(h)$ için

$$S(h)\;=\;F_0+\sum_{j=1}^{h}R(j).$$

*İspat.* Her normal işlemde $\mathbf{1}^\top y=\mathbf{1}^\top x-\varphi$ ve ücret aynı blokta coinbase'e $R(h)+\Phi_B$ olarak geri döner; ücret yalnızca el değiştirir. Toplam, yalnızca coinbase'in $R(h)$'lik taze kısmıyla artar. Genesis'te yalnızca $F_0$ vardır. Tümevarımla sonuç çıkar. ∎

Bunun doğrusal cebir biçimi: işlemi $z=(x;\,-y)\in\mathbb{Z}^{m+n}$ vektörüyle yazarsak koşul $\mathbf{1}^{\top}z=\varphi\ge 0$ olur. Ücretsiz değiştirimler ($\varphi=0$) $\mathbf{1}^{\top}z=0$ hiper düzleminde yatar; ücretli işlemler onun bir tarafındaki yarı uzayda. Değer yaratmak ($\mathbf{1}^{\top}z<0$) hiçbir normal işlemde mümkün değildir.

## 3. Emisyon: yarılanma ve kuyruk

Blok ödülü, parçalı bir fonksiyondur:

$$R(h)\;=\;\max\!\Bigl(\Bigl\lfloor \dfrac{S_0}{2^{\lfloor h/N\rfloor}}\Bigr\rfloor,\ T\Bigr).$$

$S_0/2^{8}=185{,}5>T>S_0/2^{9}=92{,}8$ olduğundan taban, **9. yarılanma döneminden** ($h\ge 9N\approx 36$ yıl) itibaren devrededir.

> *Şekil: TELIF blok ödülü. Her 210.000 blokta (≈ 4 yıl) yarılanır, tabana (T) inince sonsuza kadar sabit kalır.*

**Teorem 2 (birikimli ihraç).** $h\ge 9N$ için blok ödülüyle çıkan toplam

$$E(h)\;=\;\underbrace{N S_0\sum_{k=0}^{8}2^{-k}}_{N S_0\,(2-2^{-8})\ \approx\ 19{,}91\ \text{milyar}}\ +\ (h-9N)\,T .$$

*İspat.* İlk dokuz dönem sonlu bir geometrik seridir: $\sum_{k=0}^{8}2^{-k}=2-2^{-8}$. Sonraki her blok tam $T$ basar. Tam sayı kırpması ve genesis bloğunun ödülünün basılmaması $E$'yi yalnızca küçültür. ∎

**Sonuç 1 (sınırsız arz).** $S(h)=F_0+E(h)\to\infty$ ve $S(h)\sim T\,h$ doğrusaldır; ama büyümesi **yavaştır**:

$$\lim_{h\to\infty}\dfrac{S(h)}{T\,h}=1,\qquad \dfrac{dS}{dh}=T\ \ (h\ge 9N).$$

> *Şekil: TELIF toplam arzı. İlk 36 yılda ≈ 19,9 milyar blok ödülüyle çıkar; sonra arz doğrusal ve çok yavaş büyür, sabit bir tavan yoktur.*

### 3.1 Enflasyon

Blok başına bağıl arz artışı $\iota(h)=R(h)/S(h)$; yıllık oran $\iota_y\approx b_y\,R/S$'dir. Kuyruk döneminde sürekli zaman yaklaşımında $S(t)\approx S_{36}+T\,b_y\,(t-t_{36})$ olduğundan

$$\iota_y(t)\;=\;\dfrac{\dot S}{S}\;=\;\dfrac{T\,b_y}{S_{36}+T\,b_y\,(t-t_{36})}\ \xrightarrow[t\to\infty]{}\ 0,\qquad \iota_y(t)\sim\dfrac{1}{t}.$$

Yıl 36'da $\iota_y\approx 5{,}256\cdot10^{6}/2{,}096\cdot10^{10}\approx\%\,0{,}025$; yani arz sınırsız olsa da enflasyon hiperbolik biçimde sıfıra gider.

> *Şekil: TELIF'in yıllık enflasyonu. Yarılanmalarla hızla düşer; kuyruk ödülü döneminde her yıl %0,03'ten başlayıp sıfıra yaklaşır.*

### 3.2 Kurucu payının oranı

Kurucu payı sabit bir **miktardır**, oran değildir. Oranı $\theta(h)=F_0/S(h)$'dir:

| Zaman | Toplam arz | Kurucu oranı $\theta$ |
|---|---|---|
| genesis sonrası ≈ 36. yıl | $20{,}96$ mlr | $\%\,5{,}01$ |
| 100. yıl | $21{,}30$ mlr | $\%\,4{,}93$ |
| 1000. yıl | $\approx 26{,}0$ mlr | $\%\,4{,}03$ |

Zaman içinde $\theta(t)\to 0$: pay sabit kalır, arz büyür. Kilit, adım fonksiyonudur: dilim $k\in\{1,2,3,4\}$, $h\ge 52\,500\,k$ yüksekliğinde harcanabilir; açık miktar

$$V(h)\;=\;\dfrac{F_0}{4}\,\min\!\bigl(\lfloor h/52\,500\rfloor,\ 4\bigr).$$

## 4. Madenci ekonomisi (model)

Bir madencinin hash oranı $H_i$, ağın toplamı $H=\sum_i H_i$, madencinin payı $\alpha=H_i/H$ olsun. Her blok bağımsız olarak olasılık $\alpha$ ile bu madenciye düşer; beklenen günlük gelir

$$G_i\;=\;\alpha\cdot\dfrac{86400}{\Delta}\cdot\bigl(R+\bar\Phi\bigr)\cdot P,$$

$P$ telif fiyatı, $\bar\Phi$ bloktaki ortalama ücrettir. $c$ saniyedeki hash başına maliyetse günlük maliyet $C_i=H_i\,c\cdot 86400$. Kâr sıfır olduğunda (serbest girişte denge)

$$H^{\ast}\;=\;\dfrac{(R+\bar\Phi)\,P}{\Delta\,c}.$$

**Güvenlik bütçesi** günlük $B=144\,(R+\bar\Phi)\,P$'dir. Kuyruk döneminde ödül $T=100$ sabit kaldığı için $B\ge 14\,400\,P$ günlüktür; yani güvenlik, fiyatla doğru orantılı ama **sıfıra inmez**. Bitcoin'de ödül sıfıra gidince güvenlik yalnızca ücretlere kalır; telifte kuyruk ödülü bu sorunu yapısal olarak çözer.

## 5. Zorluk ve canlılık

### 5.1 Poisson süreci

Hedef $\tau_{\text{hedef}}$ ve toplam hash $H$ ile bir deneme başarı olasılığı $p=\tau_{\text{hedef}}/2^{256}$; blok bulma bir Poisson sürecidir ve blok aralığı üstel dağılır:

$$f(t)\;=\;\dfrac{1}{\Delta}\,e^{-t/\Delta},\qquad \mathbb{E}[t]=\Delta=600\ \text{sn},\quad \mathrm{Var}[t]=\Delta^{2}.$$

PoW **Argon2id**'dir ($t=1$, $m=16$ MiB, $p=1$): bellek-sert olduğundan özel donanım avantajı sınırlıdır.

### 5.2 ASERT ile her blokta ayar

Blok 2'den itibaren sonraki bloğun hedefi, mutlak programa göre hesaplanır:

$$\tau(h)\;=\;\tau(A)\cdot 2^{\,[(t_p-t_{a}^{-})\;-\;\Delta\,(h_p-h_A+1)]\,/\,\tau_{1/2}},\qquad \tau_{1/2}=14\,400\ \text{sn (4 saat)}.$$

Burada $A$ çıpa bloğudur, $t_p,h_p$ ebeveynin zamanı ve yüksekliği, $t_a^{-}$ çıpanın ebeveyninin zamanıdır. Hesap tamsayı ve sabit noktadır; $2^x$'in kesri üçüncü derece polinomla bulunur, bağıl hata $<\%\,0{,}013$.

**Teorem 3 (program değişmezliği).** Blokların hepsi tam programdaysa ($t_p-t_a^{-}=\Delta\,(h_p-h_A+1)$) hedef çıpanınkine eşittir; program $\tau_{1/2}$ geride kaldıysa hedef iki kat kolay, öndeyse yarı kolaydır. *İspat:* üs $0$ iken çarpan $1$, üs $\pm1$ iken $2^{\pm1}$'dir. ∎

**Teorem 4 (kararlılık).** Programın gerisi $L_n=t_n-\Delta n$ olsun. Sabit hash gücünde ortalama blok süresi $\Delta\,2^{-(L_n-L^\ast)/\tau_{1/2}}$ olduğundan

$$\mathbb{E}\bigl[L_{n+1}-L_n\mid L_n\bigr]\;=\;\Delta\bigl(2^{-(L_n-L^\ast)/\tau_{1/2}}-1\bigr)\ \approx\ -\dfrac{\Delta\ln 2}{\tau_{1/2}}\,(L_n-L^\ast).$$

Bu birinci mertebeden bir **fark denklemidir**; kararlı geri besleme katsayısı $\lambda=1-\Delta\ln2/\tau_{1/2}\approx 0{,}97$, zaman sabiti $\approx 35$ blok ($\approx 6$ saat). Hash gücü $k$ kat düşerse program $\tau_{1/2}\log_2 k$ kadar geriye gidene dek blok yavaşlar: $k=10$ için $\approx 13$ saat.

> *Şekil: ASERT hash gücü bir anda dörtte birine düşünce hedefi her blokta üstel olarak kolaylaştırır; blok süresi yaklaşık bir günde hedefe döner.*

Yarım ömür bir uzlaşmadır: uzun seçilirse zaman damgası kaldıracı ve gürültü azalır ama küçük bir ağın madenci kaybından toparlanması yavaşlar.

## 6. Güvenlik: çifte harcama

Dürüst ağın blok bulma olasılığı $p$, saldırganınki $q$ ($p+q=1$). Saldırgan $z$ blok geride iken yakalama olasılığı (kumarbazın yıkımı):

$$P_{\text{yakala}}(z)\;=\;\Bigl(\dfrac{q}{p}\Bigr)^{z}\quad(q<p),\qquad =1\quad(q\ge p).$$

Dürüst ağın $z$ blok bulması sırasında saldırganın ilerlemesi $\lambda=z\,q/p$ ortalamalı Poisson olarak alınırsa (Nakamoto), başarı olasılığı

$$P(z,q)\;=\;1-\sum_{k=0}^{z}\dfrac{\lambda^{k}e^{-\lambda}}{k!}\Bigl(1-\bigl(\tfrac{q}{p}\bigr)^{z-k}\Bigr).$$

> *Şekil: Nakamoto'nun hesabı (Teorem). Hash gücünün oranı q arttıkça güvenli olmak için gereken onay sayısı z hızla artar.*

$q=0{,}1$ için $z=6$ onayda olasılık $\approx 2{,}4\cdot10^{-4}$ (Nakamoto'nun tablosuyla örtüşür). Büyük tutarlarda 100'ün üstünde onay beklemek gerekir. Ağ küçük olduğu sürece (az madenci) bu olasılık **iyimser** bir tahmindir: bir madencinin çoğunluğu alması gerçekçi bir risktir. Bu yüzden zincir, her 36 blokta bir durumunu **Bitcoin'e çıpalar** (OpenTimestamps) ve yeniden düzenleme derinliği varsayılan olarak 144 blokla sınırlıdır.

## 7. Ücret, spam ve hashcash

Defteri çöple doldurmak ucuz olmasın diye bir işlem ya **hashcash** (SHA-256'da $b=20$–$24$ bit ön ek, beklenen $2^{b}$ hash) ya da **ücret** ($\varphi\ge \mu\cdot\text{bayt}$, $\mu=1$ tane/bayt) ister. 64 KiB üstü işlemde hashcash yetmez, ücret zorunludur. Tam bir 12 MB'lık fikrin ömür boyu kayıt bedeli

$$12\cdot10^{6}\ \text{tane}\;=\;0{,}12\ \text{TELIF}.$$

Blok başına ücretsiz (yalnız hashcash'li) işlem sayısı $\le 32$'dir: kota olmadan saldırgan blokları bedava işlemlerle doldurabilirdi.

## 8. Kuantum bilgisayarlar

PoW tarafı: Grover algoritması bir hash araması için $2^{b}$ yerine $\approx 2^{b/2}$ adım ister (karekök hızlanması); sıralı ve bellek-sert Argon2id'de uygulaması pahalıdır ve zorluğun ayarlanmasıyla kapanır. İmza tarafı: Ed25519 **Shor** algoritmasıyla kırılabilir; bu yüzden her çıktıda bir **imza şeması** alanı vardır (bugün yalnızca Ed25519 geçerlidir), kuantum dirençli bir şema ileride yalnızca kural eklenerek getirilebilir.

## 9. Sabitler

| Sabit | Değer |
|---|---|
| Ağ adı | fikir (5 bayt) |
| Blok süresi | 600 sn, ASERT yarım ömür 4 saat |
| Başlık / en çok blok gövdesi | 92 bayt / 16 MiB |
| PoW | Argon2id ($t=1$, 16 MiB, $p=1$) |
| Ödül | 47.500, her 210.000 blokta yarılanır, 100'de sabit |
| Olgunlaşma | 100 blok |
| Ücretsiz işlem kotası | 32/blok |
| Kurucu payı | 1,05 milyar, 4 dilim, 52.500·$k$. blokta açılır |
| Bitcoin çıpası | her 36 blokta (OpenTimestamps) |

## 10. Dürüst sınırlar

- **Değer garanti değildir.** telifin değerini piyasa belirler; protokol hiçbir fiyata (dolar dahil) güvenmez ve değer vaadinde bulunmaz.
- **Sınırsız arz** kıtlık sözünü zayıflatır; karşılığında güvenlik bütçesi hiç bitmez ve enflasyon hiperbolik olarak sıfıra gider.
- **Yasal telif hakkı ya da patent tescili değildir.** Zincir kayıtlı sahiplik ve zaman kaydı tutar.
- **Küçük ağda PoW zayıftır.** Bölüm 6'daki olasılıklar, çoğunluğun dürüst olduğu varsayımına dayanır.

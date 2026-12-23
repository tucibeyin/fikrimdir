# fikrimdir

> fikrimdir, fikirlerin (metin, görüntü, ses ve kısa video) herkese açık (PUBLIC) ya da şifreli (PRIVATE) olarak zincire yazıldığı, izinsiz (permissionless) bir proof-of-work defteridir. Coin adı telif, kurucu takma adı Fuli. Sistem yalnızca "kayıtlı sahiplik ve zaman kaydı" üretir; yasal patent, telif ya da mülkiyet devri yerine geçmez.

Temel olgular:
- Zincir: sıfırdan yazılmış UTXO modeli, Argon2id (bellek-zor) proof-of-work, hedef blok süresi 10 dakika. Mainnet canlı.
- telif: sembol TELIF; başlangıç blok ödülü 47.500, her 210.000 blokta yarılanır ve 100'de sabitlenip sonsuza kadar sürer (sabit arz sınırı yok, enflasyon sıfıra yaklaşır); 1,05 milyar kurucu payı 4 dilimde kilitlidir.
- patent: sembol PATENT; ikinci coin, buluş türü fikirlerin birimi. Başlangıç blok ödülü 4.750 (telifin onda biri), aynı yarılanma, 10'da sabitlenip sonsuza kadar sürer. Buluş türü bir fikir yazmak 1 PATENT başvuru harcı yakar; buluş kaydı 20 yıllık süre işareti taşır (yalnız işaret, yasal koruma süresi değildir). Kurucu payı 105 milyon, 4 dilimde kilitli.
- Fikir: en çok 10 KiB metin, 12 MiB'a kadar görsel ya da yaklaşık 1 dk klip, 1 MiB ses. PRIVATE fikir şifreli yazılır, REVEAL ile geri alınamaz biçimde açılabilir; fikirler telif ile atomik takasla devredilebilir.
- Değişmezlik: bir fikir bir kez yazılır, kalır (UPDATE kapalı); düzeltme için yeni fikir yazılır ve eskisine başvurulur.
- Her fikrin zincir sayacı vardır (devir ve açma sayısı).
- Anahtarlar kullanıcıda kalır: imza ve şifreleme yerelde yapılır.
- Zincirin durumu her 36 blokta bir (yaklaşık altı saat) OpenTimestamps ile Bitcoin'e damgalanır.

## Belgeler
- [Tüm belgeler tek dosyada (llms-full.txt)](https://fikrimdir.com/llms-full.txt): whitepaper, telif, patent ve kurucu fikir ham metinleri art arda
- [Whitepaper (HTML)](https://fikrimdir.com/whitepaper.html): protokolün tam anlatımı. Ham metin: [whitepaper.md](https://fikrimdir.com/whitepaper.md)
- [telif coin whitepaper](https://fikrimdir.com/whitepaper-telif.html): telifin matematiksel modeli (emisyon, kuyruk ödülü, enflasyon, ASERT, güvenlik; formüller ve grafikler). Ham metin: [whitepaper-telif.md](https://fikrimdir.com/whitepaper-telif.md)
- [patent coin whitepaper](https://fikrimdir.com/whitepaper-patent.html): patentin matematiksel modeli (varlık başına korunum, harç ve yakım, süre işareti, öncelik). Ham metin: [whitepaper-patent.md](https://fikrimdir.com/whitepaper-patent.md)
- [Kaynak kod (GitHub, MIT)](https://github.com/tucibeyin/fikrimdir): chain/ (Go), backend/, frontend/, docs/
- [Madencilik ve indirme](https://fikrimdir.com/indir.html): fkmd (düğüm/madenci) ve fkm (cüzdan) ikilileri, sha256 özetleri, hızlı başlangıç, zinciri saklayan (arşiv) düğüm kurulumu (disk, komut, systemd). Ham metin: [indir.md](https://fikrimdir.com/indir.md)
- [Kullanım](https://fikrimdir.com/howto.html): tek bir örnek fikir (yazı + ses + klip) üzerinden: fikri okuma, dinleme, API ile sorgulama, kanıt doğrulama, şiir/şarkı/film/paylaşım yazma, devir ve takas. Ham metin: [howto.md](https://fikrimdir.com/howto.md)
- [Kurucu fikir](https://fikrimdir.com/kurucu-fikir.html): projenin neden kurulduğu. Ham metin: [kurucu-fikir.md](https://fikrimdir.com/kurucu-fikir.md)

## Araçlar
- [Ana sayfa](https://fikrimdir.com/): özet, SSS, madencilik
- [Zincir özeti](https://fikrimdir.com/zincir): canlı yükseklik, son bloklar, fikir sayısı, Bitcoin çıpaları; betiksiz HTML, `Accept: text/markdown` ile Markdown
- [Zincir gezgini](https://fikrimdir.com/explorer.html): bloklar, adresler, fikir sorgulama (salt okunur, betik gerektirir)
- [Tarayıcı cüzdanı](https://fikrimdir.com/wallet.html): hesapsız, 24 kelimelik kurtarma ifadesi, anahtarlar tarayıcıdan çıkmaz (WebAssembly). Komut satırı cüzdanı: indirme sayfasında (`fkm new`). Fikir paylaşım alanı (üyelik) henüz yok.

## İletişim
- E-posta: iletisim@fikrimdir.com

## Dikkat
- Bu bir yatırım tavsiyesi değildir; telif'in değeri garanti değildir.
- Dil: Türkçe.

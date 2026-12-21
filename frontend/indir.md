# Madencilik ve indirme

Bu sayfa, fikrimdir ağına katılmak için gereken iki programı verir: **fkmd** (düğüm ve madenci) ve **fkm** (cüzdan ve komut satırı). Her arşivde ikisi de vardır. Ağ izinsizdir: kimseden izin ya da hesap gerekmez.

## İlk telif nasıl kazanılır

telif **dağıtılmaz**, tek kaynağı bloklardır. İlk telif'i almanın yolu madencilik yapmaktır: bir blok bulan madenci blok ödülünü (şu an 47.500 TELIF) kendi adresine alır; ödül 100 blok sonra harcanabilir olur. Argon2id her denemede 16 MiB bellek ister, bu yüzden sıradan bir işlemci yeter, ekran kartı ya da özel donanım avantaj sağlamaz.

Küçük bir fikir (metin ve küçük görsel, 64 KiB'a kadar) telif gerektirmez; yalnızca küçük bir proof-of-work çözülür. Yani fikir yazmaya başlamak için önce telif kazanmanız gerekmez.

## İndir

| Sistem | Dosya | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `c238af732795bdf06ff261ff6901afd8a22b39ce794696a27ed24e1ef66a0c44` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `f128d04b63898b600cd6342aa02b0c97f0994431141cdbb90b0cbcbf84c2ef28` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `dc0224b6875f0ece647f1da6693ba7544f3a9c49db9eb71bb895644d6f539182` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `71095a6c66e350a939c633c05355bc10eba394074b2d47f48469b6d4494307f6` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `1901c0a0161db859cfce5701814d47d6f62493c49a2115937519b937704ac768` |

Sürüm: ilk yayın, 2026-12-22. Tüm özetler tek dosyada: [SHA256SUMS](/indir/SHA256SUMS).

Dosyayı açmadan önce özetini doğrulayın. Linux ve macOS için `sha256sum -c SHA256SUMS` (macOS'ta `shasum -a 256 -c SHA256SUMS`), Windows'ta `certutil -hashfile fikrimdir-windows-amd64.zip SHA256`. Özet yalnızca dosyanın indirirken bozulmadığını ve bu sayfadakiyle aynı olduğunu gösterir; yazılımın içeriğini ya da güvenliğini kanıtlamaz.

Programlar henüz imzalı değildir. macOS ilk açılışta uyarı verebilir (`xattr -d com.apple.quarantine fkm fkmd`), Windows SmartScreen "bilinmeyen yayıncı" diyebilir.

## Cüzdan oluştur

```
./fkm new
```

Parola sorar ve **24 kelimelik kurtarma ifadesi** yazar. Kâğıda yazın, kimseyle paylaşmayın: kaybederseniz telif'inize ve fikirlerinize kimse erişemez, biz de kurtaramayız. Komutun son satırı adresinizdir (`fkm1…`); sonradan `./fkm addr` ile de görülür. Cüzdan dosyası `~/.fkm/wallet.json` içinde parolayla şifreli durur.

## Düğümü ve madenciyi çalıştır

```
./fkmd -net mainnet -data ./fikrimdir-veri \
  -seeds 31.56.7.48:7717,62.105.221.41:7717 \
  -mine -miner fkm1...adresiniz
```

- `-miner` ödülün yazılacağı adrestir.
- Düğüm zinciri eşlerinden indirir ve doğrular; ilk eşitleme biraz sürebilir. Durumu görmek için başka bir pencerede `./fkm status` yazın (yükseklik, eş sayısı).
- Başkalarının size bağlanabilmesi için `-listen 0.0.0.0:7717` ekleyin ve 7717/tcp portunu açın; modemin arkasındaysanız gerekmez, madencilik yine çalışır.
- Bitcoin çıpasına bağlı kontrol noktalarını uygulamak için `-checkpoints ./kontrol-noktalari.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints` ekleyebilirsiniz.
- Düğümü kapatmadan önce Ctrl+C ile durdurun; veri dizini silinmedikçe kaldığı yerden devam eder.

Bakiyenizi görmek için `./fkm balance`. Kendi düğümünüzü çalıştırmadan yalnızca cüzdanı kullanmak isterseniz `fkm` komutlarına `-rpc https://fikrimdir.com/api/rpc` ekleyin.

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

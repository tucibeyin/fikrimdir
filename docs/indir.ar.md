# التعدين والتنزيل

توفّر هذه الصفحة البرنامجين اللازمين للانضمام إلى شبكة fikrimdir: **fkmd** (العقدة والمعدِّن) و**fkm** (المحفظة وسطر الأوامر). وكلاهما موجود في كل أرشيف. الشبكة بلا إذن: لا حاجة إلى إذن أحد ولا إلى حساب.

## كيف تكسب أول telif

لا تُوزَّع عملة telif، ومصدرها الوحيد هو الكتل. وطريقة الحصول على أول telif هي التعدين: فالمعدِّن الذي يجد كتلة يتلقى مكافأة الكتلة (حالياً 47٬500 TELIF) في عنوانه؛ وتصبح المكافأة قابلة للإنفاق بعد 100 كتلة. يحتاج Argon2id إلى 16 ميبيبايت من الذاكرة في كل محاولة، لذا يكفي معالج عادي؛ ولا ميزة لبطاقات الرسوميات أو العتاد الخاص.

الفكرة الصغيرة (نص وصورة صغيرة حتى 64 كيلوبايت ثنائي) لا تحتاج إلى telif؛ إذ يُحلّ إثبات عمل صغير فقط. فلا يلزمك كسب telif أولاً قبل أن تبدأ بكتابة الأفكار.

## التنزيل

| النظام | الملف | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `a3c75adc7f27a89529fc0fd044bddb77c03bc571efbd44b9172b28b541167fc9` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `5e42024d3b798b91bc9092dd3c0f04016a22773f4df2db537bcb5c62bca3ef8b` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `c0c0cdede2d75935293acd069665cf99fbea12e69b5af11dbea2f25007e24961` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `4bf1e3c0839184678853633d17452984f770f55db3c2b80f86847b2c6d0a665c` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `4ca3e9dc174b17bfa8b2d4249df54e995e64c169bf5b3a50eef66b087429e483` |

الإصدار: الإصدار الأول، 22‏/12‏/2026. جميع البصمات في ملف واحد: [SHA256SUMS](/indir/SHA256SUMS) (التوقيع: [SHA256SUMS.sig](/indir/SHA256SUMS.sig)).

## التحقق: ضد البرامج المزيفة

نزّل فقط من **fikrimdir.com**. العناوين المشابهة (مثل fikrimdir أو fikirmdir أو fikrimdir.net) في نتائج البحث أو الإعلانات أو البريد أو المحادثات ليست لنا. لن نطلب منك أبداً عبارة الاسترداد المكوّنة من 24 كلمة ولا كلمة المرور ولا المفتاح الخاص؛ ومن يطلبها فهو محتال.

**1. البصمة.** تحقق من أن الملف لم يتلف أثناء التنزيل: في Linux `sha256sum -c SHA256SUMS`، وفي macOS `shasum -a 256 -c SHA256SUMS`، وفي Windows `certutil -hashfile fikrimdir-windows-amd64.zip SHA256` (يجب أن تطابق القيمة الناتجة الجدول أعلاه).

**2. التوقيع.** ملف البصمات [SHA256SUMS](/indir/SHA256SUMS) موقَّع بمفتاحنا ([SHA256SUMS.sig](/indir/SHA256SUMS.sig)). وحتى لو اختُرق الخادم فلا يستطيع المهاجم إنتاج توقيع صالح، ولذلك فهذه هي الحماية الحقيقية. يكفي `ssh-keygen` الذي يأتي مع Linux وmacOS وWindows 10+:

```
curl -O https://fikrimdir.com/indir/SHA256SUMS
curl -O https://fikrimdir.com/indir/SHA256SUMS.sig
curl -o allowed_signers https://fikrimdir.com/indir/allowed_signers
ssh-keygen -Y verify -f allowed_signers -I fikrimdir -n fikrimdir-release -s SHA256SUMS.sig < SHA256SUMS
```

يجب أن يبدأ الناتج بـ `Good "fikrimdir-release" signature`. بصمة مفتاح التوقيع (ed25519):

```
SHA256:tF3I8bUZy5tyhdm11w0SdGnmAUJJStR2UEJ5hPXrBuU
```

السطر الوحيد في ملف `allowed_signers` هو التالي؛ قارنه بهذه الصفحة أو بقناة أخرى (مثلاً بالتأكد عبر [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com)):

```
fikrimdir namespaces="fikrimdir-release" ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIDb7AOQZrcpFqXRxYZKY4dE9a7hARAsJBVJbBdL702TL
```

البرامج غير موقَّعة بعد من نظام التشغيل (لا توقيع شيفرة من Apple/Microsoft): قد يحذّر macOS عند أول تشغيل (`xattr -d com.apple.quarantine fkm fkmd`)، وقد تقول Windows SmartScreen «ناشر غير معروف». ولذلك يهمّ التحققان أعلاه.

## الشيفرة المصدرية والبناء بنفسك

الشيفرة المصدرية كلها علنية (رخصة MIT): <https://github.com/tucibeyin/fikrimdir>. بُنيت الملفات التنفيذية لهذا الإصدار من الإيداع `66759a0`. يمكنك قراءة الشيفرة وبناءها بنفسك إن شئت (Go 1.24):

```
git clone https://github.com/tucibeyin/fikrimdir
cd fikrimdir/chain
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

الملف التنفيذي الذي تبنيه بنفسك ينضم إلى الشبكة نفسها وبالقواعد نفسها كالذي نزّلته. وقواعد الإجماع مكتوبة في [الورقة البيضاء للبروتوكول](/whitepaper.html).

## إنشاء محفظة

```
./fkm new
```

يطلب كلمة مرور ويطبع **عبارة استرداد من 24 كلمة**. اكتبها على ورقة ولا تشاركها مع أحد: إن فقدتها فلن يستطيع أحد الوصول إلى telif وأفكارك، ولن نستطيع استعادتها نحن. والسطر الأخير من الناتج هو عنوانك (`fkm1…`)؛ ويمكن عرضه لاحقاً بـ `./fkm addr` أيضاً. يُحفظ ملف المحفظة مشفّراً بكلمة مرورك في `~/.fkm/wallet.json`.

## تشغيل العقدة والمعدِّن

```
./fkmd -net mainnet -data ./fikrimdir-data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717 \
  -mine -miner fkm1...عنوانك
```

- `-miner` هو العنوان الذي تُكتب فيه المكافأة.
- تنزّل العقدة السلسلة من أقرانها وتتحقق منها؛ وقد تستغرق المزامنة الأولى بعض الوقت. لمعرفة الحالة اكتب `./fkm status` في نافذة أخرى (الارتفاع وعدد الأقران).
- لكي يتمكن الآخرون من الاتصال بك أضف `-listen 0.0.0.0:7717` وافتح المنفذ 7717/tcp؛ ولا حاجة إلى ذلك خلف المودم، فالتعدين يعمل رغم ذلك.
- لتطبيق نقاط التحقق المرتبطة بمرساة بيتكوين يمكنك إضافة `-checkpoints ./checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints`.
- أوقف العقدة بـ Ctrl+C قبل إغلاقها؛ وتتابع من حيث توقفت ما دام مجلد البيانات لم يُحذف.

لرؤية رصيدك اكتب `./fkm balance`. وإن أردت استخدام المحفظة فقط دون تشغيل عقدتك الخاصة فأضف `-rpc https://fikrimdir.com/api/rpc` إلى أوامر `fkm`.

## كتابة فكرة

```
./fkm mint -public -text "فكرتي هنا."
```

إن لم تمرّر `-public` فتُكتب الفكرة مشفّرة (PRIVATE) افتراضياً. استخدم `-image` و`-audio` للصورة والصوت، و`-ref` للإحالة إلى أفكار أخرى. اكتب `./fkm` لعرض جميع الأوامر. الفكرة المكتوبة دائمة في السلسلة ولا يمكن حذفها.

## حدود بصدق

- الشبكة جديدة وعدد معدِّنيها قليل؛ وقد يكون زمن الكتلة في الأيام الأولى أطول من المستهدف (10 دقائق). انتظر عدة تأكيدات للكتل في المعاملات ذات القيمة.
- هذا هو الإصدار الأول ولم يُختبر البرنامج على نطاق واسع بعد. استخدمه على مسؤوليتك.
- telif وpatent مجرد أسماء وحدات؛ ولا تمنحان حق مؤلف قانونياً ولا تسجيل براءة اختراع، وليستا نصيحة استثمارية.
- للإبلاغ عن مشكلة: [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).

# التعدين والتنزيل

توفّر هذه الصفحة البرنامجين اللازمين للانضمام إلى شبكة fikrimdir: **fkmd** (العقدة والمعدِّن) و**fkm** (المحفظة وسطر الأوامر). وكلاهما موجود في كل أرشيف. الشبكة بلا إذن: لا حاجة إلى إذن أحد ولا إلى حساب.

## كيف تكسب أول telif

لا تُوزَّع عملة telif، ومصدرها الوحيد هو الكتل. وطريقة الحصول على أول telif هي التعدين: فالمعدِّن الذي يجد كتلة يتلقى مكافأة الكتلة (حالياً 47٬500 TELIF) في عنوانه؛ وتصبح المكافأة قابلة للإنفاق بعد 100 كتلة. يحتاج Argon2id إلى 16 ميبيبايت من الذاكرة في كل محاولة، لذا يكفي معالج عادي؛ ولا ميزة لبطاقات الرسوميات أو العتاد الخاص.

الفكرة الصغيرة (نص وصورة صغيرة حتى 64 كيلوبايت ثنائي) لا تحتاج إلى telif؛ إذ يُحلّ إثبات عمل صغير فقط. فلا يلزمك كسب telif أولاً قبل أن تبدأ بكتابة الأفكار.

## التنزيل

| النظام | الملف | SHA-256 |
|---|---|---|
| Linux (x86-64) | [fikrimdir-linux-amd64.tar.gz](/indir/fikrimdir-linux-amd64.tar.gz) | `707b546d91c3c8f0e3aba340a17fb785f111d15b219eab88289b6ddb615107bf` |
| Linux (ARM64) | [fikrimdir-linux-arm64.tar.gz](/indir/fikrimdir-linux-arm64.tar.gz) | `b6af46c90bd01fbe6940a54a1058c1369234b09f859d6e47bb4edead64aeb99e` |
| macOS (Apple Silicon) | [fikrimdir-darwin-arm64.tar.gz](/indir/fikrimdir-darwin-arm64.tar.gz) | `d2a4e67ec2e510129d1b4281a3225875d14fb501eddbe2bc99bb854ee4c7afc5` |
| macOS (Intel) | [fikrimdir-darwin-amd64.tar.gz](/indir/fikrimdir-darwin-amd64.tar.gz) | `2246e8d1a6be532357ff7de8cd5ba45ed1cced6cc2a651e5db824e5686ae9a53` |
| Windows (x86-64) | [fikrimdir-windows-amd64.zip](/indir/fikrimdir-windows-amd64.zip) | `2458b0e23f85b02c96efd7aa5b99118965208597391b18d7b9cfb2743516cf6a` |

الإصدار: 29‏/12‏/2026 (أوامر `fkm` المحدّثة `list`/`balance`/`show`/`verify-proof`، حفظ آمن لملف المحفظة، دعم عناوين بديلة لـ `-checkpoints-url`). جميع البصمات في ملف واحد: [SHA256SUMS](/indir/SHA256SUMS) (التوقيع: [SHA256SUMS.sig](/indir/SHA256SUMS.sig)).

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

الشيفرة المصدرية كلها علنية (رخصة MIT): <https://github.com/tucibeyin/fikrimdir>. بُنيت الملفات التنفيذية لهذا الإصدار من الإيداع `b81198d`. يمكنك قراءة الشيفرة وبناءها بنفسك إن شئت (Go 1.24):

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
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -mine -miner fkm1...عنوانك
```

- `-miner` هو العنوان الذي تُكتب فيه المكافأة.
- تنزّل العقدة السلسلة من أقرانها وتتحقق منها؛ وقد تستغرق المزامنة الأولى بعض الوقت. لمعرفة الحالة اكتب `./fkm status` في نافذة أخرى (الارتفاع وعدد الأقران).
- لكي يتمكن الآخرون من الاتصال بك أضف `-listen 0.0.0.0:7717` وافتح المنفذ 7717/tcp؛ ولا حاجة إلى ذلك خلف المودم، فالتعدين يعمل رغم ذلك.
- لتطبيق نقاط التحقق المرتبطة بمرساة بيتكوين يمكنك إضافة `-checkpoints ./checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints`.
- أوقف العقدة بـ Ctrl+C قبل إغلاقها؛ وتتابع من حيث توقفت ما دام مجلد البيانات لم يُحذف.

لرؤية رصيدك اكتب `./fkm balance`. وإن أردت استخدام المحفظة فقط دون تشغيل عقدتك الخاصة فأضف `-rpc https://fikrimdir.com/api/rpc` إلى أوامر `fkm`.

## تشغيل عقدة تحفظ السلسلة (عقدة أرشيف)

لتبقى الشبكة حيّة تلزم عقد تحتفظ بنسخة كاملة من السلسلة، ولا يلزمك التعدين لذلك. تنزّل العقدة الكاملة كل الكتل (بما فيها نصوص الأفكار وصورها وصوتها)، وتتحقق منها وفق القواعد وتخزّنها؛ ولا يوجد تقليم (pruning). وبذلك تتحقق أيضًا من إثبات أفكارك دون الاعتماد على أحد.

**القرص.** السلسلة اليوم بضعة ميغابايت. ويتوقف النمو على الاستخدام: بضعة غيغابايت سنويًا للأفكار النصية فقط، ومئات الغيغابايت مع ازدياد الصور والصوت والمقاطع؛ ومع حدّ 16 ميبيبايت للكتلة يبلغ السقف النظري نحو 840 غيغابايت سنويًا. لأرشيف دائم ابدأ بقرص لا يقل عن 100 غيغابايت وراقب النمو. يعمل 1 غيغابايت من الذاكرة (مع swap) ويكفي 2 غيغابايت براحة. المعالج غير مهم كثيرًا (تحقق Argon2id واحد بحجم 16 ميبيبايت لكل كتلة).

**الأمر** (بدون معدِّن؛ مع `-listen` ومنفذ 7717/tcp مفتوح يستطيع الآخرون تنزيل السلسلة منك، وخلف راوتر منزلي لا حاجة لهذين الإعدادين):

```
./fkmd -net mainnet -data /var/lib/fikrimdir-veri \
  -listen 0.0.0.0:7717 \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints /var/lib/fikrimdir-veri/kontrol-noktalari.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints
```

**ليبقى يعمل (Linux، systemd).** بعد إنشاء مستخدم `fikrimdir` ومجلد البيانات ضع في `/etc/systemd/system/fikrimdir-node.service`:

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

ثم `sudo systemctl enable --now fikrimdir-node`.

**التحقق.** يعرض `./fkm status` الارتفاع وعدد الأقران؛ قارن الارتفاع بـ <https://fikrimdir.com/api/v1/chain/status>: يجب أن يتساوى أو يتقارب ببضع كتل. قد تستغرق المزامنة الأولى من دقائق إلى ساعات بحسب حجم السلسلة. راقب القرص بـ `df -h`. حتى لو حُذف مجلد البيانات تُنزَّل السلسلة من الأقران مجددًا؛ المهم حقًا محفظتك وكلماتك الـ24 (وهي منفصلة وليست في مجلد بيانات العقدة).

**الإدراج في القائمة.** إن كنت تشغّل عقدة عامة تعمل دائمًا وتريد إدراجها قرينًا ابتدائيًا (seed) فأرسل عنوانك (`IP:7717`) إلى [iletisim@fikrimdir.com](mailto:iletisim@fikrimdir.com).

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

# fikrimdir

[English](../README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · **العربية** · [中文](README.zh.md)

سلسلة كتل للأفكار. سجل UTXO غير مقيّد بإذن يعتمد على إثبات العمل (proof-of-work): تُكتب الأفكار (نص، صورة، صوت، وفيديو قصير) علناً أو مشفّرة، وتبقى تحت مفاتيح صاحبها ويمكن نقل ملكيتها.

- الموقع ومستكشف السلسلة المباشر: <https://fikrimdir.com/ar/>
- الشبكة: **fikir**، العملة الأساسية: **telif** (`TELIF`)، العملة الثانية: **patent** (`PATENT`). هذه أسماء وحدات داخل البروتوكول فقط؛ لا تمنح تسجيلاً قانونياً لحقوق التأليف أو براءات الاختراع وليست نصيحة استثمارية.
- الأوراق البيضاء (الرياضية): [`docs/`](.) و <https://fikrimdir.com/ar/whitepaper.html>
- التحميل ودليل التعدين: <https://fikrimdir.com/ar/indir.html> (البصمات موقّعة بـ `ed25519`)

## بنية المستودع

| المجلد | المحتوى |
|---|---|
| `chain/` | مكتبة السلسلة بلغة Go: الإجماع، حالة UTXO والأفكار، العقدة (`fkmd`)، المحفظة وسطر الأوامر (`fkm`)، ومحفظة المتصفح (`WASM`) |
| `backend/` | FastAPI: واجهة `/api/v1` العامة، وكيل RPC للمحفظة، والترسيخ على Bitcoin (`OpenTimestamps`) |
| `frontend/` | الموقع الثابت، المستكشف، ومحفظة المتصفح |
| `docs/` | مصادر الأوراق البيضاء (Markdown + KaTeX) وأدوات بناء الموقع |
| `deploy/` | إعدادات مرجعية للنشر و nginx و systemd والمراقبة |

## البناء والاختبار

```bash
cd chain
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkmd ./cmd/fkmd
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o fkm  ./cmd/fkm
```

تشغيل العقدة / المعدّن:

```bash
./fkmd -net mainnet -data ./data \
  -seeds 31.56.7.48:7717,62.105.221.41:7717,5.249.165.10:7717,45.146.252.165:7717 \
  -checkpoints ./data/checkpoints.txt \
  -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints \
  -mine -miner <عنوان fkm1…>
```

قواعد الإجماع موثّقة في [`docs/whitepaper.ar.md`](whitepaper.ar.md) (النص الأصلي المعتمد بالتركية: [`docs/whitepaper.tr.md`](whitepaper.tr.md)). أي تعديل يمس شيفرة الإجماع يتطلب متجهات اختبار ويُنفّذ وفق أصول التفرّع الصلب (hard fork).

## الأمان

للإبلاغ عن ثغرة أمنية، راجع [security.txt](https://fikrimdir.com/.well-known/security.txt) أو راسل `iletisim@fikrimdir.com`. يُرجى الإبلاغ بشكل خاص أولاً.

## الرخصة

MIT — راجع [LICENSE](../LICENSE).

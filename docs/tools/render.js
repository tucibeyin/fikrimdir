// stdin: [{"tex": "...", "display": true|false}, ...]  ->  stdout: ["<span class=katex>…</span>", ...]
// Kullanım: docs/tools'ta `npm install`, sonra build_site.py bu betiği çağırır.
const katex = require("katex");
let raw = "";
process.stdin.on("data", (d) => (raw += d));
process.stdin.on("end", () => {
  const items = JSON.parse(raw);
  const out = items.map((it) =>
    katex.renderToString(it.tex, { displayMode: !!it.display, throwOnError: true, output: "htmlAndMathml", strict: "warn", trust: false })
  );
  process.stdout.write(JSON.stringify(out));
});

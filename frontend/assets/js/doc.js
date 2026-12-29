// Belge sayfaları: (1) "Markdown'ı kopyala" düğmesi, (2) sayfalar arası geçişte yalnızca içerik alanını değiştir
// (ortak üst/alt bilgi yerinde kalır). Betik yoksa her adres kendi başına tam bir HTML sayfasıdır (botlar, LLM'ler).
(function () {
    'use strict';

    // Bu adresler aynı şablonu ve CSS'i paylaşır; ana sayfa, gezgin ve cüzdan kendi tasarımıyla tam yüklenir.
    var DOC_RE = /^(?:\/(?:en|de|ru|ar|zh))?\/(?:whitepaper|whitepaper-telif|whitepaper-patent|kurucu-fikir|indir|howto)\.html$|^(?:\/(?:en|de|ru|ar|zh))?\/zincir$/;
    function langOf(p) { var m = /^\/(en|de|ru|ar|zh)(?:\/|$)/.exec(p); return m ? m[1] : 'tr'; }
    var T = {};
    try { T = JSON.parse(document.getElementById('i18n').textContent); } catch (e) { /* sözlük yoksa varsayılan */ }

    document.addEventListener('click', function (ev) {
        var btn = ev.target.closest && ev.target.closest('[data-copy-md]');
        if (!btn) { return; }
        var label = btn.textContent;
        fetch(btn.getAttribute('data-copy-md'), { credentials: 'omit' })
            .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.text(); })
            .then(function (t) { return navigator.clipboard.writeText(t); })
            .then(function () { btn.textContent = T.copied || 'Copied'; })
            .catch(function () { btn.textContent = T.copyfail || 'Copy failed'; })
            .then(function () { setTimeout(function () { btn.textContent = label; }, 2000); });
    });


    // Canlı durum: [data-live-idea] öğelerine, belgedeki örnek fikrin güncel durumunu API'den yazar (onay sayısı, sayaç,
    // Bitcoin çıpası). Metinler textContent ile basılır; API yanıtı HTML sayılmaz.
    var LIVE = {
        tr: ['Canlı durum', 'blok #{b}', '{n} onay', 'sayaç {c}', 'Bitcoin çıpası: blok #{a}, Bitcoin #{x} içinde onaylı', 'Bitcoin çıpası: blok #{a} damgalandı, onay bekleniyor', 'Bitcoin çıpası: henüz alınmadı (her 36 blokta bir)', 'şu an alınamadı'],
        en: ['Live status', 'block #{b}', '{n} confirmations', 'counter {c}', 'Bitcoin anchor: block #{a}, confirmed in Bitcoin #{x}', 'Bitcoin anchor: block #{a} stamped, awaiting confirmation', 'Bitcoin anchor: not taken yet (every 36 blocks)', 'unavailable right now'],
        de: ['Live-Status', 'Block #{b}', '{n} Bestätigungen', 'Zähler {c}', 'Bitcoin-Anker: Block #{a}, bestätigt in Bitcoin #{x}', 'Bitcoin-Anker: Block #{a} gestempelt, Bestätigung ausstehend', 'Bitcoin-Anker: noch nicht gesetzt (alle 36 Blöcke)', 'derzeit nicht abrufbar'],
        ru: ['Текущее состояние', 'блок #{b}', '{n} подтверждений', 'счётчик {c}', 'якорь Bitcoin: блок #{a}, подтверждён в Bitcoin #{x}', 'якорь Bitcoin: блок #{a} проштампован, ждёт подтверждения', 'якорь Bitcoin: ещё не взят (каждые 36 блоков)', 'сейчас недоступно'],
        ar: ['الحالة الحية', 'الكتلة #{b}', '{n} تأكيدات', 'العدّاد {c}', 'مرساة Bitcoin: الكتلة #{a}، مؤكدة في Bitcoin #{x}', 'مرساة Bitcoin: الكتلة #{a} مختومة، بانتظار التأكيد', 'مرساة Bitcoin: لم تؤخذ بعد (كل 36 كتلة)', 'غير متاح الآن'],
        zh: ['实时状态', '区块 #{b}', '{n} 次确认', '计数器 {c}', 'Bitcoin 锚点：区块 #{a}，已在 Bitcoin #{x} 中确认', 'Bitcoin 锚点：区块 #{a} 已加盖时间戳，等待确认', 'Bitcoin 锚点：尚未锚定（每 36 个区块一次）', '暂时无法获取']
    };
    function fmt(t, v) { return t.replace(/\{(\w)\}/g, function (_, k) { return v[k]; }); }
    function getJSON(u) { return fetch(u, { credentials: 'omit' }).then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.json(); }); }
    function live() {
        var els = document.querySelectorAll('[data-live-idea]');
        if (!els.length || !window.fetch) { return; }
        var M = LIVE[langOf(location.pathname)] || LIVE.en;
        els.forEach(function (el) {
            var id = el.getAttribute('data-live-idea');
            if (!/^[0-9a-f]{64}$/.test(id)) { return; }
            Promise.all([getJSON('/api/v1/fikirler/' + id), getJSON('/api/v1/chain/status'), getJSON('/api/v1/anchors')]).then(function (r) {
                var o = r[0].output, born = o.fikir.content_height, parts = [M[0] + ': ' + fmt(M[1], { b: born }), fmt(M[2], { n: Math.max(0, r[1].height - born + 1) }), fmt(M[3], { c: o.fikir.counter })];
                var a = r[2].filter(function (x) { return x.height >= born; }).sort(function (x, y) { return x.height - y.height; })[0];
                if (a && a.status === 'confirmed' && a.bitcoin_height) { parts.push(fmt(M[4], { a: a.height, x: a.bitcoin_height })); }
                else if (a) { parts.push(fmt(M[5], { a: a.height })); }
                else { parts.push(M[6]); }
                el.textContent = parts.join(' · ');
                el.classList.add('live-on');
            }).catch(function () { el.textContent = M[0] + ': ' + M[7]; });
        });
    }
    live();

    if (!window.fetch || !window.DOMParser || !window.history || !history.pushState) { return; }

    // Yalnız aynı dildeki belge sayfaları arasında yumuşak geçiş (dil/yön değişimi tam yükleme ister).
    function isDoc(u) { return u.origin === location.origin && DOC_RE.test(u.pathname); }
    function sameLang(u) { return langOf(u.pathname) === langOf(location.pathname); }

    function swap(html) {
        var next = new DOMParser().parseFromString(html, 'text/html');
        var nm = next.querySelector('main.doc'), cm = document.querySelector('main.doc');
        if (!nm || !cm) { return false; }
        next.querySelectorAll('head link[rel="stylesheet"]').forEach(function (l) {
            var href = l.getAttribute('href');
            if (!document.querySelector('head link[rel="stylesheet"][href="' + href + '"]')) { document.head.appendChild(l.cloneNode(true)); }
        });
        cm.innerHTML = nm.innerHTML;
        document.title = next.title;
        ['link[rel="canonical"]', 'link[rel="alternate"][type="text/markdown"]', 'meta[name="description"]'].forEach(function (sel) {
            var a = document.head.querySelector(sel), b = next.head.querySelector(sel);
            if (a && b) { a.setAttribute(a.hasAttribute('content') ? 'content' : 'href', b.getAttribute(b.hasAttribute('content') ? 'content' : 'href')); }
        });
        var fa = document.querySelector('.sc-footer a[rel="alternate"]'), fb = next.querySelector('.sc-footer a[rel="alternate"]');
        if (fa && fb) { fa.setAttribute('href', fb.getAttribute('href')); }
        ['.sc-lang', '.sc-langs'].forEach(function (sel) {  // dil bağlantıları yeni sayfanın karşılıklarına işaret etsin
            var x = document.querySelector(sel), y = next.querySelector(sel);
            if (x && y) { x.innerHTML = y.innerHTML; }
        });
        document.querySelectorAll('link[rel="alternate"][hreflang]').forEach(function (n) { n.remove(); });
        next.head.querySelectorAll('link[rel="alternate"][hreflang]').forEach(function (n) { document.head.appendChild(n.cloneNode(true)); });
        return true;
    }

    function go(url, push) {
        fetch(url, { credentials: 'omit', headers: { Accept: 'text/html' } })
            .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.text(); })
            .then(function (html) {
                if (!swap(html)) { throw new Error('kabuk'); }
                if (push) { history.pushState({ doc: 1 }, '', url); }
                live();
                var u = new URL(url, location.href), el = u.hash && document.getElementById(decodeURIComponent(u.hash.slice(1)));
                if (el) { el.scrollIntoView(); } else { window.scrollTo(0, 0); }
            })
            .catch(function () { location.href = url; });
    }

    document.addEventListener('click', function (ev) {
        if (ev.defaultPrevented || ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) { return; }
        var a = ev.target.closest && ev.target.closest('a[href]');
        if (!a || a.target || a.hasAttribute('download')) { return; }
        var u = new URL(a.href, location.href);
        if (!isDoc(u) || !sameLang(u) || (u.pathname === location.pathname && u.hash)) { return; }
        if (!isDoc(new URL(location.href))) { return; }
        ev.preventDefault();
        go(u.pathname + u.search + u.hash, true);
    });

    window.addEventListener('popstate', function () {
        if (isDoc(new URL(location.href))) { go(location.pathname + location.search + location.hash, false); }
    });
})();

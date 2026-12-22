// Belge sayfaları: (1) "Markdown'ı kopyala" düğmesi, (2) sayfalar arası geçişte yalnızca içerik alanını değiştir
// (ortak üst/alt bilgi yerinde kalır). Betik yoksa her adres kendi başına tam bir HTML sayfasıdır (botlar, LLM'ler).
(function () {
    'use strict';

    // Bu adresler aynı şablonu ve CSS'i paylaşır; ana sayfa, gezgin ve cüzdan kendi tasarımıyla tam yüklenir.
    var DOC_RE = /^(?:\/(?:en|de|ru|ar))?\/(?:whitepaper|whitepaper-telif|whitepaper-patent|kurucu-fikir|indir|kullanim)\.html$|^(?:\/(?:en|de|ru|ar))?\/zincir$/;
    function langOf(p) { var m = /^\/(en|de|ru|ar)(?:\/|$)/.exec(p); return m ? m[1] : 'tr'; }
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

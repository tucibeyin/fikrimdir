// Dil önerisi: tarayıcı dili sayfa dilinden farklıysa ve sayfanın o dilde karşılığı varsa küçük bir şerit gösterir.
// Otomatik yönlendirme YAPMAZ (arama motorları ve kullanıcı seçimi için); kapatılınca oturum boyunca tekrar çıkmaz.
(function () {
    'use strict';
    var MSG = {
        tr: ['Bu sayfa Türkçe de var.', 'Türkçe'],
        en: ['This page is also available in English.', 'English'],
        de: ['Diese Seite gibt es auch auf Deutsch.', 'Deutsch'],
        ru: ['Эта страница есть и на русском языке.', 'Русский'],
        ar: ['هذه الصفحة متاحة أيضاً بالعربية.', 'العربية'],
        zh: ['本页面也提供中文版本。', '中文']
    };
    try { if (sessionStorage.getItem('fk.lang.dismiss')) { return; } } catch (e) { /* depolama kapalı */ }
    var cur = (document.documentElement.lang || 'tr').slice(0, 2);
    var prefs = (navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language || '']);
    var want = null;
    for (var i = 0; i < prefs.length; i++) {
        var c = String(prefs[i]).slice(0, 2).toLowerCase();
        if (MSG[c]) { want = c; break; }
    }
    if (!want || want === cur) { return; }
    var alt = document.querySelector('link[rel="alternate"][hreflang="' + want + '"]');
    if (!alt) { return; }
    var bar = document.createElement('div');
    bar.className = 'sc-langbar';
    bar.setAttribute('role', 'note');
    bar.lang = want;
    bar.dir = want === 'ar' ? 'rtl' : 'ltr';
    var t = document.createElement('span'); t.textContent = MSG[want][0];
    var a = document.createElement('a'); a.href = alt.href; a.hreflang = want; a.textContent = MSG[want][1];
    var b = document.createElement('button'); b.type = 'button'; b.textContent = '×'; b.setAttribute('aria-label', 'Close');
    b.addEventListener('click', function () {
        bar.remove();
        try { sessionStorage.setItem('fk.lang.dismiss', '1'); } catch (e) { /* yok say */ }
    });
    bar.append(t, a, b);
    document.body.insertBefore(bar, document.body.firstChild);
})();

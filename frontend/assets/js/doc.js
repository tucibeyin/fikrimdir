// Belge sayfalarında "Markdown'ı kopyala" düğmesi: aynı sayfanın .md sürümünü panoya alır (LLM'e yapıştırmak için).
(function () {
    'use strict';
    document.querySelectorAll('[data-copy-md]').forEach(function (btn) {
        btn.addEventListener('click', function () {
            var label = btn.textContent;
            fetch(btn.getAttribute('data-copy-md'), { credentials: 'omit' })
                .then(function (r) { if (!r.ok) { throw new Error(r.status); } return r.text(); })
                .then(function (t) { return navigator.clipboard.writeText(t); })
                .then(function () { btn.textContent = 'Kopyalandı'; })
                .catch(function () { btn.textContent = 'Kopyalanamadı'; })
                .then(function () { setTimeout(function () { btn.textContent = label; }, 2000); });
        });
    });
})();

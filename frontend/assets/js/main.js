// fikrimdir.com — Ana etkileşim betiği
(function () {
    'use strict';

    // --- Canlı zincir sayaçları (ağ hatasında sessiz kalır) ---
    var live = document.getElementById('live');
    if (live && window.fetch) {
        var set = function (id, text) { var e = document.getElementById(id); if (e) e.textContent = text; };
        var load = function () {
            fetch('/api/v1/chain/status', { headers: { Accept: 'application/json' } })
                .then(function (r) { return r.ok ? r.json() : Promise.reject(); })
                .then(function (s) {
                    set('live-height', s.height.toLocaleString('tr-TR'));
                    set('live-fikirler', s.fikirler.toLocaleString('tr-TR'));
                    set('live-peers', String(s.peers));
                    set('live-subsidy', (s.subsidy / 1e8).toLocaleString('tr-TR'));
                })
                .catch(function () { /* sayaçlar "—" kalır */ });
        };
        load();
        setInterval(load, 60000);
    }
})();

// fikrimdir.com — Ana etkileşim betiği
(function () {
    'use strict';

    var T = {};
    try { T = JSON.parse(document.getElementById('i18n').textContent); } catch (e) { /* sözlük yoksa varsayılan */ }
    var LOC = T.locale || 'tr-TR';

    // --- Mobil menü ---
    var menuBtn = document.getElementById('menuBtn');
    var mobileMenu = document.getElementById('mobileMenu');

    if (menuBtn && mobileMenu) {
        menuBtn.addEventListener('click', function () {
            var isHidden = mobileMenu.classList.contains('hidden');
            mobileMenu.classList.toggle('hidden', !isHidden);
            var icon = menuBtn.querySelector('i');
            if (icon) {
                icon.className = isHidden ? 'fa-solid fa-xmark text-2xl' : 'fa-solid fa-bars text-2xl';
            }
        });

        // Mobil menü linkine tıklayınca kapat
        mobileMenu.querySelectorAll('a').forEach(function (link) {
            link.addEventListener('click', function () {
                mobileMenu.classList.add('hidden');
                var icon = menuBtn.querySelector('i');
                if (icon) icon.className = 'fa-solid fa-bars text-2xl';
            });
        });
    }

    // --- Navbar scroll gölgesi ---
    var navbar = document.getElementById('navbar');
    if (navbar) {
        window.addEventListener('scroll', function () {
            if (window.scrollY > 10) {
                navbar.classList.add('shadow-md');
            } else {
                navbar.classList.remove('shadow-md');
            }
        });
    }

    // --- SSS Accordion ---
    document.querySelectorAll('.faqBtn').forEach(function (btn) {
        btn.addEventListener('click', function () {
            var content = btn.nextElementSibling;
            var icon = btn.querySelector('i');

            // Diğerlerini kapat
            document.querySelectorAll('.faqContent').forEach(function (c) {
                if (c !== content) c.classList.add('hidden');
            });
            document.querySelectorAll('.faqBtn i').forEach(function (i) {
                if (i !== icon) i.style.transform = 'rotate(0deg)';
            });

            // Hedefi aç/kapat
            var isHidden = content.classList.contains('hidden');
            content.classList.toggle('hidden', !isHidden);
            if (icon) {
                icon.style.transform = isHidden ? 'rotate(180deg)' : 'rotate(0deg)';
            }
        });
    });

    // --- Scroll reveal animasyonu ---
    if ('IntersectionObserver' in window) {
        var revealObserver = new IntersectionObserver(function (entries) {
            entries.forEach(function (entry) {
                if (entry.isIntersecting) {
                    entry.target.style.opacity = '1';
                    entry.target.style.transform = 'translateY(0)';
                    revealObserver.unobserve(entry.target);
                }
            });
        }, { threshold: 0.1 });

        document.querySelectorAll('section > div').forEach(function (el) {
            el.style.opacity = '0';
            el.style.transform = 'translateY(20px)';
            el.style.transition = 'opacity 0.6s ease, transform 0.6s ease';
            revealObserver.observe(el);
        });
    }

    // --- Canlı zincir sayaçları (ağ hatasında sessiz kalır) ---
    var live = document.getElementById('live');
    if (live && window.fetch) {
        var set = function (id, text) { var e = document.getElementById(id); if (e) e.textContent = text; };
        var load = function () {
            fetch('/api/v1/chain/status', { headers: { Accept: 'application/json' } })
                .then(function (r) { return r.ok ? r.json() : Promise.reject(); })
                .then(function (s) {
                    set('live-height', s.height.toLocaleString(LOC));
                    set('live-fikirler', s.fikirler.toLocaleString(LOC));
                    set('live-peers', String(s.peers));
                    set('live-subsidy', (s.subsidy / 1e8).toLocaleString(LOC) + ' TELIF');
                    set('live-patent-subsidy', '+ ' + ((s.patent_subsidy || 0) / 1e8).toLocaleString(LOC) + ' PATENT');
                })
                .catch(function () { /* sayaçlar "—" kalır */ });
        };
        load();
        setInterval(load, 60000);
    }
})();

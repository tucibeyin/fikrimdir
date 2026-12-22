# ruff: noqa: E501
"""/zincir özetinin dil tablosu (tr kaynak; en, de, ru, ar). Anahtarlar tüm dillerde aynıdır (test denetler).
Özel adlar (fikrimdir, telif, patent, TELIF, PATENT) çevrilmez. Sayı biçimi: (binlik ayraç, ondalık ayraç)."""

LANGS = ("tr", "en", "de", "ru", "ar")
NUMFMT = {"tr": (".", ","), "en": (",", "."), "de": (".", ","), "ru": ("\u00a0", ","), "ar": (",", ".")}

STR: dict[str, dict[str, str]] = {
    "tr": {
        "title": "fikrimdir zinciri: canlı özet", "updated": "Güncelleme",
        "intro": "Ağ: fikir (mainnet). Coin: telif (TELIF), ikinci coin: patent (PATENT).",
        "intro_html": "Bu sayfa betiksiz okunabilir özettir; etkileşimli sürüm <a href=\"{explorer}\">zincir gezgini</a>dir.",
        "height": "Zincir yüksekliği", "tip": "Uç blok kimliği", "ideas": "Zincirdeki fikir sayısı", "utxo": "Harcanmamış çıktı (UTXO)",
        "pool": "Bellek havuzu: {m} işlem; bağlı eş: {p}", "reward": "Sonraki blok ödülü", "blocks": "Son bloklar",
        "h_height": "Yükseklik", "h_id": "Blok kimliği", "h_time": "Zaman", "h_txs": "İşlem", "h_size": "Boyut (bayt)",
        "anchors": "Bitcoin çıpaları (OpenTimestamps)", "h_block": "Blok", "h_status": "Durum", "h_btc": "Bitcoin yüksekliği",
        "confirmed": "onaylı", "pending": "bekliyor", "none": "Henüz çıpa yok (ilk çıpa blok 36'da atılır).",
        "foot": "Gezgin: {explorer} · Belgeler: {llms}",
    },
    "en": {
        "title": "The fikrimdir chain: live summary", "updated": "Updated",
        "intro": "Network: idea (mainnet). Coin: telif (TELIF), second coin: patent (PATENT).",
        "intro_html": "This page is a summary readable without scripts; the interactive version is the <a href=\"{explorer}\">chain explorer</a>.",
        "height": "Chain height", "tip": "Tip block ID", "ideas": "Ideas on the chain", "utxo": "Unspent outputs (UTXO)",
        "pool": "Mempool: {m} transactions; connected peers: {p}", "reward": "Next block reward", "blocks": "Latest blocks",
        "h_height": "Height", "h_id": "Block ID", "h_time": "Time", "h_txs": "Transactions", "h_size": "Size (bytes)",
        "anchors": "Bitcoin anchors (OpenTimestamps)", "h_block": "Block", "h_status": "Status", "h_btc": "Bitcoin height",
        "confirmed": "confirmed", "pending": "pending", "none": "No anchors yet (the first anchor is set at block 36).",
        "foot": "Explorer: {explorer} · Documents: {llms}",
    },
    "de": {
        "title": "Die fikrimdir-Chain: Live-Zusammenfassung", "updated": "Aktualisiert",
        "intro": "Netzwerk: Idee (Mainnet). Coin: telif (TELIF), zweiter Coin: patent (PATENT).",
        "intro_html": "Diese Seite ist eine ohne Skripte lesbare Zusammenfassung; die interaktive Version ist der <a href=\"{explorer}\">Chain-Explorer</a>.",
        "height": "Chain-Höhe", "tip": "ID des Spitzenblocks", "ideas": "Ideen in der Chain", "utxo": "Nicht ausgegebene Outputs (UTXO)",
        "pool": "Mempool: {m} Transaktionen; verbundene Peers: {p}", "reward": "Nächste Blockbelohnung", "blocks": "Neueste Blöcke",
        "h_height": "Höhe", "h_id": "Block-ID", "h_time": "Zeit", "h_txs": "Transaktionen", "h_size": "Größe (Byte)",
        "anchors": "Bitcoin-Anker (OpenTimestamps)", "h_block": "Block", "h_status": "Status", "h_btc": "Bitcoin-Höhe",
        "confirmed": "bestätigt", "pending": "ausstehend", "none": "Noch keine Anker (der erste Anker wird bei Block 36 gesetzt).",
        "foot": "Explorer: {explorer} · Dokumente: {llms}",
    },
    "ru": {
        "title": "Цепочка fikrimdir: сводка в реальном времени", "updated": "Обновлено",
        "intro": "Сеть: идея (mainnet). Монета: telif (TELIF), вторая монета: patent (PATENT).",
        "intro_html": "Эта страница — сводка, читаемая без скриптов; интерактивная версия — <a href=\"{explorer}\">обозреватель цепочки</a>.",
        "height": "Высота цепочки", "tip": "Идентификатор верхнего блока", "ideas": "Идей в цепочке", "utxo": "Непотраченные выходы (UTXO)",
        "pool": "Мемпул: {m} транзакций; подключённых узлов: {p}", "reward": "Награда за следующий блок", "blocks": "Последние блоки",
        "h_height": "Высота", "h_id": "Идентификатор блока", "h_time": "Время", "h_txs": "Транзакции", "h_size": "Размер (байт)",
        "anchors": "Якоря Bitcoin (OpenTimestamps)", "h_block": "Блок", "h_status": "Состояние", "h_btc": "Высота Bitcoin",
        "confirmed": "подтверждён", "pending": "ожидает", "none": "Якорей пока нет (первый якорь ставится на блоке 36).",
        "foot": "Обозреватель: {explorer} · Документы: {llms}",
    },
    "ar": {
        "title": "سلسلة fikrimdir: ملخص مباشر", "updated": "آخر تحديث",
        "intro": "الشبكة: فكرة (mainnet). العملة: telif (TELIF)، العملة الثانية: patent (PATENT).",
        "intro_html": "هذه الصفحة ملخص يُقرأ دون سكربتات؛ والنسخة التفاعلية هي <a href=\"{explorer}\">مستكشف السلسلة</a>.",
        "height": "ارتفاع السلسلة", "tip": "معرّف الكتلة الأخيرة", "ideas": "عدد الأفكار في السلسلة", "utxo": "المخرجات غير المنفقة (UTXO)",
        "pool": "مجمّع الذاكرة: {m} معاملة؛ العُقد المتصلة: {p}", "reward": "مكافأة الكتلة التالية", "blocks": "أحدث الكتل",
        "h_height": "الارتفاع", "h_id": "معرّف الكتلة", "h_time": "الوقت", "h_txs": "المعاملات", "h_size": "الحجم (بايت)",
        "anchors": "مراسي بيتكوين (OpenTimestamps)", "h_block": "الكتلة", "h_status": "الحالة", "h_btc": "ارتفاع بيتكوين",
        "confirmed": "مؤكَّدة", "pending": "قيد الانتظار", "none": "لا توجد مراسٍ بعد (تُوضع أول مرساة عند الكتلة 36).",
        "foot": "المستكشف: {explorer} · الوثائق: {llms}",
    },
}

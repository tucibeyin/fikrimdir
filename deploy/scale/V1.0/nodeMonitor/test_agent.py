"""Çevrimdışı birim testleri (ağ ve Telegram yok). Çalıştırma: python3 -m unittest -v test_agent  (nodeMonitor/ içinde)."""
import os
import unittest
import urllib.request

os.environ.update(FKM_TG_BOT_TOKEN="x", FKM_TG_CHAT_ID="1")
import agent  # noqa: E402
from metrics import Metrics, serve  # noqa: E402

FOUNDER = "a" * 64
USER = "b" * 64
OTHER = "c" * 64
FID = "d" * 64


def out(owner, value=0, record=0, mode=None, fikir_id=None):
    return {"owner": owner, "value": value, "record": record, "mode": mode, "fikir_id": fikir_id}


def block(height, *txs):
    return {"height": height, "id": f"id{height}", "time": 1000 + height, "txs": list(txs)}


COINBASE = {"coinbase": True, "outputs": [out(FOUNDER, 47500)]}


class MetricsTest(unittest.TestCase):
    def test_render_and_labels(self):
        m = Metrics()
        m.describe("x_total", "counter", "yardım")
        m.inc("x_total", 0, kind="a")
        m.inc("x_total", 2, kind="a")
        m.set("x_total", 7, kind='b"q')
        text = m.render()
        self.assertIn("# TYPE x_total counter", text)
        self.assertIn('x_total{kind="a"} 2', text)
        self.assertIn('x_total{kind="b\\"q"} 7', text)

    def test_large_values_keep_precision(self):
        # unix zamanı %g ile 1.79777e+09'a kısalıp AgentStale'i yanlış ateşlemişti
        m = Metrics()
        m.describe("t_seconds", "gauge", "zaman")
        m.set("t_seconds", 1797771714.25)
        self.assertIn("t_seconds 1797771714.25", m.render())

    def test_http_endpoint(self):
        m = Metrics()
        m.describe("g", "gauge", "h")
        m.set("g", 5)
        srv = serve(m, "127.0.0.1", 0)
        try:
            port = srv.server_address[1]
            body = urllib.request.urlopen(f"http://127.0.0.1:{port}/metrics", timeout=5).read().decode()
            self.assertIn("g 5", body)
            with self.assertRaises(Exception):
                urllib.request.urlopen(f"http://127.0.0.1:{port}/baska", timeout=5)
        finally:
            srv.shutdown()
            srv.server_close()


class BlockEventsTest(unittest.TestCase):
    def test_telif_format_and_patent_transfer(self):
        self.assertEqual(agent.telif(47500 * agent.COIN), "47.500,00")
        self.assertEqual(agent.telif(5 * agent.COIN // 2), "2,50")
        o1, o2 = out(OTHER, 10 * agent.COIN), out(USER, 3 * agent.COIN)
        o1["asset"], o2["asset"] = 1, 0
        lines = agent.block_events(block(7, COINBASE, {"coinbase": False, "outputs": [o1, o2]}), {FOUNDER})
        text = "\n".join(lines)
        self.assertIn("10,00 PATENT", text)
        self.assertIn("3,00 TELIF", text)
        self.assertNotIn("13,00", text)

    def test_classification_and_counts(self):
        owners = {FOUNDER}
        b = block(
            5, COINBASE,
            {"coinbase": False, "outputs": [out(USER, record=1, mode="public", fikir_id=FID)]},        # yeni fikir + yeni adres
            {"coinbase": False, "outputs": [out(OTHER, 100), out(FOUNDER, 50)]},                       # transfer + yeni adres
            {"coinbase": False, "outputs": [out(FOUNDER, record=3, fikir_id=FID)]},                    # güncelleme
        )
        counts = {}
        lines = agent.block_events(b, owners, counts)
        self.assertEqual(counts, {"new_fikir": 1, "new_address": 2, "transfer": 1, "update": 1})
        self.assertEqual(len(lines), 5)
        self.assertEqual(owners, {FOUNDER, USER, OTHER})

    def test_coinbase_is_silent_and_counts_optional(self):
        self.assertEqual(agent.block_events(block(1, COINBASE), set()), [])


class StepTest(unittest.TestCase):
    def setUp(self):
        self.sent = []
        self._get, self._send, self._save = agent.get, agent.send, agent.save
        agent.send = lambda t: self.sent.append(t) or True
        agent.save = lambda st: None
        agent.M = Metrics()
        agent.describe_metrics()

    def tearDown(self):
        agent.get, agent.send, agent.save = self._get, self._send, self._save

    def fake_api(self, height, blocks):
        status = {"height": height, "fikirler": 2, "utxos": 40, "mempool": 1, "peers": 2}

        blocks.setdefault(0, block(0))  # genesis kimliği (ağ sıfırlama denetimi)

        def get(path):
            if path == "/chain/status":
                return status
            if path == "/anchors":
                return []
            return blocks[int(path.rsplit("/", 1)[1])]
        agent.get = get

    def test_genesis_404_uses_block1_prev(self):
        import urllib.error
        def get(path):
            if path == "/blocks/0":
                raise urllib.error.HTTPError(path, 404, "yok", {}, None)
            if path == "/blocks/1":
                return {"height": 1, "id": "b1", "prev": "g0"}
            raise AssertionError(path)
        agent.get = get
        self.assertEqual(agent.genesis_id(), "g0")

    def test_new_block_updates_metrics_and_notifies(self):
        blocks = {3: block(3, COINBASE), 4: block(4, COINBASE,
                  {"coinbase": False, "outputs": [out(USER, record=1, mode="public", fikir_id=FID)]})}
        self.fake_api(4, blocks)
        st = {"genesis": "id0", "height": 3, "last_change": 0, "owners": [FOUNDER]}
        agent.step(st)
        self.assertEqual(st["height"], 4)
        self.assertEqual(len(self.sent), 1)
        text = agent.M.render()
        for expect in ('fikrimdir_chain_height 4', 'fikrimdir_fikir_count 2', 'fikrimdir_api_up 1',
                       'fikrimdir_events_total{kind="new_fikir"} 1', 'fikrimdir_events_total{kind="transfer"} 0',
                       'fikrimdir_known_addresses 2', 'fikrimdir_chain_stalled 0'):
            self.assertIn(expect, text)

    def test_reorg_same_height_detected_and_rescanned(self):
        old = {h: block(h, COINBASE) for h in (3, 4, 5)}
        self.fake_api(5, old)
        st = {"genesis": "id0", "height": 3, "last_change": 0, "owners": [FOUNDER]}
        agent.step(st)
        self.assertEqual(st["height"], 5)
        self.sent.clear()
        new = dict(old)
        new[4] = {**block(4, COINBASE), "id": "yeni4"}   # 4 ve 5 değişti, yükseklik aynı
        new[5] = {**block(5, COINBASE), "id": "yeni5"}
        self.fake_api(5, new)
        agent.step(st)
        self.assertTrue(any("YENİDEN DÜZENLENDİ" in t and "2 blok" in t for t in self.sent))
        self.assertEqual(st["height"], 5)                 # yeni dal yeniden tarandı
        self.assertEqual(st["ids"]["4"], "yeni4")
        text = agent.M.render()
        self.assertIn("fikrimdir_reorgs_total 1", text)
        self.assertIn("fikrimdir_reorg_last_depth 2", text)

    def test_no_reorg_when_chain_is_stable(self):
        blocks = {h: block(h, COINBASE) for h in (3, 4)}
        self.fake_api(4, blocks)
        st = {"genesis": "id0", "height": 3, "last_change": 0, "owners": [FOUNDER]}
        agent.step(st)
        self.sent.clear()
        agent.step(st)
        self.assertEqual(self.sent, [])
        self.assertIn("fikrimdir_reorgs_total 0", agent.M.render())

    def test_api_down_sets_gauge(self):
        def boom(path):
            raise OSError("kapali")
        agent.get = boom
        st = {"genesis": "id0", "height": 3, "last_change": 0, "owners": []}
        agent.step(st)
        self.assertIn("fikrimdir_api_up 0", agent.M.render())


class HealthTest(unittest.TestCase):
    """Erken uyarılar: tek seferlik bildirim, düzelince haber (ağ ve Telegram yok)."""

    def setUp(self):
        self.sent = []
        self._send = agent.send
        agent.send = lambda t: self.sent.append(t) or True
        agent.M = Metrics()
        agent.describe_metrics()

    def tearDown(self):
        agent.send = self._send

    def status(self, **kw):
        return {"height": 10, "peers": 5, "mempool": 0, **kw}

    def test_stall_warning_then_recovery_once(self):
        st = {"last_change": 0}
        agent.health(st, self.status(), agent.STALL_WARN + 60)
        agent.health(st, self.status(), agent.STALL_WARN + 120)  # tekrar gönderilmez
        self.assertEqual(len(self.sent), 1)
        self.assertIn("dakikadır gelmedi", self.sent[0])
        agent.health(st, self.status(), 10)  # blok geldi (last_change yenilendi varsayımı)
        st["last_change"] = 5
        agent.health(st, self.status(), 10)
        self.assertEqual(len(self.sent), 2)
        self.assertIn("yeniden geliyor", self.sent[1])

    def test_stall_warning_silent_when_critical_alarm_owns_it(self):
        st = {"last_change": 0}
        agent.health(st, self.status(), agent.STALL + 1)
        self.assertEqual(self.sent, [])  # 3 saat üstü: kritik alarm ayrı yolda

    def test_peers_low_needs_ten_consecutive(self):
        st = {"last_change": 0}
        for _ in range(9):
            agent.health(st, self.status(peers=1), 100)
        self.assertEqual(self.sent, [])
        agent.health(st, self.status(peers=1), 100)
        self.assertIn("yalnız 1 eşe", self.sent[0])
        agent.health(st, self.status(peers=4), 100)
        self.assertIn("normale döndü", self.sent[1])

    def test_mempool_stuck(self):
        st = {"last_change": 1000}
        agent.health(st, self.status(mempool=2), 1000)
        agent.health(st, self.status(mempool=2), 1000 + agent.MEMPOOL_WAIT - 1)
        self.assertEqual(self.sent, [])
        agent.health(st, self.status(mempool=2), 1000 + agent.MEMPOOL_WAIT + 1)
        self.assertIn("mempool'da", self.sent[0])
        st["last_change"] = 4900  # blok geldi
        agent.health(st, self.status(mempool=0), 5000)
        self.assertIn("bloğa girdi", self.sent[1])

    def test_anchor_and_site(self):
        st = {"last_change": 0}
        agent.health(st, self.status(), 100, {"anchor_age": agent.ANCHOR_WAIT + 1, "site_ok": True})
        self.assertIn("çıpası", self.sent[0])
        agent.health(st, self.status(), 100, {"anchor_age": 0, "site_ok": False})  # ilk hata: henüz bildirme
        self.assertEqual(len(self.sent), 2)  # yalnız çıpa düzeldi
        agent.health(st, self.status(), 100, {"anchor_age": 0, "site_ok": False})
        self.assertIn("açılmıyor", self.sent[-1])
        text = agent.M.render()
        self.assertIn("fikrimdir_site_up 0", text)

    def test_cert_expiry(self):
        st = {"last_change": 0}
        ex = {"anchor_age": 0, "site_ok": True, "site_cert_days": 40, "mail_cert_days": 5}
        agent.health(st, self.status(), 100, ex)
        self.assertEqual(len(self.sent), 1)
        self.assertIn("posta", self.sent[0])
        agent.health(st, self.status(), 100, ex)  # tekrar bildirme
        self.assertEqual(len(self.sent), 1)
        ex["mail_cert_days"] = 80
        agent.health(st, self.status(), 100, ex)
        self.assertIn("yenilendi", self.sent[-1])
        self.assertIn("fikrimdir_mail_cert_days 80", agent.M.render())

    def test_backup_stale(self):
        st = {"last_change": 0}
        ex = {"anchor_age": 0, "site_ok": True, "backup_age": agent.BACKUP_WAIT + 1}
        agent.health(st, self.status(), 100, ex)
        self.assertIn("yedek", self.sent[0])
        ex["backup_age"] = 3600
        agent.health(st, self.status(), 100, ex)
        self.assertIn("yeniden", self.sent[-1])
        ex["backup_age"] = None  # henüz işaret yok: alarm yok
        agent.health(st, self.status(), 100, ex)
        self.assertEqual(len(self.sent), 2)

    def test_free_busy(self):
        st = {"last_change": 0}
        s = self.status()
        s["free_bits_extra"] = 3
        agent.health(st, s, 100)
        self.assertIn("+3 bit", self.sent[0])
        s["free_bits_extra"] = 0
        agent.health(st, s, 100)
        self.assertIn("normale", self.sent[-1])
        self.assertIn("fikrimdir_free_bits_extra 0", agent.M.render())

    def test_oldest_pending_anchor(self):
        a = [{"status": "confirmed", "created_at": 1}, {"status": "pending", "created_at": 900}, {"status": "pending", "created_at": 950}]
        self.assertEqual(agent.oldest_pending_anchor(a, 1000), 100)
        self.assertEqual(agent.oldest_pending_anchor([], 1000), 0)

    def test_miner_concentration_alert_and_hysteresis(self):
        # Pencere dolmadan (60 blok altı) alarm yok ama metrik güncellenir
        st = {"last_change": 0, "miners": {str(i): FOUNDER for i in range(1, 31)}}
        agent.check_miners(st)
        self.assertEqual(self.sent, [])
        self.assertIn("fikrimdir_top_miner_share 1.0", agent.M.render())
        self.assertIn("fikrimdir_distinct_miners 1", agent.M.render())

        # 60 blokta %75 (45/60) -> uyarı gönderilir
        st["miners"] = {str(i): (FOUNDER if i <= 45 else USER) for i in range(1, 61)}
        agent.check_miners(st)
        self.assertEqual(len(self.sent), 1)
        self.assertIn("Madenci yoğunlaşması", self.sent[0])
        self.assertIn("%75", self.sent[0])
        # Tekrar gönderilmez
        agent.check_miners(st)
        self.assertEqual(len(self.sent), 1)

        # %70 (42/60) -> histerezis aralığında (65-75), henüz düzeldi demez
        st["miners"] = {str(i): (FOUNDER if i <= 42 else USER) for i in range(1, 61)}
        agent.check_miners(st)
        self.assertEqual(len(self.sent), 1)

        # %60 (36/60) -> < %65, düzeldi mesajı gider
        st["miners"] = {str(i): (FOUNDER if i <= 36 else (USER if i <= 50 else OTHER)) for i in range(1, 61)}
        agent.check_miners(st)
        self.assertEqual(len(self.sent), 2)
        self.assertIn("dengelendi", self.sent[1])
        self.assertIn("fikrimdir_distinct_miners 3", agent.M.render())


if __name__ == "__main__":
    unittest.main()

from tests.conftest import ADDR, H


async def test_status_ve_okumalar_gecer(client, gateway):
    for path in ("/status", f"/owner/{ADDR}", f"/owner/{H}", f"/fikir/{H}", f"/content/{H}"):
        r = await client.get("/api/rpc" + path)
        assert r.status_code == 200 and r.json() == {"ok": True}
        assert r.headers["cache-control"] == "no-store"
    paths = ["/status", f"/owner/{ADDR}", f"/owner/{H}", f"/fikir/{H}", f"/content/{H}"]
    assert [p for _, p, _ in gateway.relayed] == paths


async def test_gecersiz_girdi_dugume_gitmez(client, gateway):
    for path in ("/owner/xyz", "/fikir/zz", f"/content/{H[:-2]}", "/owner/..%2Fmempool"):
        r = await client.get("/api/rpc" + path)
        assert r.status_code in (400, 404)
    assert gateway.relayed == []


async def test_izin_disi_uc_yok(client):
    for path in ("/blocks", "/mempool", "/block/1", "/proof/x"):
        assert (await client.get("/api/rpc" + path)).status_code == 404


async def test_tx_gonder(client, gateway):
    r = await client.post("/api/rpc/tx", content=b"\x04\x02raw")
    assert r.status_code == 200
    assert gateway.relayed[-1] == ("POST", "/tx", b"\x04\x02raw")


async def test_tx_bos_ve_buyuk_reddedilir(client, gateway, make_client):
    assert (await client.post("/api/rpc/tx", content=b"")).status_code == 400
    small = make_client(max_tx_bytes=10)
    assert (await small.post("/api/rpc/tx", content=b"x" * 11)).status_code == 400
    assert gateway.relayed == []


async def test_medya_ikili_gecer(client, gateway):
    r = await client.get(f"/api/rpc/media/{H}/image")
    assert r.status_code == 200 and r.headers["content-type"] == "application/octet-stream"
    assert gateway.relayed[-1] == ("GET", f"/media/{H}/image", None)
    assert (await client.get(f"/api/rpc/media/{H}/video")).status_code == 400
    assert (await client.get("/api/rpc/media/zz/image")).status_code == 400


async def test_tx_reddi_aynen_iletilir(client):
    r = await client.post("/api/rpc/tx", content=b"dead")
    assert r.status_code == 422 and r.json()["error"] == "girdi harcanmis"


async def test_kanit_ucu_yonlendirir(client, gateway, monkeypatch):
    import json

    async def relay(method, path, body=None):
        gateway.relayed.append((method, path, body))
        return 200, json.dumps({"format": "fkm-proof-1", "headers": ["00" * 92]}).encode()

    monkeypatch.setattr(gateway, "relay", relay)
    r = await client.get(f"/api/v1/fikirler/{H}/proof?height=3")
    assert r.status_code == 200 and r.json()["format"] == "fkm-bundle-1" and r.json()["anchor"] is None
    assert (await client.get("/api/v1/fikirler/zz/proof")).status_code in (400, 404)
    assert (await client.get(f"/api/v1/fikirler/{H}/proof?height=-1")).status_code == 422

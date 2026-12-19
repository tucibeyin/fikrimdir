from tests.conftest import ADDR, WEBP, H


async def test_health_is_independent_of_chain(client, gateway):
    gateway.available = False
    assert (await client.get("/api/health")).json() == {"status": "ok"}
    assert (await client.get("/api/ready")).status_code == 503
    gateway.available = True
    assert (await client.get("/api/ready")).status_code == 200


async def test_status_and_address(client):
    assert (await client.get("/api/v1/chain/status")).json()["height"] == 5
    r = await client.get(f"/api/v1/addresses/{ADDR}")
    assert r.status_code == 200 and r.json()["balance"] == 7
    assert (await client.get("/api/v1/addresses/nope")).status_code == 400


async def test_idea_and_content(client):
    r = await client.get(f"/api/v1/ideas/{H}")
    assert r.json()["owner"] == "cd" * 32 and r.json()["output"]["idea"]["mode"] == "public"
    c = (await client.get(f"/api/v1/ideas/{H}/content")).json()
    assert c["has_image"] and c["content"] == b"icerik".hex()
    assert (await client.get("/api/v1/ideas/" + "00" * 32)).status_code == 404
    assert (await client.get("/api/v1/ideas/xyz")).status_code == 400


async def test_image_served_with_safe_headers(client):
    r = await client.get(f"/api/v1/ideas/{H}/image")
    assert r.status_code == 200 and r.content == WEBP and r.headers["content-type"] == "image/webp"
    assert r.headers["x-content-type-options"] == "nosniff"


async def test_private_unrevealed_image_not_served(client, gateway):
    gateway.payload = gateway.payload.model_copy(update={"mode": "private"})
    assert (await client.get(f"/api/v1/ideas/{H}/image")).status_code == 400


async def test_image_unknown_format_or_missing(client, gateway):
    gateway.payload = gateway.payload.model_copy(update={"image": b"<svg onload=x>"})
    assert (await client.get(f"/api/v1/ideas/{H}/image")).status_code == 404
    gateway.payload = gateway.payload.model_copy(update={"image": b""})
    assert (await client.get(f"/api/v1/ideas/{H}/image")).status_code == 404


async def test_submit_transaction(client, gateway):
    r = await client.post("/api/v1/transactions", json={"raw_hex": "abcd"})
    assert r.status_code == 202 and r.json() == {"txid": H} and gateway.submitted == ["abcd"]
    assert (await client.post("/api/v1/transactions", json={"raw_hex": "dead"})).status_code == 422
    assert (await client.post("/api/v1/transactions", json={"raw_hex": "zz"})).status_code == 400
    assert (await client.post("/api/v1/transactions", json={})).status_code == 422


async def test_write_rate_limit(make_client):
    c = make_client(rate_write_burst=2, rate_write_per_s=0.001)
    codes = [(await c.post("/api/v1/transactions", json={"raw_hex": "abcd"})).status_code for _ in range(3)]
    assert codes == [202, 202, 429]


async def test_read_rate_limit(make_client):
    c = make_client(rate_read_burst=1, rate_read_per_s=0.001)
    assert (await c.get("/api/v1/mempool")).status_code == 200
    assert (await c.get("/api/v1/mempool")).status_code == 429


async def test_docs_disabled_in_production(make_client):
    assert (await make_client(environment="production").get("/api/docs")).status_code == 404


OPUS = b"OggS" + bytes(24) + b"OpusHead"


async def test_audio_served_with_safe_headers(client, gateway):
    gateway.payload = gateway.payload.model_copy(update={"audio": OPUS})
    r = await client.get(f"/api/v1/ideas/{H}/audio")
    assert r.status_code == 200 and r.content == OPUS and r.headers["content-type"] == "audio/ogg"
    assert r.headers["x-content-type-options"] == "nosniff"
    assert r.headers["content-security-policy"] == "default-src 'none'"
    c = (await client.get(f"/api/v1/ideas/{H}/content")).json()
    assert c["has_audio"] and c["audio_bytes"] == len(OPUS) and "audio" not in c


async def test_audio_wav_private_and_unknown(client, gateway):
    wav = b"RIFF\x04\x00\x00\x00WAVEfmt "
    gateway.payload = gateway.payload.model_copy(update={"audio": wav})
    assert (await client.get(f"/api/v1/ideas/{H}/audio")).headers["content-type"] == "audio/wav"
    gateway.payload = gateway.payload.model_copy(update={"mode": "private"})
    assert (await client.get(f"/api/v1/ideas/{H}/audio")).status_code == 400
    gateway.payload = gateway.payload.model_copy(update={"mode": "public", "audio": b"ID3\x03mp3"})
    assert (await client.get(f"/api/v1/ideas/{H}/audio")).status_code == 404
    gateway.payload = gateway.payload.model_copy(update={"audio": b""})
    assert (await client.get(f"/api/v1/ideas/{H}/audio")).status_code == 404


async def test_video_clip_served_from_visual_field(client, gateway):
    webm = b"\x1a\x45\xdf\xa3" + bytes(20) + b"webm" + bytes(20)
    gateway.payload = gateway.payload.model_copy(update={"image": webm})
    r = await client.get(f"/api/v1/ideas/{H}/image")
    assert r.status_code == 200 and r.headers["content-type"] == "video/webm" and r.content == webm
    mkv = b"\x1a\x45\xdf\xa3" + bytes(80)  # Matroska, webm değil
    gateway.payload = gateway.payload.model_copy(update={"image": mkv})
    assert (await client.get(f"/api/v1/ideas/{H}/image")).status_code == 404
    gif = b"GIF89a" + bytes(10)
    gateway.payload = gateway.payload.model_copy(update={"image": gif})
    assert (await client.get(f"/api/v1/ideas/{H}/image")).headers["content-type"] == "image/gif"

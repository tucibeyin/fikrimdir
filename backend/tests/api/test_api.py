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


async def test_fikir_and_content(client):
    r = await client.get(f"/api/v1/fikirler/{H}")
    assert r.json()["owner"] == "cd" * 32 and r.json()["output"]["fikir"]["mode"] == "public"
    c = (await client.get(f"/api/v1/fikirler/{H}/content")).json()
    assert c["has_image"] and c["content"] == b"icerik".hex()
    assert (await client.get("/api/v1/fikirler/" + "00" * 32)).status_code == 404
    assert (await client.get("/api/v1/fikirler/xyz")).status_code == 400


async def test_image_served_with_safe_headers(client):
    r = await client.get(f"/api/v1/fikirler/{H}/image")
    assert r.status_code == 200 and r.content == WEBP and r.headers["content-type"] == "image/webp"
    assert r.headers["x-content-type-options"] == "nosniff"


async def test_private_unrevealed_image_not_served(client, gateway):
    gateway.payload = gateway.payload.model_copy(update={"mode": "private"})
    assert (await client.get(f"/api/v1/fikirler/{H}/image")).status_code == 400


async def test_image_unknown_format_or_missing(client, gateway):
    gateway.image = b"<svg onload=x>"
    assert (await client.get(f"/api/v1/fikirler/{H}/image")).status_code == 404
    gateway.image = b""
    assert (await client.get(f"/api/v1/fikirler/{H}/image")).status_code == 404


async def test_submit_transaction(client, gateway):
    r = await client.post("/api/v1/transactions", content=b"\x04abcd")
    assert r.status_code == 202 and r.json() == {"txid": H} and gateway.submitted == [b"\x04abcd"]
    assert (await client.post("/api/v1/transactions", content=b"dead")).status_code == 422
    assert (await client.post("/api/v1/transactions", content=b"")).status_code == 400


async def test_write_rate_limit(make_client):
    c = make_client(rate_write_burst=2, rate_write_per_s=0.001)
    codes = [(await c.post("/api/v1/transactions", content=b"abcd")).status_code for _ in range(3)]
    assert codes == [202, 202, 429]


async def test_read_rate_limit(make_client):
    c = make_client(rate_read_burst=1, rate_read_per_s=0.001)
    assert (await c.get("/api/v1/mempool")).status_code == 200
    assert (await c.get("/api/v1/mempool")).status_code == 429


async def test_docs_disabled_in_production(make_client):
    assert (await make_client(environment="production").get("/api/docs")).status_code == 404


OPUS = b"OggS" + bytes(24) + b"OpusHead"


async def test_audio_served_with_safe_headers(client, gateway):
    gateway.audio = OPUS
    r = await client.get(f"/api/v1/fikirler/{H}/audio")
    assert r.status_code == 200 and r.content == OPUS and r.headers["content-type"] == "audio/ogg"
    assert r.headers["x-content-type-options"] == "nosniff"
    assert r.headers["content-security-policy"] == "default-src 'none'; media-src 'self'; img-src 'self'"
    c = (await client.get(f"/api/v1/fikirler/{H}/content")).json()
    assert c["has_audio"] and c["audio_bytes"] == len(OPUS) and "audio" not in c


async def test_audio_wav_private_and_unknown(client, gateway):
    wav = b"RIFF\x04\x00\x00\x00WAVEfmt "
    gateway.audio = wav
    assert (await client.get(f"/api/v1/fikirler/{H}/audio")).headers["content-type"] == "audio/wav"
    gateway.payload = gateway.payload.model_copy(update={"mode": "private"})
    assert (await client.get(f"/api/v1/fikirler/{H}/audio")).status_code == 400
    gateway.payload = gateway.payload.model_copy(update={"mode": "public"})
    gateway.audio = b"ID3\x03mp3"
    assert (await client.get(f"/api/v1/fikirler/{H}/audio")).status_code == 404
    gateway.audio = b""
    assert (await client.get(f"/api/v1/fikirler/{H}/audio")).status_code == 404


async def test_video_clip_served_from_visual_field(client, gateway):
    webm = b"\x1a\x45\xdf\xa3" + bytes(20) + b"webm" + bytes(20)
    gateway.image = webm
    r = await client.get(f"/api/v1/fikirler/{H}/image")
    assert r.status_code == 200 and r.headers["content-type"] == "video/webm" and r.content == webm
    mkv = b"\x1a\x45\xdf\xa3" + bytes(80)  # Matroska, webm değil
    gateway.image = mkv
    assert (await client.get(f"/api/v1/fikirler/{H}/image")).status_code == 404
    gif = b"GIF89a" + bytes(10)
    gateway.image = gif
    assert (await client.get(f"/api/v1/fikirler/{H}/image")).headers["content-type"] == "image/gif"


async def test_public_text_served_as_plain_text(client, gateway):
    r = await client.get(f"/api/v1/fikirler/{H}/text")
    assert r.status_code == 200 and r.content == b"icerik"
    assert r.headers["content-type"].startswith("text/plain")
    assert r.headers["x-content-type-options"] == "nosniff"


async def test_private_text_not_served(client, gateway):
    gateway.payload = gateway.payload.model_copy(update={"mode": "private"})
    r = await client.get(f"/api/v1/fikirler/{H}/text")
    assert r.status_code == 400


async def test_checkpoints_endpoint(make_client, tmp_path):
    f = tmp_path / "ck.txt"
    f.write_text("# x\n144 " + "ab" * 32 + "\n")
    r = await make_client(checkpoint_file=str(f)).get("/api/v1/anchors/checkpoints")
    assert r.status_code == 200 and r.headers["content-type"].startswith("text/plain")
    assert r.text.splitlines()[-1] == "144 " + "ab" * 32
    r = await make_client(checkpoint_file=str(tmp_path / "yok.txt")).get("/api/v1/anchors/checkpoints")
    assert r.status_code == 200 and r.text == ""


# --- /zincir: betiksiz zincir özeti (botlar ve LLM'ler için) ---


async def test_chain_summary_html_uses_shell(make_client, tmp_path):
    shell = tmp_path / "zincir.shell.html"
    shell.write_text("<html><body><header>ORTAK</header><main><!--sc:summary--></main></body></html>", encoding="utf-8")
    async with make_client(site_shell_path=str(shell), anchor_dir=str(tmp_path / "a")) as c:
        r = await c.get("/zincir")
    assert r.status_code == 200
    assert r.headers["content-type"].startswith("text/html")
    assert r.headers["vary"] == "Accept"
    body = r.text
    assert "ORTAK" in body and "<!--sc:summary-->" not in body
    assert "Zincir yüksekliği: <strong>5</strong>" in body
    assert "50,00 TELIF" in body  # 5_000_000_000 tane
    assert body.count("<tr><td>") >= 6  # yükseklik 5..0


async def test_chain_summary_markdown_negotiation(make_client, tmp_path):
    async with make_client(anchor_dir=str(tmp_path / "a"), site_shell_path=str(tmp_path / "yok.html")) as c:
        r = await c.get("/zincir", headers={"Accept": "text/markdown"})
    assert r.status_code == 200
    assert r.headers["content-type"].startswith("text/markdown")
    assert "# fikrimdir zinciri: canlı özet" in r.text
    assert "| 5 | `" in r.text and "Henüz çıpa yok" in r.text


async def test_chain_summary_chain_down_is_503(gateway, make_client, tmp_path):
    gateway.available = False
    async with make_client(anchor_dir=str(tmp_path / "a")) as c:
        r = await c.get("/zincir")
    assert r.status_code == 503


async def test_chain_summary_localized_routes(make_client, tmp_path):
    async with make_client(anchor_dir=str(tmp_path / "a"), site_shell_path=str(tmp_path / "yok.html")) as c:
        en = await c.get("/en/zincir")
        md = await c.get("/ru/zincir", headers={"Accept": "text/markdown"})
        zh = await c.get("/zh/zincir")
        bad = await c.get("/fr/zincir")
    assert en.status_code == 200 and "Chain height: <strong>5</strong>" in en.text and "50.00 TELIF" in en.text
    assert md.status_code == 200 and "Высота цепочки" in md.text and "50,00 TELIF" in md.text
    assert zh.status_code == 200 and "区块高度: <strong>5</strong>" in zh.text and "50.00 TELIF" in zh.text
    assert bad.status_code in (404, 422)


def test_summary_i18n_keys_match():
    from app.api.summary_i18n import LANGS, STR

    for lang in LANGS:
        assert set(STR[lang]) == set(STR["tr"]), lang


async def test_backup_age(make_client, tmp_path):
    f = tmp_path / "backup-ok"
    c = make_client(backup_ok_file=str(f))
    assert (await c.get("/api/backup")).json() == {"tier2_age_seconds": None}
    f.write_text("")
    age = (await c.get("/api/backup")).json()["tier2_age_seconds"]
    assert 0 <= age < 5

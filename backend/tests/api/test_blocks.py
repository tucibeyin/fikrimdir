async def test_block_by_height(client):
    r = await client.get("/api/v1/blocks/3")
    assert r.status_code == 200 and r.json()["height"] == 3 and r.json()["txs"][0]["coinbase"] is True
    assert (await client.get("/api/v1/blocks/99")).status_code == 404
    assert (await client.get("/api/v1/blocks/-1")).status_code == 422
    assert (await client.get("/api/v1/blocks/abc")).status_code == 422


async def test_recent_blocks_newest_first_and_bounded(client):
    r = await client.get("/api/v1/blocks?limit=3")
    assert [b["height"] for b in r.json()] == [5, 4, 3]
    assert len((await client.get("/api/v1/blocks")).json()) == 6  # zincirde 0..5
    assert (await client.get("/api/v1/blocks?limit=21")).status_code == 422

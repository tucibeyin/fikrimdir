import httpx
import pytest

from app.domain.errors import ChainUnavailableError, InvalidInputError, NotFoundError, TransactionRejectedError
from app.infrastructure.fkmd_gateway import FkmdGateway
from tests.conftest import H

FIKIR = {"id": H, "mode": 1, "revealed": False, "content_hash": H, "content_tx": H, "content_out": 0,
        "content_height": 2, "wrapped": "00"}


def gw(handler) -> FkmdGateway:
    return FkmdGateway(httpx.AsyncClient(base_url="http://fkmd", transport=httpx.MockTransport(handler)))


async def test_maps_owner_response():
    def h(req):
        assert req.url.path == "/owner/" + H
        return httpx.Response(200, json={"balance": 9, "outputs": [
            {"tx": H, "idx": 1, "value": 9, "born": 4, "coinbase": False, "fikir": FIKIR}]})

    a = await gw(h).address(H)
    assert a.balance == 9 and a.outputs[0].fikir.mode == "private" and a.outputs[0].fikir.wrapped_key == "00"


async def test_maps_fikir_and_payload():
    def h(req):
        if req.url.path.startswith("/fikir/"):
            return httpx.Response(200, json={"tx": H, "idx": 0, "value": 0, "born": 2, "coinbase": False,
                                             "fikir": FIKIR, "owner": H})
        return httpx.Response(200, json={"mode": 0, "revealed": True, "wrapped": "00", "content_hash": H,
                                         "note": "6e", "content": "6963", "image_bytes": 0,
                                         "audio_bytes": 0, "refs": []})

    g = gw(h)
    assert (await g.fikir(H)).owner == H
    p = await g.fikir_payload(H)
    assert p.mode == "public" and p.content == b"ic" and p.image_bytes == 0 and p.refs == []


@pytest.mark.parametrize("code,exc", [(404, NotFoundError), (400, InvalidInputError),
                                      (422, TransactionRejectedError), (500, ChainUnavailableError)])
async def test_http_errors_map_to_domain(code, exc):
    with pytest.raises(exc):
        await gw(lambda r: httpx.Response(code, json={"error": "x"})).status()


async def test_connection_error_and_bad_json_are_unavailable():
    def boom(req):
        raise httpx.ConnectError("kapalı")

    with pytest.raises(ChainUnavailableError):
        await gw(boom).status()
    with pytest.raises(ChainUnavailableError):
        await gw(lambda r: httpx.Response(200, text="<html>")).status()


async def test_maps_block_summary():
    out = {"value": 5, "owner": H, "record": 1, "fikir_id": H, "mode": 1}
    d = {"height": 2, "id": H, "prev": H, "merkle": H, "time": 9, "bits": 1, "size": 99,
         "txs": [{"txid": H, "coinbase": False, "size": 80, "inputs": 1, "outputs": [out]}]}
    b = await gw(lambda r: httpx.Response(200, json=d)).block(2)
    assert b.txs[0].outputs[0].mode == "private" and b.txs[0].outputs[0].fikir_id == H


async def test_submit_posts_binary_body():
    def h(req):
        assert req.method == "POST" and req.content == b"\x04abcd"
        assert req.headers["content-type"] == "application/octet-stream"
        return httpx.Response(200, json={"txid": H})

    assert (await gw(h).submit_tx(b"\x04abcd")).txid == H

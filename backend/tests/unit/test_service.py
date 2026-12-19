import pytest

from app.domain.errors import InvalidInputError
from app.services.chain_service import ChainService
from tests.conftest import ADDR, H


@pytest.fixture
def svc(gateway):
    return ChainService(gateway, max_tx_bytes=50)


@pytest.mark.parametrize("bad", ["", "xyz", "fkm1", H.upper(), "g" * 64])
async def test_address_rejects_bad_input(svc, bad):
    with pytest.raises(InvalidInputError):
        await svc.address(bad)


async def test_address_accepts_bech32_and_hex(svc):
    assert (await svc.address(ADDR)).balance == 7
    assert (await svc.address(H)).balance == 7


@pytest.mark.parametrize("bad", [b"", b"x" * 51])
async def test_submit_rejects_empty_or_oversized(svc, bad):
    with pytest.raises(InvalidInputError):
        await svc.submit_tx(bad)


async def test_submit_passes_binary_through(svc, gateway):
    await svc.submit_tx(b"\x04\x01abc")
    assert gateway.submitted == [b"\x04\x01abc"]


async def test_content_view_hides_image_bytes(svc):
    c = await svc.fikir_content(H)
    assert c.has_image and c.image_bytes > 0 and c.note == b"not".hex()

from app.api.ratelimit import TokenBuckets


def test_burst_then_blocked_then_refill():
    b = TokenBuckets(rate_per_s=1.0, burst=2)
    assert b.allow("ip", now=0.0) and b.allow("ip", now=0.0)
    assert not b.allow("ip", now=0.0)
    assert b.allow("ip", now=1.1)


def test_keys_are_independent_and_bounded():
    b = TokenBuckets(rate_per_s=1.0, burst=1, max_keys=2)
    assert b.allow("a", now=0) and b.allow("b", now=0) and b.allow("c", now=0)
    assert len(b._b) == 2  # en eski anahtar atıldı

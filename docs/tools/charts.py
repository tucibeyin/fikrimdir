"""Whitepaper grafikleri: bağımlılıksız, elle üretilen SVG (sayfaya gömülür; renkler doc.css değişkenlerinden gelir).

Her grafik fonksiyonu (svg, açıklama) döner. Sayılar protokol sabitlerinden hesaplanır; belgedeki formüllerle birebir aynıdır.
"""
from __future__ import annotations

import math

W, H = 680, 340
ML, MR, MT, MB = 64, 18, 18, 48
BLOCKS_PER_YEAR = 52_560
HALVING = 210_000
UNIT = 10**8


def telif_reward(h: int) -> float:
    """Telif blok ödülü (TELIF): ⌊S0/2^k⌋ ama en az 100."""
    k = h // HALVING
    return max(47_500 / (2 ** k) if k < 63 else 0, 100.0)


def patent_reward(h: int) -> float:
    k = h // HALVING
    return max(4_750 / (2 ** k) if k < 63 else 0, 10.0)


def _fmt(v: float) -> str:
    a = abs(v)
    if a >= 1e9:
        s = f"{v / 1e9:g} mlr"
    elif a >= 1e6:
        s = f"{v / 1e6:g} mn"
    elif a >= 1e3:
        s = f"{v / 1e3:g} bin"
    else:
        s = f"{v:g}"
    return s


def _nice_ticks(lo: float, hi: float, n: int = 5) -> list[float]:
    span = hi - lo
    if span <= 0:
        return [lo]
    raw = span / n
    mag = 10 ** math.floor(math.log10(raw))
    for m in (1, 2, 2.5, 5, 10):
        step = m * mag
        if span / step <= n + 1:
            break
    t = math.ceil(lo / step) * step
    out = []
    while t <= hi + 1e-9:
        out.append(round(t, 10))
        t += step
    return out


class Chart:
    def __init__(self, title: str, xlabel: str, ylabel: str, xr: tuple[float, float], yr: tuple[float, float],
                 ylog: bool = False, xfmt=None, yfmt=None):
        self.title, self.xlabel, self.ylabel = title, xlabel, ylabel
        self.x0, self.x1 = xr
        self.y0, self.y1 = yr
        self.ylog = ylog
        self.xfmt = xfmt or _fmt
        self.yfmt = yfmt or _fmt
        self.parts: list[str] = []
        self.legend: list[tuple[str, str, str]] = []
        self.legend_pos = "tl"  # tl: sol üst, bl: sol alt

    def X(self, x: float) -> float:
        return ML + (x - self.x0) / (self.x1 - self.x0) * (W - ML - MR)

    def Y(self, y: float) -> float:
        if self.ylog:
            y = max(y, self.y0)
            f = (math.log10(y) - math.log10(self.y0)) / (math.log10(self.y1) - math.log10(self.y0))
        else:
            f = (y - self.y0) / (self.y1 - self.y0)
        return H - MB - f * (H - MT - MB)

    def line(self, pts, cls: str, label: str, dash: bool = False, step: bool = False) -> None:
        coords = []
        prev = None
        for x, y in pts:
            if step and prev is not None:
                coords.append(f"{self.X(x):.1f},{self.Y(prev):.1f}")
            coords.append(f"{self.X(x):.1f},{self.Y(y):.1f}")
            prev = y
        d = " ".join(coords)
        extra = ' stroke-dasharray="6 4"' if dash else ""
        self.parts.append(f'<polyline class="s {cls}" fill="none" points="{d}"{extra}/>')
        self.legend.append((cls, label, "dash" if dash else "solid"))

    def vmark(self, x: float, label: str) -> None:
        self.parts.append(f'<line class="mk" x1="{self.X(x):.1f}" x2="{self.X(x):.1f}" y1="{MT}" y2="{H - MB}"/>'
                          f'<text class="lb" x="{self.X(x) + 4:.1f}" y="{MT + 12}">{label}</text>')

    def hmark(self, y: float, label: str) -> None:
        self.parts.append(f'<line class="mk" x1="{ML}" x2="{W - MR}" y1="{self.Y(y):.1f}" y2="{self.Y(y):.1f}"/>'
                          f'<text class="lb" x="{W - MR - 4}" y="{self.Y(y) - 4:.1f}" text-anchor="end">{label}</text>')

    def svg(self) -> str:
        g: list[str] = []
        for t in _nice_ticks(self.x0, self.x1, 6):
            x = self.X(t)
            g.append(f'<line class="gr" x1="{x:.1f}" x2="{x:.1f}" y1="{MT}" y2="{H - MB}"/>'
                     f'<text class="tk" x="{x:.1f}" y="{H - MB + 16}" text-anchor="middle">{self.xfmt(t)}</text>')
        if self.ylog:
            e0, e1 = math.ceil(math.log10(self.y0)), math.floor(math.log10(self.y1))
            yt = [10.0 ** e for e in range(e0, e1 + 1)]
        else:
            yt = _nice_ticks(self.y0, self.y1, 5)
        for t in yt:
            y = self.Y(t)
            g.append(f'<line class="gr" x1="{ML}" x2="{W - MR}" y1="{y:.1f}" y2="{y:.1f}"/>'
                     f'<text class="tk" x="{ML - 6}" y="{y + 4:.1f}" text-anchor="end">{self.yfmt(t)}</text>')
        g.append(f'<line class="ax" x1="{ML}" x2="{W - MR}" y1="{H - MB}" y2="{H - MB}"/>'
                 f'<line class="ax" x1="{ML}" x2="{ML}" y1="{MT}" y2="{H - MB}"/>')
        g.append(f'<text class="al" x="{(ML + W - MR) / 2:.0f}" y="{H - 8}" text-anchor="middle">{self.xlabel}</text>')
        g.append(f'<text class="al" transform="translate(14 {(MT + H - MB) / 2:.0f}) rotate(-90)" text-anchor="middle">{self.ylabel}</text>')
        lg = []
        lx, ly = ML + 10, MT + 8
        if self.legend_pos == "bl":
            ly = H - MB - 12 - 16 * (len(self.legend) - 1)
        for i, (cls, label, kind) in enumerate(self.legend):
            y = ly + 16 * i
            dash = ' stroke-dasharray="6 4"' if kind == "dash" else ""
            lg.append(f'<line class="s {cls}" x1="{lx}" x2="{lx + 22}" y1="{y}" y2="{y}"{dash}/>'
                      f'<text class="lg" x="{lx + 28}" y="{y + 4}">{label}</text>')
        return (f'<svg class="chart-svg" viewBox="0 0 {W} {H}" role="img" aria-label="{self.title}" xmlns="http://www.w3.org/2000/svg">'
                f'<title>{self.title}</title>' + "".join(g) + "".join(self.parts) + "".join(lg) + "</svg>")


# --- ortak veri ------------------------------------------------------------------------------------------------------

FOUNDER_T = 1_050_000_000.0
FOUNDER_P = 105_000_000.0


def supply_curve(reward, founder: float, years: int, burn_per_block: float = 0.0):
    """Yıl yıl toplam arz (genesis payı dahil). burn_per_block: blok başına yakılan miktar."""
    pts = []
    s = founder
    h = 0
    for y in range(0, years + 1):
        pts.append((y, s))
        for _ in range(BLOCKS_PER_YEAR):
            s += reward(h) - burn_per_block
            h += 1
    return pts


def _supply_fast(reward, founder: float, years: int, burn_per_block: float = 0.0):
    """Aynısını blok başına döngü yerine dönem dönem toplar (hız için)."""
    pts = []
    s = founder
    h = 0
    for y in range(0, years + 1):
        pts.append((y, s))
        end = h + BLOCKS_PER_YEAR
        while h < end:
            k = h // HALVING
            seg_end = min(end, (k + 1) * HALVING)
            s += (seg_end - h) * (reward(h) - burn_per_block)
            h = seg_end
    return pts


# --- grafikler -------------------------------------------------------------------------------------------------------

def reward_schedule(which: str) -> tuple[str, str]:
    r = telif_reward if which == "telif" else patent_reward
    name = "TELIF" if which == "telif" else "PATENT"
    hi = 47_500 if which == "telif" else 4_750
    lo = 100 if which == "telif" else 10
    c = Chart(f"{name} blok ödülü R(h)", "yıl", f"blok ödülü ({name}, log)", (0, 60), (lo / 2, hi * 2), ylog=True)
    pts = [(h / BLOCKS_PER_YEAR, r(h)) for h in range(0, 60 * BLOCKS_PER_YEAR, 5000)]
    c.line(pts, "c1", f"R(h) = max(⌊S₀/2^⌊h/N⌋⌋, T)", step=True)
    c.hmark(lo, f"kuyruk T = {lo}")
    c.vmark(9 * HALVING / BLOCKS_PER_YEAR, "9. yarılanma ≈ 36 yıl")
    return c.svg(), f"Şekil: {name} blok ödülü. Her 210.000 blokta (≈ 4 yıl) yarılanır, tabana (T) inince sonsuza kadar sabit kalır."


def supply_telif() -> tuple[str, str]:
    c = Chart("TELIF toplam arz S(t)", "yıl", "toplam arz (milyar TELIF)", (0, 100), (0, 22), yfmt=lambda v: f"{v:g}")
    pts = [(y, s / 1e9) for y, s in _supply_fast(telif_reward, FOUNDER_T, 100)]
    c.line(pts, "c1", "S(t) = F₀ + E(t)")
    c.hmark(FOUNDER_T / 1e9, "kurucu payı F₀")
    c.vmark(36, "kuyruk başlar")
    return c.svg(), "Şekil: TELIF toplam arzı. İlk 36 yılda ≈ 19,9 milyar blok ödülüyle çıkar; sonra arz doğrusal ve çok yavaş büyür, sabit bir tavan yoktur."


def inflation_telif() -> tuple[str, str]:
    c = Chart("TELIF yıllık enflasyon ι(t)", "yıl", "yıllık arz artışı (% , log)", (0, 100), (0.01, 100), ylog=True,
              yfmt=lambda v: f"%{v:g}")
    s = _supply_fast(telif_reward, FOUNDER_T, 100)
    pts = [(s[i][0] + 0.5, (s[i + 1][1] - s[i][1]) / s[i][1] * 100) for i in range(1, 100)]
    c.line(pts, "c1", "ι(t) = ΔS / S")
    return c.svg(), "Şekil: TELIF'in yıllık enflasyonu. Yarılanmalarla hızla düşer; kuyruk ödülü döneminde her yıl %0,03'ten başlayıp sıfıra yaklaşır."


def patent_net_tail() -> tuple[str, str]:
    """Kuyruk döneminde (ödül 10/blok) yıllık net PATENT arz değişimi, günlük buluş sayısına göre."""
    c = Chart("Kuyruk döneminde yıllık net PATENT değişimi", "günlük buluş sayısı (her biri 1 PATENT yakar)", "yıllık net arz değişimi (milyon PATENT)",
              (0, 12000), (-4, 1), yfmt=lambda v: f"{v:g}")
    pts = [(f, BLOCKS_PER_YEAR * (10 - f / 144.0) / 1e6) for f in range(0, 12001, 200)]
    c.legend_pos = "bl"
    c.line(pts, "c1", "ΔS/yıl = 52.560·(R_P − f/144)")
    c.hmark(0, "net değişim 0")
    c.vmark(1440, "denge: 1.440/gün")
    c.vmark(9300, "dünya ölçeği ≈ 9.300/gün")
    return c.svg(), "Şekil: PATENT'in kuyruk dönemindeki net arz değişimi. Günde 1.440'tan fazla buluş yazılırsa yakım ihracı aşar ve arz küçülür (dünya patent başvuru hızında yılda ≈ 2,9 milyon, arzın ≈ %0,14'ü)."


def patent_vs_telif_ratio() -> tuple[str, str]:
    c = Chart("Blok başına çıkan PATENT / TELIF oranı", "yıl", "oran", (0, 60), (0, 0.2), yfmt=lambda v: f"{v:g}")
    pts = [(h / BLOCKS_PER_YEAR, patent_reward(h) / telif_reward(h)) for h in range(0, 60 * BLOCKS_PER_YEAR, 5000)]
    c.line(pts, "c1", "R_P(h) / R_T(h)", step=True)
    return c.svg(), "Şekil: patent ödülü hep telifin onda biridir (4.750/47.500 ve 10/100); oran yarılanmalarda ve kuyrukta sabit kalır."


def breakeven_patent() -> tuple[str, str]:
    c = Chart("Yakımın ihracı geçtiği başvuru hızı", "yıl", "blok başına buluş (log)", (0, 60), (5, 6000), ylog=True,
              yfmt=lambda v: f"{v:g}")
    pts = [(h / BLOCKS_PER_YEAR, patent_reward(h)) for h in range(0, 60 * BLOCKS_PER_YEAR, 5000)]
    c.legend_pos = "bl"
    c.line(pts, "c1", "f*(h) = R_P(h) / ücret", step=True)
    return c.svg(), "Şekil: net arzı küçülten (deflasyonist) eşik. Bir blokta f*(h)'den çok buluş yazılırsa o blokta yakım ihracı aşar. Kuyruk döneminde eşik yalnızca 10 buluş/blok'tur."


def nakamoto() -> tuple[str, str]:
    c = Chart("Çifte harcama başarı olasılığı P(z, q)", "onay sayısı z", "başarı olasılığı (log)", (0, 30), (1e-8, 1), ylog=True,
              yfmt=lambda v: f"{v:g}")
    classes = ["c1", "c2", "c3", "c4"]
    for cls, q in zip(classes, (0.10, 0.20, 0.30, 0.40)):
        p = 1 - q
        pts = []
        for z in range(0, 31):
            lam = z * q / p
            s = 0.0
            for k in range(0, z + 1):
                pois = math.exp(-lam) * lam ** k / math.factorial(k)
                s += pois * (1 - (q / p) ** (z - k))
            pts.append((z, max(1 - s, 1e-8)))
        c.line(pts, cls, f"q = {q:g}", dash=(cls != "c1"))
    return c.svg(), "Şekil: Nakamoto'nun hesabı (Teorem). Hash gücünün oranı q arttıkça güvenli olmak için gereken onay sayısı z hızla artar."


def asert_step() -> tuple[str, str]:
    """Hesaplama gücü bir anda 4 kat düşer; ASERT ile blok aralığı (saniye) nasıl toparlanır (akışkan yaklaşım)."""
    tau, ideal = 14400.0, 600.0
    c = Chart("ASERT adım tepkisi: hash gücü 4 kat düşerse", "blok (düşüşten sonra)", "ortalama blok süresi (dk)", (0, 160), (0, 45),
              yfmt=lambda v: f"{v:g}")
    pts = []
    L = 0.0  # programın gerisi (sn)
    h_mult = 0.25
    for n in range(0, 161):
        T = 2 ** (L / tau)  # hedefin kolaylık çarpanı
        # blok süresi: iş artık 1/h_mult kat zor, hedef T kat kolay
        bt = ideal * (1 / h_mult) / T
        pts.append((n, bt / 60))
        L += bt - ideal
    c.line(pts, "c1", "Δt(n)")
    c.hmark(10, "hedef 10 dk")
    return c.svg(), "Şekil: ASERT hash gücü bir anda dörtte birine düşünce hedefi her blokta üstel olarak kolaylaştırır; blok süresi yaklaşık bir günde hedefe döner."


def term_clock() -> tuple[str, str]:
    c = Chart("Buluş kaydının süre işareti", "yıl", "kalan süre (yıl)", (0, 24), (0, 21), yfmt=lambda v: f"{v:g}")
    pts = [(x / 4, max(20 - x / 4, 0)) for x in range(0, 24 * 4 + 1)]
    c.line(pts, "c1", "kalan = max(20 − yaş, 0)")
    c.vmark(20, "süre işareti")
    return c.svg(), "Şekil: buluş kaydının süre işareti. 20 yıl (1.051.200 blok) dolunca kayıt gezginde 'süresi doldu' görünür; bu yasal koruma süresi değil, yalnız bir işarettir."


REGISTRY = {
    "telif-reward": lambda: reward_schedule("telif"),
    "patent-reward": lambda: reward_schedule("patent"),
    "telif-supply": supply_telif,
    "telif-inflation": inflation_telif,
    "patent-net": patent_net_tail,
    "patent-ratio": patent_vs_telif_ratio,
    "patent-breakeven": breakeven_patent,
    "nakamoto": nakamoto,
    "asert-step": asert_step,
    "term-clock": term_clock,
}

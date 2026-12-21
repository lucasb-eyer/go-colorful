# /// script
# requires-python = ">=3.10"
# dependencies = ["numpy", "matplotlib"]
# ///
"""Derive the polynomials in linearize_fast and delinearize_fast.

Run with `uv run doc/fast_linear_fit.py`. It prints the coefficients and
writes doc/approx-quality.png.

Each polynomial minimizes the largest absolute error over its segment (a
minimax fit), found with Lawson's algorithm. The segments and degrees keep
the cost of the earlier Taylor expansions. Below the thresholds of the sRGB
transfer function (IEC 61966-2-1), the curve is linear, and the Go code
computes it exactly.
"""

from pathlib import Path

import matplotlib.pyplot as plt
import numpy as np


def linearize(v):
    return np.where(v <= 0.04045, v / 12.92, ((v + 0.055) / 1.055) ** 2.4)


def delinearize(v):
    return np.where(v <= 0.0031308, 12.92 * v, 1.055 * v ** (1 / 2.4) - 0.055)


def minimax(f, lo, hi, deg, iters=3000):
    """Fit a polynomial in (v - c), with c the middle of [lo, hi]."""
    c = (lo + hi) / 2
    v = lo + (hi - lo) * (1 - np.cos(np.linspace(0, np.pi, 20001))) / 2
    A = np.vander(v - c, deg + 1, increasing=True)
    y = f(v)
    w = np.ones_like(v) / len(v)
    for _ in range(iters):
        sw = np.sqrt(w)
        coef = np.linalg.lstsq(A * sw[:, None], y * sw, rcond=None)[0]
        w = w * np.abs(A @ coef - y)
        w /= w.sum()
    return c, coef


def approximate(fits, v):
    out = np.full_like(v, np.nan)
    for lo, hi, c, coef in fits:
        m = (v > lo) & (v <= hi)
        out[m] = np.polynomial.polynomial.polyval(v[m] - c, coef)
    return out


panels = []
for name, f, segs, deg, exact_below in [
    ("linearize_fast", linearize, [(0.04045, 1.0)], 4, 0.04045),
    ("delinearize_fast", delinearize, [(0.0031308, 0.03), (0.03, 0.2), (0.2, 1.0)], 5, 0.0031308),
]:
    fits = []
    print(name)
    for lo, hi in segs:
        c, coef = minimax(f, lo, hi, deg)
        fits.append((lo, hi, c, coef))
        print(f"  ({lo}, {hi}]: x := v - {c!r}")
        print("    " + ", ".join(repr(float(a)) for a in coef))
    v = np.linspace(exact_below, 1, 200001)[1:]
    err = (approximate(fits, v) - f(v)) * 255
    print(f"  largest error {np.abs(err).max():.4f}/255")
    panels.append((name, v, err))

fig, axes = plt.subplots(1, 2, figsize=(10, 3.4), dpi=150)
for ax, (name, v, err) in zip(axes, panels):
    ax.axhline(0, color="#999999", lw=0.8)
    ax.plot(v, err, color="#257de0", lw=1.2)
    ax.set_title(f"{name}: largest error {np.abs(err).max():.3f}/255", fontsize=10, loc="left")
    ax.set_xlabel("input")
    ax.set_xlim(0, 1)
    ax.grid(color="#e6e6e6", lw=0.6)
    for side in ("top", "right"):
        ax.spines[side].set_visible(False)
    for side in ("left", "bottom"):
        ax.spines[side].set_color("#bbbbbb")
axes[0].set_ylabel("error (in units of 1/255)")
fig.tight_layout()
fig.savefig(Path(__file__).with_name("approx-quality.png"))

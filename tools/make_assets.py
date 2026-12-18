#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the orbital ring console UI: dark premium background, accent
#7dd3fc, concentric orbital rings around Earth with satellites, KPI cards.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#7dd3fc"
REGIME_COLORS = ["#7dd3fc", "#7dd3fc", "#7dd3fc", "#a78bfa", "#fb7185", "#fbbf24"]


def font(size, bold=False):
    path = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (3, 13, 24))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(3 + 6 * y / H), int(13 + 14 * y / H), int(24 + 22 * y / H)))
    d.ellipse([760, -240, 1320, 300], fill=hx(ACCENT) + (48,))
    d.ellipse([-220, 430, 340, 950], fill=(56, 189, 248, 36))
    # stars (deterministic)
    for i in range(90):
        x = (i * 137) % W
        y = (i * 89) % H
        d.ellipse([x, y, x + 3, y + 3], fill=(186, 230, 253, 130))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=hx(ACCENT) + (120,))
    d.text((72, 50), "ARA 1400 · Observatory · Orbits", font=font(26, True), fill=(234, 247, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(3, 32, 47) if i == 0 else (205, 239, 253))
    d.text((52, 118), "Orbital ring console", font=font(32, True), fill=(240, 250, 255))
    # hero panel: orbital rings
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 14), outline=hx(ACCENT) + (110,), width=2)
    cx, cy = 374, 435
    radii = [78, 104, 132, 172, 198, 226]
    names = ["ISS", "Hubble", "Polar", "GPS", "Molniya", "GEO"]
    for i, (rad, col) in enumerate(zip(radii, REGIME_COLORS)):
        ry = rad * 0.82
        d.ellipse([cx - rad, cy - ry, cx + rad, cy + ry], outline=hx(col) + (200 if i == 0 else 130,), width=4 if i == 0 else 2)
        ang = i * 1.13 + 0.6 + t * (2.2 - i * 0.3)
        x, y = cx + rad * math.cos(ang), cy + ry * math.sin(ang)
        r = 11 if i == 0 else 8
        d.ellipse([x - r, y - r, x + r, y + r], fill=hx(col), outline=(234, 247, 255), width=3)
        if i in (0, 3, 5):
            d.text((x + 16, y - 12), names[i], font=font(19, True), fill=(234, 247, 255))
    # Earth
    d.ellipse([cx - 52, cy - 52, cx + 52, cy + 52], fill=(11, 58, 92), outline=hx(ACCENT), width=3)
    d.pieslice([cx - 44, cy - 40, cx + 30, cy + 22], 160, 340, fill=(56, 189, 248, 210))
    d.text((cx - 34, cy + 8), "EARTH", font=font(18, True), fill=(234, 247, 255))
    # side cards
    cards = [("ISS PERIOD", "92.6 min"), ("VELOCITY", "7.668 km/s"), ("ORBITS / DAY", "15.55"), ("FOOTPRINT", "4,443 km")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (90,))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()

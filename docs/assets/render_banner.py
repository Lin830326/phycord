#!/usr/bin/env python3
"""Render docs/assets/phycord-banner.png (2400x640, 2x retina) matching A-Lang Omega banner style."""

from pathlib import Path
from PIL import Image, ImageDraw, ImageFont


ASSETS_DIR = Path(__file__).resolve().parent
LOGO_PATH = ASSETS_DIR / "phycord-logo.png"
OUT_PATH = ASSETS_DIR / "phycord-banner.png"

WIDTH, HEIGHT = 2400, 640


def hex_to_rgb(h: str) -> tuple[int, int, int]:
    h = h.lstrip("#")
    return tuple(int(h[i : i + 2], 16) for i in (0, 2, 4))


def lerp_color(c1: tuple[int, int, int], c2: tuple[int, int, int], t: float) -> tuple[int, int, int]:
    t = max(0.0, min(1.0, t))
    return tuple(int(round(a + (b - a) * t)) for a, b in zip(c1, c2))


def multi_stop_diagonal_gradient(
    w: int, h: int, stops: list[tuple[float, str]]
) -> Image.Image:
    """Create a smooth diagonal (0,0)->(w,h) linear gradient using a 1D LUT + coordinate projection."""
    parsed = [(pos, hex_to_rgb(col)) for pos, col in stops]
    # Build 512-entry LUT for crisp smooth interpolation without per-pixel Python loop
    lut_size = 512
    lut: list[tuple[int, int, int, int]] = []
    for i in range(lut_size):
        t = i / (lut_size - 1)
        idx = 0
        while idx < len(parsed) - 2 and t > parsed[idx + 1][0]:
            idx += 1
        p0, c0 = parsed[idx]
        p1, c1 = parsed[idx + 1]
        local_t = 0.0 if p1 == p0 else (t - p0) / (p1 - p0)
        r, g, b = lerp_color(c0, c1, local_t)
        lut.append((r, g, b, 255))

    # Build at half resolution and resize smoothly for fast high-quality gradient
    sw, sh = max(2, w // 4), max(2, h // 4)
    small = Image.new("RGBA", (sw, sh))
    px = small.load()
    denom = float((sw - 1) + (sh - 1))
    for y in range(sh):
        for x in range(sw):
            t = (x + y) / denom
            li = min(lut_size - 1, max(0, int(t * (lut_size - 1))))
            px[x, y] = lut[li]
    return small.resize((w, h), Image.Resampling.BILINEAR)


def rounded_mask(w: int, h: int, radius: int) -> Image.Image:
    """Create a 4x supersampled anti-aliased rounded-rectangle alpha mask."""
    scale = 4
    mask = Image.new("L", (w * scale, h * scale), 0)
    d = ImageDraw.Draw(mask)
    d.rounded_rectangle([0, 0, w * scale - 1, h * scale - 1], radius=radius * scale, fill=255)
    return mask.resize((w, h), Image.Resampling.LANCZOS)


def radial_glow(size: int, color_hex: str, peak_alpha: int) -> Image.Image:
    """Create a smooth radial glow square RGBA image."""
    r, g, b = hex_to_rgb(color_hex)
    ss = 160
    img = Image.new("RGBA", (ss, ss), (r, g, b, 0))
    px = img.load()
    half = (ss - 1) / 2.0
    for y in range(ss):
        dy = (y - half) / half
        for x in range(ss):
            dx = (x - half) / half
            dist = (dx * dx + dy * dy) ** 0.5
            if dist < 1.0:
                falloff = (1.0 - dist) ** 2.2
                px[x, y] = (r, g, b, int(round(peak_alpha * falloff)))
    return img.resize((size, size), Image.Resampling.BILINEAR)


def load_font(candidates: list[str], size: int) -> ImageFont.FreeTypeFont:
    for path in candidates:
        p = Path(path)
        if p.exists():
            return ImageFont.truetype(str(p), size=size)
    return ImageFont.load_default()


def main() -> None:
    # 1. Base rounded dark card with diagonal gradient
    bg = multi_stop_diagonal_gradient(
        WIDTH, HEIGHT, [(0.0, "#0B1120"), (0.55, "#0F172A"), (1.0, "#0B3B49")]
    )
    card_mask = rounded_mask(WIDTH, HEIGHT, radius=36)
    canvas = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    canvas.paste(bg, (0, 0), card_mask)

    # 2. Subtle grid overlay (64px pitch at 2x = 32px at 1x)
    grid_layer = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    gd = ImageDraw.Draw(grid_layer)
    grid_color = (30, 41, 59, 140)  # #1E293B @ ~0.55 opacity
    for x in range(0, WIDTH, 64):
        gd.line([(x, 0), (x, HEIGHT)], fill=grid_color, width=2)
    for y in range(0, HEIGHT, 64):
        gd.line([(0, y), (WIDTH, y)], fill=grid_color, width=2)
    # Clip grid to card mask
    grid_clipped = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    grid_clipped.paste(grid_layer, (0, 0), card_mask)
    canvas = Image.alpha_composite(canvas, grid_clipped)

    # 3. Ambient radial glows
    glow_layer = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    teal_glow = radial_glow(640, "#14B8A6", 34)
    glow_layer.alpha_composite(teal_glow, (410 - 320, 320 - 320))
    indigo_glow = radial_glow(520, "#6366F1", 26)
    glow_layer.alpha_composite(indigo_glow, (2040 - 260, 140 - 260))
    glow_clipped = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    glow_clipped.paste(glow_layer, (0, 0), card_mask)
    canvas = Image.alpha_composite(canvas, glow_clipped)

    # 4. Outer subtle border
    border_layer = Image.new("RGBA", (WIDTH, HEIGHT), (0, 0, 0, 0))
    bd = ImageDraw.Draw(border_layer)
    bd.rounded_rectangle([2, 2, WIDTH - 3, HEIGHT - 3], radius=34, outline=(30, 41, 59, 255), width=4)
    canvas = Image.alpha_composite(canvas, border_layer)

    # 5. Left Emblem Tile (360x360, rx=76, at x=210, y=140)
    tile_x, tile_y, tile_size = 210, 140, 360
    tile_grad = multi_stop_diagonal_gradient(
        tile_size, tile_size, [(0.0, "#0B1120"), (0.60, "#0F293A"), (1.0, "#0B4F5C")]
    )
    tile_mask = rounded_mask(tile_size, tile_size, radius=76)
    tile = Image.new("RGBA", (tile_size, tile_size), (0, 0, 0, 0))
    tile.paste(tile_grad, (0, 0), tile_mask)

    core_glow = radial_glow(320, "#5EEAD4", 72)
    tile_glow = Image.new("RGBA", (tile_size, tile_size), (0, 0, 0, 0))
    tile_glow.alpha_composite(core_glow, (20, 12))
    tile_glow_clipped = Image.new("RGBA", (tile_size, tile_size), (0, 0, 0, 0))
    tile_glow_clipped.paste(tile_glow, (0, 0), tile_mask)
    tile = Image.alpha_composite(tile, tile_glow_clipped)

    # Tile border
    td = ImageDraw.Draw(tile)
    td.rounded_rectangle(
        [3, 3, tile_size - 4, tile_size - 4],
        radius=72,
        outline=(45, 212, 191, 102),
        width=4,
    )

    # Composite user-uploaded transparent Phycord logo centered inside tile
    logo = Image.open(LOGO_PATH).convert("RGBA")
    bbox = logo.getbbox()
    if bbox:
        logo = logo.crop(bbox)
    inner_target = 276  # ~42px padding each side inside 360x360 tile
    lw, lh = logo.size
    scale = min(inner_target / lw, inner_target / lh)
    nw, nh = int(round(lw * scale)), int(round(lh * scale))
    logo_resized = logo.resize((nw, nh), Image.Resampling.LANCZOS)
    lx = (tile_size - nw) // 2
    ly = (tile_size - nh) // 2
    tile.alpha_composite(logo_resized, (lx, ly))

    canvas.alpha_composite(tile, (tile_x, tile_y))

    # 6. Right Typography & Feature Pills
    font_bold = load_font(
        [r"C:\Windows\Fonts\segoeuib.ttf", r"C:\Windows\Fonts\arialbd.ttf"], 124
    )
    font_sub = load_font(
        [r"C:\Windows\Fonts\segoeui.ttf", r"C:\Windows\Fonts\arial.ttf"], 42
    )
    font_pill = load_font(
        [r"C:\Windows\Fonts\consolab.ttf", r"C:\Windows\Fonts\consola.ttf"], 26
    )

    draw = ImageDraw.Draw(canvas)
    text_x = 670
    title_y = 148

    part1 = "Phycord "
    part2 = "v2.0"
    draw.text((text_x, title_y), part1, font=font_bold, fill=(248, 250, 252, 255))
    p1_bbox = draw.textbbox((text_x, title_y), part1, font=font_bold)
    p2_x = p1_bbox[2] + 4
    draw.text((p2_x, title_y), part2, font=font_bold, fill=(45, 212, 191, 255))

    subtitle = "Stigmergy Coordinates · 128-bit Subjective Logic · Ed25519 Vow & Z3"
    sub_y = 304
    draw.text((text_x + 4, sub_y), subtitle, font=font_sub, fill=(203, 213, 225, 255))

    # Horizontal accent gradient divider
    div_y = 382
    div_w = 1460
    div_img = Image.new("RGBA", (div_w, 4), (0, 0, 0, 0))
    dpx = div_img.load()
    c_teal = hex_to_rgb("#14B8A6")
    c_indigo = hex_to_rgb("#6366F1")
    for x in range(div_w):
        t = x / (div_w - 1)
        col = lerp_color(c_teal, c_indigo, t)
        # Fade in/out at edges, peak at middle
        alpha = int(round(220 * (1.0 - abs(2.0 * t - 1.0) ** 1.6)))
        for yy in range(4):
            dpx[x, yy] = (col[0], col[1], col[2], alpha)
    canvas.alpha_composite(div_img, (text_x, div_y))

    # 4 Monospace Feature Pills
    pills = [
        ("Z3 + Farkas Proven", "#14B8A6", "#5EEAD4"),
        ("128-bit Fixed-Point", "#38BDF8", "#7DD3FC"),
        ("Ed25519 & Fencing", "#818CF8", "#A5B4FC"),
        ("14-Tool MCP · 0 Deps", "#F59E0B", "#FCD34D"),
    ]
    px_cur = text_x
    py = 424
    pill_h = 66
    pad_x = 34
    gap = 24

    for label, stroke_hex, text_hex in pills:
        tb = draw.textbbox((0, 0), label, font=font_pill)
        tw = tb[2] - tb[0]
        th = tb[3] - tb[1]
        pw = tw + pad_x * 2
        sr, sg, sb = hex_to_rgb(stroke_hex)
        tr, tg, tb_col = hex_to_rgb(text_hex)
        draw.rounded_rectangle(
            [px_cur, py, px_cur + pw, py + pill_h],
            radius=16,
            fill=(15, 23, 42, 255),
            outline=(sr, sg, sb, 255),
            width=3,
        )
        tx = px_cur + (pw - tw) // 2 - tb[0]
        ty = py + (pill_h - th) // 2 - tb[1]
        draw.text((tx, ty), label, font=font_pill, fill=(tr, tg, tb_col, 255))
        px_cur += pw + gap

    canvas.save(OUT_PATH, format="PNG", optimize=True)
    print(f"Wrote {OUT_PATH} ({canvas.size[0]}x{canvas.size[1]})")


if __name__ == "__main__":
    main()

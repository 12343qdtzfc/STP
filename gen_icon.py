#!/usr/bin/env python3
"""STP 图标生成脚本（纯 Python 标准库，无需安装 Pillow）。
作者: kongbai
生成包含 16/24/32/48/64/128/256 多尺寸高清图标的 icon.ico。
"""
import struct
import zlib
import math

AMBER = (247, 184, 61, 255)
DARK_BG = (21, 25, 28, 255)
DARK_TEXT = (13, 16, 19, 255)
BORDER = (247, 184, 61, 255)
TRANSPARENT = (0, 0, 0, 0)

S_PATTERN = [
    "0111110",
    "1100011",
    "1100000",
    "0111110",
    "0000011",
    "1100011",
    "0111110",
]


def inside_poly(x, y, pts):
    inside = False
    n = len(pts)
    j = n - 1
    for i in range(n):
        xi, yi = pts[i]
        xj, yj = pts[j]
        if ((yi > y) != (yj > y)) and (x < (xj - xi) * (y - yi) / ((yj - yi) or 1e-9) + xi):
            inside = not inside
        j = i
    return inside


def render(size):
    pts = [
        (size * 0.50, size * 0.15), (size * 0.80, size * 0.26),
        (size * 0.78, size * 0.58), (size * 0.50, size * 0.86),
        (size * 0.22, size * 0.58), (size * 0.20, size * 0.26),
    ]
    px = bytearray()
    r_corner = size * 0.20
    for y in range(size):
        px.append(0)  # filter type 0
        for x in range(size):
            # 圆角方块背景
            cx = min(max(x + 0.5, r_corner), size - r_corner)
            cy = min(max(y + 0.5, r_corner), size - r_corner)
            dist = math.hypot(x + 0.5 - cx, y + 0.5 - cy)
            if dist > r_corner:
                px.extend(TRANSPARENT)
                continue
            # 外框琥珀细边
            bx = min(x + 0.5, size - x - 0.5)
            by = min(y + 0.5, size - y - 0.5)
            is_border = (bx < size * 0.032 or by < size * 0.032) and dist <= r_corner
            if is_border:
                px.extend(BORDER)
                continue
            # 盾牌
            if inside_poly(x + 0.5, y + 0.5, pts):
                # 在盾牌内画 S 字样
                gx0, gx1 = size * 0.36, size * 0.64
                gy0, gy1 = size * 0.34, size * 0.64
                if gx0 <= x <= gx1 and gy0 <= y <= gy1:
                    col = int((x - gx0) / (gx1 - gx0 + 0.01) * 7)
                    row = int((y - gy0) / (gy1 - gy0 + 0.01) * 7)
                    col, row = max(0, min(6, col)), max(0, min(6, row))
                    if S_PATTERN[row][col] == "1":
                        px.extend(DARK_TEXT)
                        continue
                px.extend(AMBER)
            else:
                px.extend(DARK_BG)
    return bytes(px)


def png_chunk(tag, data):
    c = struct.pack(">I", len(data)) + tag + data
    return c + struct.pack(">I", zlib.crc32(tag + data) & 0xFFFFFFFF)


def make_png(size):
    raw = render(size)
    ihdr = struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)
    idat = zlib.compress(raw, 9)
    return (b"\x89PNG\r\n\x1a\n" + png_chunk(b"IHDR", ihdr) +
            png_chunk(b"IDAT", idat) + png_chunk(b"IEND", b""))


def main():
    sizes = [16, 24, 32, 48, 64, 128, 256]
    pngs = [make_png(s) for s in sizes]
    header = struct.pack("<HHH", 0, 1, len(sizes))
    entries = bytearray()
    offset = 6 + 16 * len(sizes)
    body = bytearray()
    for s, p in zip(sizes, pngs):
        w = 0 if s == 256 else s
        entries.extend(struct.pack("<BBBBHHII", w, w, 0, 0, 1, 32, len(p), offset))
        body.extend(p)
        offset += len(p)
    with open("icon.ico", "wb") as f:
        f.write(header + entries + body)
    print(f"已生成 icon.ico（包含 {len(sizes)} 种尺寸，共 {offset} 字节）")


if __name__ == "__main__":
    main()

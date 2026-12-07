#!/usr/bin/env python3
"""纯标准库 PNG 裁剪：去掉截图底部的多余空白。

无头 Chrome 的 --screenshot 输出的是「窗口高度」，比页面视口高出一截
（浏览器自身 UI 占位），因此截图底部会多出几十像素空白。这里按内容实际
高度裁掉。

只支持 Chrome 截图会用到的格式：8 位 RGB / RGBA、非隔行。
用法：python3 crop_png.py <in.png> <out.png> <keep_height_px>
"""

import struct
import sys
import zlib

PNG_SIG = b"\x89PNG\r\n\x1a\n"


def read_chunks(data):
    assert data[:8] == PNG_SIG, "不是 PNG 文件"
    pos = 8
    while pos < len(data):
        (length,) = struct.unpack(">I", data[pos : pos + 4])
        ctype = data[pos + 4 : pos + 8]
        body = data[pos + 8 : pos + 8 + length]
        yield ctype, body
        pos += 12 + length  # 含 CRC


def paeth(a, b, c):
    p = a + b - c
    pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
    if pa <= pb and pa <= pc:
        return a
    if pb <= pc:
        return b
    return c


def unfilter(raw, height, stride, bpp):
    """把 IDAT 解压后的扫描线还原成原始像素（去掉每行的 filter 类型字节）。"""
    out = bytearray()
    prev = bytearray(stride)
    pos = 0
    for _ in range(height):
        ftype = raw[pos]
        pos += 1
        line = bytearray(raw[pos : pos + stride])
        pos += stride
        if ftype == 0:
            pass
        elif ftype == 1:  # Sub
            for i in range(bpp, stride):
                line[i] = (line[i] + line[i - bpp]) & 0xFF
        elif ftype == 2:  # Up
            for i in range(stride):
                line[i] = (line[i] + prev[i]) & 0xFF
        elif ftype == 3:  # Average
            for i in range(stride):
                left = line[i - bpp] if i >= bpp else 0
                line[i] = (line[i] + ((left + prev[i]) >> 1)) & 0xFF
        elif ftype == 4:  # Paeth
            for i in range(stride):
                left = line[i - bpp] if i >= bpp else 0
                upleft = prev[i - bpp] if i >= bpp else 0
                line[i] = (line[i] + paeth(left, prev[i], upleft)) & 0xFF
        else:
            raise ValueError(f"未知的 filter 类型 {ftype}")
        out += line
        prev = line
    return out


def chunk(ctype, body):
    return (
        struct.pack(">I", len(body))
        + ctype
        + body
        + struct.pack(">I", zlib.crc32(ctype + body) & 0xFFFFFFFF)
    )


def main():
    if len(sys.argv) != 4:
        print("用法: crop_png.py <in.png> <out.png> <keep_height_px>", file=sys.stderr)
        return 1

    src, dst, keep = sys.argv[1], sys.argv[2], int(sys.argv[3])
    data = open(src, "rb").read()

    ihdr = None
    idat = bytearray()
    for ctype, body in read_chunks(data):
        if ctype == b"IHDR":
            ihdr = body
        elif ctype == b"IDAT":
            idat += body

    if ihdr is None:
        print("缺少 IHDR", file=sys.stderr)
        return 1

    width, height, depth, ctype_, comp, filt, interlace = struct.unpack(">IIBBBBB", ihdr)
    if depth != 8 or interlace != 0 or ctype_ not in (2, 6):
        print(
            f"不支持的 PNG 格式: depth={depth} colortype={ctype_} interlace={interlace}",
            file=sys.stderr,
        )
        return 1

    bpp = 3 if ctype_ == 2 else 4
    stride = width * bpp

    raw = zlib.decompress(bytes(idat))
    pixels = unfilter(raw, height, stride, bpp)

    keep = max(1, min(keep, height))
    cropped = pixels[: keep * stride]

    # 重新打包：每行用 filter 0（无压缩预测），保证正确且实现简单
    packed = bytearray()
    for y in range(keep):
        packed.append(0)
        packed += cropped[y * stride : (y + 1) * stride]

    out = bytearray(PNG_SIG)
    out += chunk(b"IHDR", struct.pack(">IIBBBBB", width, keep, depth, ctype_, comp, filt, 0))
    out += chunk(b"IDAT", zlib.compress(bytes(packed), 9))
    out += chunk(b"IEND", b"")

    open(dst, "wb").write(bytes(out))
    print(f"{src}: {width}x{height} -> {width}x{keep}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

import struct
import zlib
from pathlib import Path

size = 128
rows = []
for y in range(size):
    row = bytearray([0])
    for x in range(size):
        color = (25, 25, 29, 255)
        ring = (x - 77) ** 2 + (y - 64) ** 2
        disc = (x - 51) ** 2 + (y - 64) ** 2
        if 25 ** 2 <= ring <= 31 ** 2:
            color = (168, 59, 40, 255)
        if disc <= 28 ** 2:
            color = (242, 85, 51, 255)
        if disc <= 9 ** 2:
            color = (255, 255, 255, 255)
        row.extend(color)
    rows.append(row)

def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xffffffff)

image = b"\x89PNG\r\n\x1a\n"
image += chunk(b"IHDR", struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0))
image += chunk(b"IDAT", zlib.compress(b"".join(rows)))
image += chunk(b"IEND", b"")
directory = Path("apps/admin/src-tauri/icons")
(directory / "icon.png").write_bytes(image)
ico = struct.pack("<HHHBBBBHHII", 0, 1, 1, size, size, 0, 0, 1, 32, len(image), 22)
(directory / "icon.ico").write_bytes(ico + image)
icns = b"icns" + struct.pack(">I", len(image) + 16) + b"ic07" + struct.pack(">I", len(image) + 8)
(directory / "icon.icns").write_bytes(icns + image)

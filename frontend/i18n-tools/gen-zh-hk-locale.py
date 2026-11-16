#!/usr/bin/env python3
"""Generate src/i18n/locales/zh-HK from src/i18n/locales/zh with OpenCC (s2hk).

zh-HK is never edited by hand: re-run this after every upstream sync so it
tracks zh exactly (same files, same keys; only CJK characters change, ASCII
keys/placeholders/imports are untouched by OpenCC).

    uvx --with opencc python frontend/i18n-tools/gen-zh-hk-locale.py

No dependency is added to package.json; OpenCC is only needed when running this.
"""
import pathlib
import shutil
import sys

import opencc  # provided at run time by `uvx --with opencc`

HEADER = "// GENERATED from ../zh by frontend/i18n-tools/gen-zh-hk-locale.py (OpenCC s2hk). Do not edit.\n"

root = pathlib.Path(__file__).resolve().parent.parent / "src" / "i18n" / "locales"
src, dst = root / "zh", root / "zh-HK"
if not src.is_dir():
    sys.exit(f"missing {src}")

converter = opencc.OpenCC("s2hk")
if dst.exists():
    shutil.rmtree(dst)

count = 0
for path in sorted(src.rglob("*")):
    if path.is_dir():
        continue
    out = dst / path.relative_to(src)
    out.parent.mkdir(parents=True, exist_ok=True)
    text = path.read_text(encoding="utf-8")
    converted = converter.convert(text)
    out.write_text(HEADER + converted if path.suffix == ".ts" else converted, encoding="utf-8")
    count += 1

print(f"zh-HK: {count} files generated from {src}")

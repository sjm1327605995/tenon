#!/usr/bin/env python3
"""Share the component documentation catalog between JavaScript and the Tenon app."""

import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
source = (ROOT / "docs/components.js").read_text(encoding="utf-8")
pattern = re.compile(r'add\("([^"]+)",\s*"([^"]+)",\s*"([^"]*)",\s*`(.*?)`\);', re.DOTALL)
items = [
    {"category": category, "name": name, "description": description, "code": code}
    for category, name, description, code in pattern.findall(source)
]
if len(items) < 50:
    raise ValueError(f"unexpectedly small component catalog: {len(items)}")
target = ROOT / "example/docs/components.json"
target.parent.mkdir(parents=True, exist_ok=True)
target.write_text(json.dumps(items, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print(f"Generated {len(items)} shared component documents")

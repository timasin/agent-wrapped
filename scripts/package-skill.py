"""Rebuild the public download from the reviewed skill files."""
from pathlib import Path
from zipfile import ZipFile, ZipInfo

root = Path(__file__).resolve().parents[1]
with ZipFile(root / "agent-wrapped-skill.zip", "w") as archive:
    for name in ("agent-wrapped/SKILL.md", "agent-wrapped/agents/openai.yaml", "agent-wrapped/scripts/recap.py", "agent-wrapped/scripts/cards.html"):
        entry = ZipInfo(name)
        entry.create_system = 3
        entry.external_attr = 0o100644 << 16
        archive.writestr(entry, (root / "skills" / name).read_bytes())

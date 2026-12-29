"""Check the package set and render release notes from the actual build."""
import hashlib
import os
from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(root / "deploy/client"))
from package_trial import version

dist = root / "dist"
if not re.fullmatch(r"v\d+\.\d+\.\d+(-beta\.\d+)?", version, re.ASCII):
    raise SystemExit("Unsupported release version")
if os.getenv("GITHUB_REF_TYPE") == "tag" and os.getenv("GITHUB_REF_NAME") != version:
    raise SystemExit("Tag does not match the package version")

title, body = (root / "RELEASE.md").read_text().split("\n", 1)
if not title.startswith(f"Tailtomy Browser {version} ") or "## SHA-256" in body:
    raise SystemExit("Check RELEASE.md title and remove hard-coded checksums")
files = [f"tailtomy-browser-{version}-{s}" for s in ("linux-x64.tar.gz", "windows-x64.zip")]
expected = set(files + [f + ".sha256" for f in files])
if {p.name for p in dist.iterdir()} != expected:
    raise SystemExit("Expected only the two packages and their checksums in dist/")
checksums = []
for name in files:
    digest = hashlib.sha256((dist / name).read_bytes()).hexdigest()
    line = f"{digest}  {name}\n"
    if name not in body or (dist / (name + ".sha256")).read_text() != line:
        raise SystemExit(f"Check release notes and checksum for {name}")
    checksums.append(line)

notes = body.strip() + "\n\n## SHA-256\n\n```text\n" + "".join(checksums) + "```\n"
(dist / "RELEASE.md").write_text(title + "\n\n" + notes)
(dist / "notes.md").write_text(notes)

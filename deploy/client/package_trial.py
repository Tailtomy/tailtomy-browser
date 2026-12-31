"""共通ソースから未署名の実行ファイルと必要資料だけを配布する。"""
import gzip
import tarfile
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import zipfile

source = Path(__file__).resolve().parent
version = (source / 'version.txt').read_text().strip()
out = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else source.parents[1] / 'dist'


def go(*args):
    return subprocess.check_output(['go', *args], cwd=source, text=True).strip()


def licenses(dest):
    dest.mkdir()
    root = Path(go('env', 'GOROOT'))
    license_file = root / 'LICENSE'
    if not license_file.exists():
        license_file = root.parents[1] / 'share/doc' / ('golang-' + root.name.removeprefix('go-') + '-go') / 'copyright'
    shutil.copyfile(license_file, dest / 'Go.txt')
    if (root / 'PATENTS').exists():
        shutil.copyfile(root / 'PATENTS', dest / 'Go-PATENTS.txt')
    paths = go('list', '-buildvcs=false', '-deps', '-f', '{{if .Module}}{{.Module.Dir}}{{end}}', '.')
    for module in {Path(s) for s in paths.splitlines() if s} - {source}:
        for name in ('LICENSE', 'NOTICE', 'PATENTS'):
            f = module / name
            if name == 'LICENSE' or f.exists():
                shutil.copyfile(f, dest / (module.name + '-' + name + '.txt'))


def package(folder, target):
    windows = target == "windows"
    os.environ.update(GOOS=target, GOARCH='amd64', CGO_ENABLED='0')
    exe = 'TailtomyBrowser.exe' if windows else 'tailtomy-browser'
    go('mod', 'verify')
    go('vet', '-buildvcs=false', '.')
    go('build', '-buildvcs=false', '-trimpath', '-ldflags=-H windowsgui -s -w' if windows else '-ldflags=-s -w', '-o', str(folder / exe), '.')
    if windows:
        go("build", "-buildvcs=false", "-trimpath", "-ldflags=-X main.cliOnly=yes -s -w", "-o", str(folder / "TailtomyBrowser-cli.exe"), ".")
    licenses(folder / 'licenses')
    shutil.copyfile(source.parents[1] / 'LICENSE', folder / 'LICENSE.txt')
    with zipfile.ZipFile(source / 'tab-reader.crx') as crx:
        if sorted(crx.namelist()) != ['manifest.json', 'worker.js'] or any(
            crx.read(n) != (source / 'tab-reader' / n).read_bytes() for n in crx.namelist()
        ):
            raise ValueError('拡張の同梱内容がソースと一致しません')
    modules = [line.strip() for line in go('version', '-m', str(folder / exe)).splitlines()
               if line.strip().startswith('dep\t')]
    if not modules:
        raise ValueError('依存関係を確認できません')
    (folder / 'licenses/modules.txt').write_text(go('version') + '\n' + '\n'.join(modules) + '\n')
    if not windows:
        for f in ['Moby-LICENSE.txt', 'README.md']:
            shutil.copyfile(source / 'security' / f, folder / 'licenses' / f)
    shutil.copyfile(source.parents[1] / 'SECURITY.md', folder / 'SECURITY.md')
    shutil.copyfile(source / 'play/layout.yaml', folder / 'layout.yaml')
    shutil.copyfile(source.parents[1] / 'TEMPLATES.md', folder / 'TEMPLATES.md')
    allowed = {exe, 'layout.yaml', 'TEMPLATES.md', 'LICENSE.txt', 'SECURITY.md'}
    if windows:
        allowed.add("TailtomyBrowser-cli.exe")
    shutil.copyfile(source / "stream.example.json", folder / "stream.example.json")
    shutil.copyfile(source.parents[1] / "SETTINGS.md", folder / "SETTINGS.md")
    shutil.copyfile(source / "profiles.example.json", folder / "profiles.example.json")
    shutil.copyfile(source / "profiles.default.json", folder / "profiles.default.json")
    shutil.copyfile(source / "stream.example.json", folder / "stream.default.json")
    allowed.update(["stream.default.json", "profiles.default.json", "stream.example.json", "profiles.example.json", "SETTINGS.md"])
    if not windows:
        shutil.copyfile(source.parent / "linux/setup-ubuntu.sh", folder / "setup-ubuntu.sh")
        allowed.add("setup-ubuntu.sh")
    for suffix in ('', '.en'):
        pages = f"pages{suffix}.yaml"
        shutil.copyfile(source / "play" / pages, folder / pages)
        allowed.add(pages)
        readme, guide = f'README{suffix}.txt', f'tailscale-guide{suffix}.html'
        sample, update = f'sample{suffix}.json', f'sample-v2{suffix}.json'
        allowed.update([readme, guide, sample, update])
        text = (source.parent / target / readme).read_text()
        if version not in text.splitlines()[0]:
            raise ValueError('READMEの版が違います')
        (folder / readme).write_bytes(text.replace('\n', '\r\n').encode('utf-8-sig') if windows else text.encode())
        shutil.copyfile(source / guide, folder / guide)
        shutil.copyfile(source / 'play' / sample, folder / sample)
        pack = json.loads((folder / sample).read_text())
        pack['revision'] += 1
        next(item for item in pack['items'] if item['id'] == 'review')['target'] = 5
        title = 'Additional task (update example)' if suffix else '追加されたタスク（更新例）'
        pack['items'].append(dict(id='extra', kind='task', title=title, cycle='day', target=1))
        (folder / update).write_text(json.dumps(pack, ensure_ascii=False, indent=2))
    base = f'tailtomy-browser-{version}-{target}-x64'
    allowed.update('licenses/' + f.name for f in (folder / 'licenses').iterdir())
    if windows:
        file = out / (base + '.zip')
        with zipfile.ZipFile(file, 'w') as z:
            for name in sorted(allowed):
                info = zipfile.ZipInfo(name)
                info.create_system = 3
                info.external_attr = (0o100755 if name == exe else 0o100644) << 16
                z.writestr(info, (folder / name).read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
        with zipfile.ZipFile(file) as z:
            if sorted(z.namelist()) != sorted(allowed) or z.testzip() or z.read(exe)[:2] != b'MZ':
                raise ValueError('配布物の構成または整合性が不正です')
    else:
        file = out / (base + '.tar.gz')
        with file.open('wb') as stream, gzip.GzipFile(filename='', mode='wb', fileobj=stream, mtime=0) as gz, tarfile.open(mode='w', fileobj=gz) as tar:
            for name in sorted(allowed):
                path = folder / name
                entry = tarfile.TarInfo(base + '/' + name)
                entry.size = path.stat().st_size
                entry.mode = 0o755 if name == exe else 0o644
                with path.open('rb') as data:
                    tar.addfile(entry, data)
        with tarfile.open(file) as tar:
            binary = tar.getmember(base + '/' + exe)
            if tar.getnames() != [base + '/' + n for n in sorted(allowed)] or binary.mode != 0o755 or tar.extractfile(binary).read(4) != b'\x7fELF':
                raise ValueError('Linux配布物の構成が不正です')
    digest = hashlib.sha256(file.read_bytes()).hexdigest()
    file.with_name(file.name + '.sha256').write_text(digest + '  ' + file.name + '\n')
    print(file.name, digest)


if __name__ == '__main__':
    out.mkdir(parents=True, exist_ok=True)
    for target in ("windows", "linux"):
        with tempfile.TemporaryDirectory() as tmp:
            package(Path(tmp), target)

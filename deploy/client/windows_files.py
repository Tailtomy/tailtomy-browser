"""Private WSL session only. Never change distro-wide automount or interop settings."""
import grp
import os
from pathlib import Path
import re
import subprocess


def windows_mounts(table):
    for line in table.splitlines():
        left, right = line.split(' - ', 1)
        fs, source, opts = right.split()[:3]
        target = re.sub(r'\\([0-7]{3})', lambda m: chr(int(m[1], 8)), left.split()[4])
        if (fs in ('drvfs', 'fuse.drvfs') or 'aname=drvfs' in opts or
                re.match(r'^[a-zA-Z]:', source) or re.fullmatch(r'/mnt/[a-zA-Z]', target)
                or (fs == '9p' and target not in ('/usr/lib/wsl/drivers', '/usr/lib/wsl/lib'))):
            yield target


def graphics_groups(user):
    allowed = {g.gr_gid for g in grp.getgrall() if g.gr_name in ('render', 'video')}
    return sorted(allowed.intersection(os.getgrouplist(user.pw_name, user.pw_gid)))


def isolate_files(user):
    table = Path('/proc/self/mountinfo')
    if os.getpid() != 1 or any(' shared:' in row.split(' - ')[0] for row in table.read_text().splitlines()):
        raise RuntimeError('private namespaces required')
    os.chdir('/')
    os.environ.pop('WSL_INTEROP', None)
    home = Path(user.pw_dir)
    base = home / '.local/share/remote-browser-trial'
    if (home.parent != Path('/home') or not base.is_dir() or base.resolve() != base
            or base.stat().st_uid != user.pw_uid or not user.pw_uid or not user.pw_gid):
        raise RuntimeError('unsupported home')
    dns = Path('/etc/resolv.conf')
    target = dns.resolve(strict=True)
    contents = dns.read_bytes()
    if target != dns and target.parts[:2] not in (('/', 'mnt'), ('/', 'run')):
        raise RuntimeError('unsupported resolver path')

    def mount(*args):
        subprocess.run(['/usr/bin/mount', '-i', '-n', *args], check=True, stdin=subprocess.DEVNULL)

    def detach(path):
        subprocess.run(['/usr/bin/umount', '-i', '-n', '--no-canonicalize', '-l', path],
                       check=True, stdin=subprocess.DEVNULL)

    for path in sorted(windows_mounts(table.read_text()), key=lambda p: p.count('/'), reverse=True):
        if path == '/' or not path.startswith('/') or os.path.realpath(path) != path:
            raise RuntimeError('unsafe mount point')
        detach(path)
    if list(windows_mounts(table.read_text())):
        raise RuntimeError('drive still present')
    for path in ('/mnt', '/run', '/home'):
        if os.path.realpath(path) != path:
            raise RuntimeError('unexpected symlink')
    for path in ('/mnt', '/run'):
        mount('-t', 'tmpfs', '-o', 'mode=0755,nosuid,nodev,noexec', 'tmpfs', path)
    # Restore only the resolver under the new, empty mount. Chrome gets its
    # own resolver in a further private namespace after the network fork.
    if target != dns:
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(contents)
        target.chmod(0o644)
    if dns.read_bytes() != contents:
        raise RuntimeError('resolver unavailable')
    init = Path('/init')
    if init.exists():
        if init.is_symlink() or not init.is_file():
            raise RuntimeError('unexpected interop helper')
        mount('--bind', '/dev/null', init)
    if init.is_file() or Path('/run/WSL').exists() or Path('/mnt/c').exists():
        raise RuntimeError('host integration visible')

    # Non-recursive bind keeps the profile, lock and venv at their original
    # paths while excluding other home files and nested mounts.
    stage = Path('/run/tailtomy-base')
    stage.mkdir(mode=0o700)
    mount('--bind', base, stage)
    mount('-t', 'tmpfs', '-o', 'mode=0755,nosuid,nodev', 'tmpfs', '/home')
    base.mkdir(parents=True)
    mount('--bind', stage, base)
    detach(stage)
    for folder in (home, home/'.local', home/'.local/share'):
        os.chown(folder, user.pw_uid, user.pw_gid)
        folder.chmod(0o700)
    if not (base/'venv/bin/selkies').is_file():
        raise RuntimeError('missing session environment')

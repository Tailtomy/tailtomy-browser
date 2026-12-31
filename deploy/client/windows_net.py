"""WSL only. The launcher already has a private mount namespace. Never
apply rules to the original network namespace, even on setup failure."""
import ipaddress
import json
import os
import pwd
import select
import socket
import subprocess
import sys
import tempfile

# Runs after dropping privileges. Only the owner can pass launch parameters
# over the inherited socket. EOF also closes Chrome when the player exits.
BROWSER = r'''
import json, os, select, subprocess, sys
if os.getuid() == 0:
    sys.exit(1)
data = json.loads(sys.stdin.buffer.readline(32768))
browser = subprocess.Popen(['/usr/bin/google-chrome-stable', *data['args']],
                            stdin=subprocess.DEVNULL, env=data['env'])
try:
    while browser.poll() is None:
        if select.select([sys.stdin], [], [], .5)[0]:
            break
finally:
    if browser.poll() is None:
        browser.terminate()
        try:
            browser.wait(timeout=5)
        except subprocess.TimeoutExpired:
            browser.kill()
            browser.wait()
'''


def wsl_rules(script, interfaces):
    # Include directly attached public subnets, even in mirrored mode.
    extra = []
    for link in interfaces:
        for a in link['addr_info']:
            if a['family'] == 'inet':
                net = ipaddress.IPv4Network((a['local'], a['prefixlen']), strict=False)
                extra.append(f'iptables -A OUTPUT -d {net} -j REJECT\n')
    end = 'iptables -A OUTPUT -o eth0 -j ACCEPT\n'
    if script.endswith('done\n') and '-P OUTPUT DROP' in script and 'eth0' not in script:
        return script  # Offline browser. No DNS or external interface exceptions.
    if not script.endswith(end):
        raise ValueError('invalid rules')
    return script[:-len(end)] + ''.join(extra) + end


def isolate(rules, user, control):
    original = os.stat('/proc/self/ns/net').st_ino
    os.unshare(os.CLONE_NEWNET | os.CLONE_NEWNS)
    if os.stat('/proc/self/ns/net').st_ino == original:
        raise RuntimeError('namespace unchanged')
    print("BOOT TAP", flush=True)
    control.sendall(b'N')
    if control.recv(1) != b'R':
        raise RuntimeError('network unavailable')
    print("BOOT RULES", flush=True)
    subprocess.run(['/bin/sh', '-ec', rules], check=True, stdin=subprocess.DEVNULL)
    # This mount exists only in Chrome's namespace. Preserve WSL DNS outside it.
    print("BOOT DNS", flush=True)
    with tempfile.NamedTemporaryFile(dir='/run') as f:
        f.write(b'nameserver 10.0.2.3\n')
        f.flush()
        os.fchmod(f.fileno(), 0o644)
        subprocess.run(['/usr/bin/mount', '--bind', f.name, '/etc/resolv.conf'], check=True)
    print("BOOT USER", flush=True)
    os.setgroups(graphics_groups(user))
    os.setgid(user.pw_gid)
    os.setuid(user.pw_uid)
    os.chdir(user.pw_dir)
    os.dup2(control.fileno(), 0)
    os.dup2(os.open(os.devnull, os.O_WRONLY), 1)
    control.sendall(b'G')
    os.execv('/usr/bin/python3', ['python3', '-I', '-c', BROWSER])


def run():
    print("BOOT NET", flush=True)
    name, session, screen, rules, display = sys.argv[1:]
    user = pwd.getpwnam(name)
    if user.pw_uid == 0:
        raise ValueError('invalid user')
    isolate_files(user)
    links = subprocess.check_output(['/usr/sbin/ip', '-j', '-4', 'addr', 'show'])
    rules = wsl_rules(rules, json.loads(links))
    parent, child = socket.socketpair()
    pid = os.fork()
    if not pid:
        parent.close()
        try:
            isolate(rules, user, child)
        finally:
            os._exit(1)
    child.close()
    parent.settimeout(12)
    if parent.recv(1) != b'N':
        raise RuntimeError('namespace failed')
    r, w = os.pipe()
    # slirp stays outside the private namespace and only configures its TAP.
    # Close its exit pipe on launcher death, even if cleanup is interrupted.
    exit_r, exit_w = os.pipe()
    with subprocess.Popen(['/usr/bin/slirp4netns', '--configure', '--disable-host-loopback',
                           '--enable-sandbox', '--enable-seccomp', '--ready-fd', str(w),
                           '--exit-fd', str(exit_r), str(pid), 'eth0'], pass_fds=(w, exit_r), stdin=subprocess.DEVNULL,
                          stdout=subprocess.DEVNULL) as slirp:
        os.close(exit_r)
        os.close(w)
        try:
            if not select.select([r], [], [], 10)[0] or not os.read(r, 1):
                raise RuntimeError('slirp failed')
            os.close(r)
            parent.sendall(b'R')
            if parent.recv(1) != b'G':
                raise RuntimeError('firewall failed')
            parent.settimeout(None)
            print("BOOT XVFB", flush=True)
            fd = parent.fileno()
            env = dict(os.environ, USER=name, LOGNAME=name, HOME=user.pw_dir, RBR_BROWSER_FD=str(fd))
            cmd = ['/usr/bin/xvfb-run', '-n', display, '-s', '-screen 0 '+screen+' -nolisten tcp',
                   user.pw_dir+'/.local/share/remote-browser-trial/venv/bin/python', '-c', session]
            with subprocess.Popen(cmd, cwd=user.pw_dir, env=env, user=user.pw_uid,
                                  group=user.pw_gid, extra_groups=graphics_groups(user),
                                  pass_fds=(fd,)) as worker:
                parent.close()
                while worker.poll() is None:
                    if slirp.poll() is not None:
                        print("BOOT TAP", flush=True)
                        worker.terminate()
                        break
                    try:
                        worker.wait(timeout=1)
                    except subprocess.TimeoutExpired:
                        pass
                return worker.wait()
        finally:
            parent.close()
            os.close(exit_w)
            slirp.terminate()
            os.waitpid(pid, 0)


if __name__ == '__main__':
    try:
        sys.exit(run())
    except Exception:
        sys.exit(1)

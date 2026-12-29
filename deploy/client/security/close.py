"""Close only the dedicated browser windows so its persistent profile is flushed."""
import ctypes as c
import os
from pathlib import Path
import socket
import subprocess
import time

os.environ.update(DISPLAY=':1', XAUTHORITY='/config/.XDG/Xauthority')
lock=Path('/config/rbr-profile/SingletonLock')
hostname, _, pid = os.readlink(lock).rpartition('-')
if hostname != socket.gethostname() or not pid.isdigit():
    raise SystemExit(1)
proc=Path('/proc')/pid
args=(proc/'cmdline').read_bytes().replace(bytes([0]),b' ').split()
if proc.stat().st_uid!=os.getuid() or (proc/'comm').read_text().strip()!='chromium' or b'--user-data-dir=/config/rbr-profile' not in args:
    raise SystemExit(1)
x=c.CDLL('libX11.so.6')
x.XOpenDisplay.restype=c.c_void_p
x.XInternAtom.restype=c.c_ulong
d=c.c_void_p(x.XOpenDisplay(None))
if not d:raise SystemExit(1)
class Message(c.Structure):
    _fields_=[('type',c.c_int),('serial',c.c_ulong),('send_event',c.c_int),('display',c.c_void_p),('window',c.c_ulong),('message_type',c.c_ulong),('format',c.c_int),('data',c.c_long*5),('pad',c.c_long*24)]
def prop(win, name):
    return subprocess.check_output(['xprop',*win,name],text=True,stderr=subprocess.DEVNULL).split()
for wid in prop(['-root'],'_NET_CLIENT_LIST'):
    if not wid.startswith('0x'): continue
    wid=wid.rstrip(',')
    if prop(['-id',wid],'_NET_WM_PID')[-1:]!=[pid]:continue
    msg=Message(type=33,display=d,window=int(wid,16),message_type=x.XInternAtom(d,b'WM_PROTOCOLS',0),format=32)
    msg.data[0]=x.XInternAtom(d,b'WM_DELETE_WINDOW',0)
    x.XSendEvent(d,c.c_ulong(msg.window),0,0,c.byref(msg))
x.XSync(d,0)
for i in range(60):
    if not lock.is_symlink():break
    time.sleep(.1)
print('closed',not lock.is_symlink())

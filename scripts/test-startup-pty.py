#!/usr/bin/env python3
"""Exercise the production opening and offline TUI using unpaired temporary homes."""
import fcntl
import json
import os
from pathlib import Path
import pty
import select
import signal
import struct
import subprocess
import tempfile
import termios
import time

binary = Path(__file__).resolve().parent.parent / 'dist/wp-cli'
results = []

def check(args, interrupt=False, expect_tui=False):
    with tempfile.TemporaryDirectory(prefix='wp-cli-pty-') as root:
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack('HHHH', 32, 120, 0, 0))
        before = termios.tcgetattr(slave)
        env = dict(os.environ, TERM='xterm-256color', HOME=root,
                   XDG_CONFIG_HOME=root+'/config', XDG_DATA_HOME=root+'/data',
                   XDG_CACHE_HOME=root+'/cache')
        env.pop('WP_CLI_NO_INTRO', None)
        env.pop('NO_COLOR', None)
        def terminal():
            os.setsid()
            fcntl.ioctl(0, termios.TIOCSCTTY, 0)
        started = time.monotonic()
        child = subprocess.Popen([str(binary), *args], stdin=slave, stdout=slave, stderr=slave, env=env, preexec_fn=terminal)
        data = bytearray()
        quit_sent = False
        interrupted = False
        try:
            while time.monotonic()-started < 8:
                if interrupt and not interrupted and time.monotonic()-started > .15:
                    child.send_signal(signal.SIGTERM)
                    interrupted = True
                if expect_tui and b'Ctrl+F' in data and not quit_sent:
                    os.write(master, b'\x11')
                    quit_sent = True
                ready, _, _ = select.select([master], [], [], .02)
                if ready:
                    data.extend(os.read(master, 65536))
                if child.poll() is not None:
                    break
            else:
                raise AssertionError('process did not finish')
            elapsed = time.monotonic()-started
            assert child.returncode == (1 if interrupt else 0), (args, child.returncode, data[-500:])
            assert termios.tcgetattr(slave) == before, 'terminal input mode not restored'
            if '--no-intro' not in args:
                assert b'\x1b[38;2;153;50;204m' in data, 'original colored frames absent'
                assert b'\x1b[?25h\x1b[?1049l' in data, 'opening did not restore screen'
                if not interrupt:
                    assert elapsed >= 1.25, 'opening ended early'
            if expect_tui:
                assert quit_sent, 'offline TUI did not open'
                if '--no-intro' not in args:
                    assert data.index(b'\x1b[?25h\x1b[?1049l') < data.index(b'Ctrl+F'), 'TUI preceded opening'
            elif not expect_tui:
                assert not any(Path(root).iterdir()), 'preview touched account files'
            results.append({'arguments': args, 'sigterm': interrupt, 'exit': child.returncode, 'seconds': round(elapsed, 3), 'restored_terminal': True})
        finally:
            if child.poll() is None:
                child.kill()
                child.wait()
            os.close(master)
            os.close(slave)

check(['--intro-only'])
check(['--intro-only'], interrupt=True)
check(['--offline'], expect_tui=True)
check(['--offline', '--no-intro'], expect_tui=True)
print(json.dumps(results, indent=2))

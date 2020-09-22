# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""
Python wrapper for ExeDUTCommand API.
"""
import fileinput
import json
import os
import signal
import sys

SIGNAL_LIST = ['SIGABRT', 'SIGALRM', 'SIGBUS', 'SIGCHLD', 'SIGCLD', 'SIGCONT', 'SIGFPE',
    'SIGHUP', 'SIGILL', 'SIGINT', 'SIGIO', 'SIGIOT', 'SIGPIPE', 'SIGPOLL',
    'SIGPROF', 'SIGPWR', 'SIGQUIT', 'SIGRTMAX', 'SIGRTMIN', 'SIGSEGV', 'SIGSYS',
    'SIGTERM', 'SIGTRAP', 'SIGTSTP', 'SIGTTIN', 'SIGTTOU', 'SIGURG', 'SIGUSR1', 'SIGUSR2',
    'SIGVTALRM', 'SIGWINCH', 'SIGXCPU', 'SIGXFSZ']
STDIN = 0
STDIN_FILE = '/tmp/stdin'

def run_command(request):
    env = {
        'TERM': 'dumb',
        'PATH': '/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/opt/bin',
        'USER': 'root',
        'HOME': '/root',
        'LANG': 'en_US.UTF-8',
        'PWD': '/root',
    }

    cmd = request['command']
    args = [cmd] + request.get('args', [])
    os.umask(0)

    # Reset all signals to default disposition.
    for s in SIGNAL_LIST:
        signal.signal(getattr(signal, s), signal.SIG_DFL)

    signal.pthread_sigmask(signal.SIG_UNBLOCK, signal.valid_signals())

    if request.get('stdin'):
        if os.path.exists(STDIN_FILE):
            os.remove(STDIN_FILE)

        with open(STDIN_FILE, 'w') as f:
            f.write(request.get(stdin))

        with open(STDIN_FILE, 'r') as f:
            os.dup2(f, STDIN)
    os.execvpe(cmd, args, env=env)


if __name__ == "__main__":
    request = ''
    for line in fileinput.input():
        request += line
    run_command(json.loads(request))

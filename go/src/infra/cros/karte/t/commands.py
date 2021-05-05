# Copyright 2021 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import shlex
import signal
import atexit
import subprocess
import time
import urllib

def s(item):
    return str(item, "utf8", errors="replace")

def urlopen(*args, **kwargs):
    return urllib.request.urlopen(*args, **kwargs)

def sleep(seconds):
    return time.sleep(seconds)

def system(cmd):
    return os.system(cmd)

def check_project_root():
    check("test -f ./GNUmakefile")
    check("test -f ./cmd/karteserver/karteserver")

def check(cmd):
    return subprocess.check_call(["/bin/bash", "-o", "pipefail", "-c", cmd])

def _join_cmd(args):
    return " ".join(shlex.quote(arg) for arg in args if arg is not None)

def background(args, silent=True, timeout=60):
    if isinstance(args, (str, bytes)):
        args = [args]
    suffix = None
    if silent:
        suffix = "1>/dev/null 2>/dev/null"
    command = _join_cmd(["timeout", f"{timeout}s"] + args)
    if suffix:
        command = f"{command} {suffix}"
    try:
        cpid = os.fork()
    except OSError:
        return None
    if cpid == 0:
        os.execv("/bin/bash", ["/bin/bash", "-o", "pipefail", "-c", command])
    else:
        def cleanup(pid):
            os.kill(pid, signal.SIGTERM)
            sleep(1)
        atexit.register(cleanup, cpid)
        return cpid

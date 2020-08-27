import json
import os
import signal
import sys

SIGNAL_LIST = ['SIGABRT', 'SIGALRM', 'SIGBUS', 'SIGCHLD', 'SIGCLD', 'SIGCONT', 'SIGFPE',
    'SIGHUP', 'SIGILL', 'SIGINT', 'SIGIO', 'SIGIOT', 'SIGPIPE', 'SIGPOLL',
    'SIGPROF', 'SIGPWR', 'SIGQUIT', 'SIGRTMAX', 'SIGRTMIN', 'SIGSEGV', 'SIGSYS',
    'SIGTERM', 'SIGTRAP', 'SIGTSTP', 'SIGTTIN', 'SIGTTOU', 'SIGURG', 'SIGUSR1', 'SIGUSR2',
    'SIGVTALRM', 'SIGWINCH', 'SIGXCPU', 'SIGXFSZ' , 'SIG_IGN']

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

    os.execvpe(cmd, args, env=env)


if __name__ == "__main__":
    run_command(json.loads(sys.argv[-1]))

#!/usr/bin/env python3
"""Installs plugins/trysm-codex in an isolated Codex and says whether Codex takes what it holds.

    python3 -I docs/playbook/works/trysm-codex/checks/plugin.py

Linux, with codex, node and a bwrap that can unshare the network on PATH (BWRAP=<path> chooses
another). It makes a marketplace in a new temporary folder with a copy of the plugin, installs it with
`codex plugin marketplace add` and `codex plugin add trysm@trysm`, and asks `codex app-server` for
`hooks/list` and `skills/list`. Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own in
that folder and no network. It exits 1 unless the installed tree equals the repository's, Codex gives no
warning and no error, the hooks listed are exactly those of hooks/shell.json and hooks/engine.json, and
the skills listed as trysm:<name> are the folders of skills/ with a SKILL.md, less _shared, permissions,
presets and update. The temporary folder is left in place; its path is printed.
"""
import collections
import hashlib
import json
import os
import pathlib
import queue
import re
import shutil
import subprocess
import sys
import tempfile
import threading

REPO = pathlib.Path(__file__).resolve().parents[5]
PLUGIN = REPO / 'plugins/trysm-codex'
NOT_SKILLS = {'_shared', 'permissions', 'presets', 'update'}
WAIT = 120  # seconds, for each command and each answer
BWRAP = os.environ.get('BWRAP') or shutil.which('bwrap')
CODEX, NODE = shutil.which('codex'), shutil.which('node')


def fail(what):
    sys.exit(f'plugin.py: {what}')


def tree(root):
    return {str(p.relative_to(root)): (p.is_symlink(), hashlib.sha256(p.read_bytes()).hexdigest(),
                                       bool(p.stat().st_mode & 0o100))
            for p in root.rglob('*') if p.is_file()}


class Codex:
    def __init__(self, t):
        self.t = t
        for d in ('bin', 'home', 'codex', 'claude', 'work'):
            (t / d).mkdir(exist_ok=True)  # live.py uses its folder again
        for link, target in (('bin/node', NODE), ('bin/codex', CODEX)):
            (t / link).unlink(missing_ok=True)
            (t / link).symlink_to(target)
        self.env = {'PATH': f'{t}/bin:/usr/bin:/bin', 'HOME': str(t / 'home'), 'CODEX_HOME': str(t / 'codex'),
                    'CLAUDE_CONFIG_DIR': str(t / 'claude'), 'GIT_SSH_COMMAND': 'false'}
        self.bwrap = [BWRAP, '--unshare-net', '--die-with-parent', '--unshare-pid', '--dev-bind', '/', '/',
                      '--proc', '/proc', '--']

    def run(self, *args):
        """The warnings and errors that `codex args` printed."""
        r = subprocess.run([*self.bwrap, 'codex', *args], env=self.env, cwd=self.t / 'work',
                           stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=WAIT)
        if r.returncode:
            fail(f'codex {" ".join(args)}: exit {r.returncode}: {r.stderr}')
        # Codex says this of any CODEX_HOME under the temporary folder.
        return [x for x in (r.stdout + r.stderr).splitlines()
                if re.search(r'(?i)\b(warn|warning|error)\b', x) and 'helper binaries' not in x]

    def ask(self, *methods):
        """The answer of one app-server to each method for the work folder, and the warnings it sent."""
        log = self.t / 'app-server.stderr'
        with log.open('w') as stderr:
            p = subprocess.Popen([*self.bwrap, 'codex', 'app-server'], env=self.env, cwd=self.t / 'work', text=True,
                                 stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=stderr)
        received = queue.Queue()

        def read():
            for line in p.stdout:
                received.put(line)
            received.put(None)

        threading.Thread(target=read, daemon=True).start()
        warnings, answers = [], []

        def send(message):
            p.stdin.write(json.dumps(message) + '\n')
            p.stdin.flush()

        def receive(what):
            """The next message, None at the end of the output; a warning is kept on the way."""
            try:
                line = received.get(timeout=WAIT)
            except queue.Empty:
                fail(f'{what}: nothing from app-server in {WAIT} seconds; its stderr is in {log}')
            if line is None:
                return None
            try:
                m = json.loads(line)
            except ValueError:
                fail(f'{what}: app-server wrote a line that is not JSON: {line!r}')
            if m.get('method') in ('warning', 'configWarning', 'error'):
                text = json.dumps(m.get('params'))
                if 'helper binaries' not in text:
                    warnings.append(text)
            return m

        def call(i, method, params):
            send({'id': i, 'method': method, 'params': params})
            while True:
                m = receive(method)
                if m is None:
                    fail(f'{method}: app-server ended: {log.read_text()}')
                if m.get('id') == i and 'method' not in m:
                    if 'error' in m:
                        fail(f'{method}: {m["error"]}')
                    return m['result']

        try:
            call(0, 'initialize', {'clientInfo': {'name': 'plugin-check', 'version': '0'},
                                   'capabilities': {'experimentalApi': True}})
            send({'method': 'initialized'})
            for i, method in enumerate(methods, 1):
                answers.append(call(i, method, {'cwds': [str(self.t / 'work')]})['data'][0])
            p.stdin.close()
            while receive('the end') is not None:  # a warning may come after the last answer
                pass
            p.wait(timeout=WAIT)
        finally:
            p.kill()
        return answers, warnings


def hook_key(event, matcher, command):
    return event.lower(), matcher or '', command


def main():
    if len(sys.argv) != 1:
        fail('takes no argument')
    if not (BWRAP and CODEX and NODE):
        fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-plugin-check-'))
    print('temporary folder:', t)
    market = t / 'market'
    shutil.copytree(PLUGIN, market / 'plugins/trysm-codex', symlinks=True)
    (market / '.agents/plugins').mkdir(parents=True)
    (market / '.agents/plugins/marketplace.json').write_text(json.dumps(
        {'name': 'trysm', 'owner': {'name': 'trysm'},
         'plugins': [{'name': 'trysm', 'source': './plugins/trysm-codex'}]}))

    codex = Codex(t)
    problems = codex.run('plugin', 'marketplace', 'add', str(market))
    problems += codex.run('plugin', 'add', 'trysm@trysm')

    installed = list((t / 'codex/plugins/cache/trysm/trysm').glob('*'))
    if len(installed) != 1:
        fail(f'installed folders: {installed}')
    want_tree, got_tree = tree(PLUGIN), tree(installed[0])
    problems += [f'installed tree differs at {x}' for x in sorted(want_tree.keys() | got_tree.keys())
                 if want_tree.get(x) != got_tree.get(x)]

    (hooks, skills), warnings = codex.ask('hooks/list', 'skills/list')
    problems += warnings
    problems += [f'hooks/list: {x}' for x in hooks['warnings'] + hooks['errors']]
    problems += [f'skills/list: {x}' for x in skills.get('warnings', []) + skills['errors']]

    # Codex lists a command with the two folders of the plugin already put in it.
    folders = {'${CLAUDE_PLUGIN_ROOT}': str(installed[0]),
               '${CLAUDE_PLUGIN_DATA}': str(t / 'codex/plugins/data/trysm-trysm')}

    def listed(command):
        for variable, folder in folders.items():
            command = command.replace(variable, folder)
        return command

    want = collections.Counter(
        hook_key(event, entry.get('matcher'), listed(hook['command']))
        for name in ('shell', 'engine')
        for event, entries in json.loads((PLUGIN / f'hooks/{name}.json').read_text())['hooks'].items()
        for entry in entries for hook in entry['hooks'])
    got = collections.Counter(hook_key(h['eventName'], h.get('matcher'), h['command'])
                              for h in hooks['hooks'] if h['source'] == 'plugin')
    if not want:
        problems.append('the two hooks files hold no hook')
    problems += [f'hook not listed: {x}' for x in (want - got).elements()]
    problems += [f'hook listed and in no file: {x}' for x in (got - want).elements()]

    want_skills = sorted(p.parent.name for p in PLUGIN.glob('skills/*/SKILL.md') if p.parent.name not in NOT_SKILLS)
    got_skills = sorted(s['name'].removeprefix('trysm:') for s in skills['skills'] if s['name'].startswith('trysm:'))
    if not want_skills or got_skills != want_skills:
        problems.append(f'skills listed, not expected: {sorted(set(got_skills) - set(want_skills))}; '
                        f'expected, not listed: {sorted(set(want_skills) - set(got_skills))}; '
                        f'{len(got_skills)} listed, {len(want_skills)} expected')

    print(f'{len(got_tree)} files installed, {sum(got.values())} hooks and {len(got_skills)} skills listed')
    for x in problems:
        print('plugin.py:', x)
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

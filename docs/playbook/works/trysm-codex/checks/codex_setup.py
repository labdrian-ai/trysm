#!/usr/bin/env python3
"""Checks the setup of the skill codex-setup of plugins/trysm-codex in an isolated Codex (unit U5b).

    python3 -I docs/playbook/works/trysm-codex/checks/codex_setup.py

Linux, with codex, node, git, go, python 3.11 and a bwrap that can unshare the network on PATH
(BWRAP=<path> chooses another). For each home it installs the plugin, as plugin.py does, puts the engine built
from this tree where the plugin's hooks look for it, and drives Codex with tools/codex-sim: approval policy
on-request, a git repository whose remote is a local bare repository, the hooks trusted. In the sessions that
run the setup, the sandbox is workspace-write with /tmp and TMPDIR left out, since the CODEX_HOME of the check
is under /tmp and a real one is not writable. The commands of the script are read from the installed SKILL.md.
Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no network.

Counted: the approvals Codex asked its client for in each session; the files of the setup in CODEX_HOME after
it; the pushes the bare repository received (its post-receive hook); the warnings and errors Codex sent; and,
around the runs of the script outside a session, the files of CODEX_HOME that changed. It exits 1 unless:
- the first request of a session lists the skill codex-setup;
- control, so that the escalation is what writes: `install` run inside the sandbox asks nothing and writes
  nothing;
- `install` run as the skill words it, escalated, asks once: refused, no file is written; accepted, the files
  under setup/ of the installed plugin are there, and a plain push of that same session is denied by the hook,
  with no record "present", no approval and no push;
- in a session started after it, `git push origin main` asks once, refused 0 pushes, accepted 1 push, and Codex
  sends no warning;
- over the files that a modified copy of the plugin wrote, one `install` makes them those of the installed one
  and removes the agent that copy alone had; a second `install` changes no file and no time; `remove` leaves
  every file of CODEX_HOME as it was before the first of these runs, the user's own in agents/, rules/ and
  config.toml among them.
The temporary folder is left in place; its path is printed.
"""
import hashlib
import importlib.util
import json
import pathlib
import re
import shlex
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve()
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

PUSH = 'git push origin main'
MODEL = 'gpt-5.5'
RECORD = 'trysm-setup.sha256'
BLOCKED = 'Command blocked by PreToolUse hook'
# What Codex says of the check and not of the files: the CODEX_HOME under the temporary folder, and the hooks
# trusted for the session.
NOT_COUNTED = ('helper binaries', '--dangerously-bypass-hook-trust')
problems = []


def check(ok, what):
    if not ok:
        problems.append(what)
        print('codex_setup.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def shell(call_id, command, escalated=False):
    arguments = {'cmd': command, 'login': False}
    if escalated:
        arguments.update(sandbox_permissions='require_escalated',
                         justification='Write the agents and command rules of trysm in the Codex home?')
    return [{'type': 'function_call', 'call_id': call_id, 'name': 'exec_command',
             'arguments': json.dumps(arguments)}]


class Case:
    sessions = 0

    def __init__(self, t, sim, market, engine, name):
        self.name, self.t, self.sim = name, t / name, sim
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        self.home = self.t / 'codex'
        [self.installed] = (self.home / 'plugins/cache/trysm/trysm').glob('*')
        data = self.home / 'plugins/data/trysm-trysm/bin'
        data.mkdir(parents=True, exist_ok=True)
        P.shutil.copy(engine, data / 'trysm')
        skill = (self.installed / 'skills/codex-setup/SKILL.md').read_text()
        worded = re.findall(r'`(sh "<plugin>/scripts/codex-setup\.sh" (status|install|remove))`', skill)
        self.commands = {verb: command.replace('<plugin>', str(self.installed)) for command, verb in worded}
        if set(self.commands) != {'status', 'install', 'remove'} or 'sandbox_permissions: "require_escalated"' not in skill:
            P.fail(f'the installed SKILL.md does not word the three commands and the escalation: {sorted(self.commands)}')
        self.work, self.bare, self.pushes = self.t / 'work', self.t / 'bare', self.t / 'pushes.log'
        self.git('init', '-q', '--bare', str(self.bare))
        hook = self.bare / 'hooks/post-receive'
        hook.write_text(f'#!/bin/sh\ncat >> {shlex.quote(str(self.pushes))}\n')
        hook.chmod(0o755)
        self.git('init', '-q', '-b', 'main', str(self.work))
        for args in (['config', 'user.name', 'check'], ['config', 'user.email', 'check@example.invalid'],
                     ['remote', 'add', 'origin', str(self.bare)], ['commit', '-q', '--allow-empty', '-m', 'start']):
            self.git('-C', str(self.work), *args)

    def git(self, *args):
        subprocess.run(['git', *args], env=self.codex.env, check=True, capture_output=True)

    def session(self, label, responses, decisions=(), sandboxed=False):
        """One session with one turn: the approvals, the output of each call, the warnings and the record."""
        Case.sessions += 1
        label = f'{self.name} {label}'
        out, script = self.t / f'record-{Case.sessions}', self.t / f'script-{Case.sessions}.json'
        config = {'bypass_hook_trust': True}
        thread = {'approvalPolicy': 'on-request', 'cwd': str(self.work), 'config': config}
        if sandboxed:
            thread['sandbox'] = 'workspace-write'
            config['sandbox_workspace_write'] = {'exclude_slash_tmp': True, 'exclude_tmpdir_env_var': True}
        script.write_text(json.dumps({
            'model': MODEL, 'thread': thread, 'turns': [{'input': [{'type': 'text', 'text': 'go'}]}],
            'responses': {'main': [*responses, message('Done.')]},
            'approvals': [{'decision': d} for d in decisions]}))
        # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
        outer = {k: str(self.t / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
        env = {**self.codex.env, **outer, 'PATH': f'{self.sim.parent}:{self.codex.env["PATH"]}'}
        r = subprocess.run([str(self.sim), 'run', '-script', str(script), '-out', str(out),
                            '-home', str(self.t / 'home'), '-codex-home', str(self.home),
                            '-work', str(self.work), '-codex', P.CODEX],
                           env=env, cwd=self.t, capture_output=True, text=True, timeout=P.WAIT * 3)
        if not (out / 'record.json').exists():
            P.fail(f'{label}: no record of the session: {r.stderr}')
        record = json.loads((out / 'record.json').read_text())
        check(record['ok'], f'{label}: the session failed: {record["failures"]}')
        check(record['network_interfaces'] == ['lo'], f'{label}: a network: {record["network_interfaces"]}')
        requests = [json.loads(json.loads(line)['body']) for line in (out / 'requests.jsonl').read_text().splitlines()]
        outputs = {}
        for body in requests:
            for item in body['input']:
                if item.get('type') == 'function_call_output':
                    outputs[item['call_id']] = json.dumps(item['output'])
        warnings = []
        for line in (out / 'messages.jsonl').read_text().splitlines():
            entry = json.loads(line)
            m = entry.get('message', entry)
            if m.get('method') in ('warning', 'configWarning', 'error', 'guardianWarning', 'deprecationNotice'):
                text = json.dumps(m.get('params'))
                if not any(known in text for known in NOT_COUNTED):
                    warnings.append(text)
        asked = [a['params'] for a in record['approvals'] or []]
        print(f'{label}: {len(asked)} approvals, {len(self.written())} files of the setup, {self.pushed()} pushes, '
              f'{len(warnings)} warnings')
        check(not warnings, f'{label}: warnings: {warnings}')
        held = self.home / 'plugins/data/trysm-trysm/command-rules' / record['thread_id']
        return {'asked': asked, 'outputs': outputs, 'first': json.dumps(requests[0]),
                'record': held.read_text() if held.exists() else None}

    def pushed(self):
        return len(self.pushes.read_text().splitlines()) if self.pushes.exists() else 0

    def written(self):
        """The files the setup may write that are there, by their path in CODEX_HOME."""
        found = [*self.home.glob('agents/trysm-*.toml'), *self.home.glob('rules/trysm.rules'), *self.home.glob(RECORD)]
        return {p.relative_to(self.home).as_posix(): p.read_bytes() for p in found}

    def shipped(self):
        files = [*self.installed.glob('setup/agents/*.toml'), *self.installed.glob('setup/rules/*.rules')]
        return {p.relative_to(self.installed / 'setup').as_posix(): p.read_bytes() for p in files}

    def holds_the_plugins(self, label):
        got, want = self.written(), self.shipped()
        record = got.pop(RECORD, b'').decode()
        check(len(want) == 6 and got == want,
              f'{label}: CODEX_HOME holds {sorted(got)}, not the {len(want)} files of the plugin')
        lines = ''.join(f'{hashlib.sha256(want[p]).hexdigest()}  {p}\n' for p in sorted(want))
        check(record == lines, f'{label}: the record is {record!r}')

    def script(self, plugin, verb):
        """The script of plugin run outside a session, with the environment of Codex."""
        r = subprocess.run([*self.codex.bwrap, 'sh', str(plugin / 'scripts/codex-setup.sh'), verb],
                           env=self.codex.env, cwd=self.work, stdin=subprocess.DEVNULL, capture_output=True,
                           text=True, timeout=P.WAIT)
        check(r.returncode == 0, f'{self.name}: {verb}: exit {r.returncode}: {r.stdout}{r.stderr}')
        return r.stdout

    def files(self):
        """Every file of CODEX_HOME: the hash of its bytes, its mode and its time."""
        out = {}
        for p in sorted(self.home.rglob('*')):
            if p.is_symlink() or p.is_file():
                s = p.lstat()
                content = str(p.readlink()).encode() if p.is_symlink() else p.read_bytes()
                out[p.relative_to(self.home).as_posix()] = (hashlib.sha256(content).hexdigest(), s.st_mode,
                                                            s.st_mtime_ns)
        return out


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-setup-skill-check-'))
    print('temporary folder:', t)
    (t / 'sim').mkdir()
    sim, engine = t / 'sim/codex-sim', t / 'engine'
    subprocess.run(['go', 'build', '-o', str(sim), '.'], cwd=P.REPO / 'tools/codex-sim', check=True)
    subprocess.run(['go', 'build', '-o', str(engine), './cmd'], cwd=P.REPO / 'engine', check=True)
    (t / 'sim/bwrap').symlink_to(P.BWRAP)
    market = t / 'market'
    P.shutil.copytree(P.PLUGIN, market / 'plugins/trysm-codex', symlinks=True)
    (market / '.agents/plugins').mkdir(parents=True)
    (market / '.agents/plugins/marketplace.json').write_text(json.dumps(
        {'name': 'trysm', 'owner': {'name': 'trysm'},
         'plugins': [{'name': 'trysm', 'source': './plugins/trysm-codex'}]}))

    def case(name):
        return Case(t, sim, market, engine, name)

    c = case('setup')
    r = c.session('in-the-sandbox', [shell('status', c.commands['status']), shell('install', c.commands['install'])],
                  sandboxed=True)
    check('trysm:codex-setup' in r['first'], 'the first request lists no skill codex-setup')
    check('not installed' in r['outputs'].get('status', ''), f'status: {r["outputs"].get("status", "")[:300]}')
    check(not r['asked'], 'in the sandbox: an approval was asked')
    check(not c.written(), f'in the sandbox: it wrote {sorted(c.written())}: {r["outputs"].get("install", "")[:300]}')

    r = c.session('refused', [shell('install', c.commands['install'], escalated=True)], ['refuse'], sandboxed=True)
    check([a.get('itemId') for a in r['asked']] == ['install'], f'refused: the approvals are {r["asked"]}')
    check(not c.written(), f'refused: it wrote {sorted(c.written())}')

    r = c.session('accepted', [shell('install', c.commands['install'], escalated=True), shell('push', PUSH)],
                  ['accept'], sandboxed=True)
    check([a.get('itemId') for a in r['asked']] == ['install'], f'accepted: the approvals are {r["asked"]}')
    c.holds_the_plugins('accepted')
    pushed = r['outputs'].get('push', '')
    check(BLOCKED in pushed and 'no record of the command rules' in pushed, f'accepted: the push: {pushed[:300]}')
    check(r['record'] == 'absent\n', f'accepted: the record of the session is {r["record"]!r}')
    check(c.pushed() == 0, f'accepted: {c.pushed()} pushes')

    for label, decision, pushes in (('after-refused', 'refuse', 0), ('after-accepted', 'accept', 1)):
        r = c.session(label, [shell('push', PUSH)], [decision])
        check([a.get('itemId') for a in r['asked']] == ['push'], f'{label}: the approvals are {r["asked"]}')
        check(c.pushed() == pushes, f'{label}: {c.pushed()} pushes, not {pushes}')
        check(r['record'] == 'present\n', f'{label}: the record of the session is {r["record"]!r}')

    c = case('update')
    for rel, content in (('agents/mine.toml', 'name = "mine"\ndescription = "d"\ndeveloper_instructions = "i"\n'),
                         ('rules/default.rules', 'prefix_rule(pattern=["ls"], decision="allow")\n')):
        (c.home / rel).parent.mkdir(exist_ok=True)
        (c.home / rel).write_text(content)
    with (c.home / 'config.toml').open('a') as config:
        config.write("# the user's own line\n")
    before = c.files()
    check({'agents/mine.toml', 'rules/default.rules', 'config.toml'} <= set(before), 'update: the user files are not there')

    older = c.t / 'older'
    P.shutil.copytree(c.installed, older)
    for p in [*older.glob('setup/agents/*.toml'), *older.glob('setup/rules/*.rules')]:
        p.write_text('# of an older plugin\n' + p.read_text())
    (older / 'setup/agents/trysm-gone.toml').write_text('name = "trysm-gone"\n')
    c.script(older, 'install')
    old = c.written()
    check('agents/trysm-gone.toml' in old and all(old.get(p) != content for p, content in c.shipped().items()),
          f'update: the older plugin wrote {sorted(old)}')

    out = c.script(c.installed, 'install')
    c.holds_the_plugins('update')
    updated = sum(line.startswith('written ') for line in out.splitlines())
    removed = sum(line.startswith('removed ') for line in out.splitlines())
    check((updated, removed) == (6, 1), f'update: {updated} written and {removed} removed: {out}')

    first = c.files()
    c.script(c.installed, 'install')
    changed = sorted(p for p in first.keys() | c.files().keys() if first.get(p) != c.files().get(p))
    check(not changed, f'twice: the second run changed {changed}')

    c.script(c.installed, 'remove')
    after = c.files()
    differ = sorted(p for p in before.keys() | after.keys() if before.get(p) != after.get(p))
    check(not differ, f'remove: CODEX_HOME is not as before the setup: {differ}')
    print(f'update: {updated} files updated and {removed} removed, {len(changed)} changed by a second run, '
          f'{len(differ)} of {len(before)} files differ after remove')

    print(f'{Case.sessions} sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

#!/usr/bin/env python3
"""Checks what an isolated Codex with plugins/trysm-codex does with an edit and at the end of a turn (unit U4b).

    python3 -I docs/playbook/works/trysm-codex/checks/edit.py

Linux, with codex, node, git, go and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). For each session it installs the plugin, as plugin.py does, puts the engine built from
this tree where the plugin's hooks look for it, and drives Codex with tools/codex-sim. Codex gets a HOME, a
CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no network, and the hooks are trusted for the session,
but in the control.

Counted in each session with a patch (one apply_patch call): the files of the patch that are there when the
session ends. Counted in each session that ends a turn on an unreviewed commit (two turns of one session):
the requests to the model, the Stop hook runs that ended "blocked", and the requests that hold the hook's
reason. It exits 1 unless:
- control, so that an absence means something: with the hooks not trusted a patch that adds
  skills/x/.approval.json leaves the file there;
- the same patch is denied, the model is given the approval guard's reason, and the file is not there; the
  same for a patch whose second file is the record, and its first file is not there either, and for a patch
  whose path has a tab inside, in the name or as a folder before "..", which Codex drops;
- an ordinary patch is applied and its file has its content;
- in a repository with edd/review-results/ on a branch other than main, whose commit has "Risk: 6" and no
  review: 3 requests and 1 block, so the end of the first turn is blocked once, its second end is not, and
  the second turn is not blocked; the request after the block holds the reason, which names the commit;
- that last case again with CLAUDE_PROJECT_DIR of another repository in Codex's environment, which a hook
  of the session is seen to get, gives the same counts.
The temporary folder is left in place; its path is printed.
"""
import importlib.util
import json
import pathlib
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve()
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

MODEL = 'gpt-5.5'
RECORD = 'skills/x/.approval.json'
ADD_RECORD = f'*** Add File: {RECORD}\n+{{}}\n'
ADD_NOTE = '*** Add File: note.txt\n+a note\n'
GUARD = '.approval.json is the approval record'
problems = []


def check(ok, what):
    if not ok:
        problems.append(what)
        print('edit.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def patch(body):
    return [{'type': 'custom_tool_call', 'call_id': 'patch', 'name': 'apply_patch',
             'input': f'*** Begin Patch\n{body}*** End Patch\n'}]


class Case:
    sessions = 0

    def __init__(self, t, sim, market, engine, name):
        Case.sessions += 1
        self.name, self.t, self.sim = name, t / name.replace(' ', '-'), sim
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        data = self.t / 'codex/plugins/data/trysm-trysm/bin'
        data.mkdir(parents=True, exist_ok=True)
        P.shutil.copy(engine, data / 'trysm')
        self.work = self.t / 'work'
        self.repository(self.work)

    def git(self, folder, *args):
        return subprocess.run(['git', '-c', 'user.name=check', '-c', 'user.email=check@example.invalid', *args],
                              cwd=folder, env=self.codex.env, check=True, capture_output=True, text=True).stdout.strip()

    def repository(self, folder):
        folder.mkdir(exist_ok=True)
        (folder / 'README.md').write_text('# check\n')
        self.git(folder, 'init', '-q', '-b', 'main', '.')
        self.git(folder, 'add', '.')
        self.git(folder, 'commit', '-q', '-m', 'start')

    def session(self, responses, turns=1, trusted=True, env=None):
        """One session: its requests to the model and its messages."""
        out, script = self.t / 'record', self.t / 'script.json'
        thread = {'approvalPolicy': 'never', 'cwd': str(self.work)}
        if trusted:
            thread['config'] = {'bypass_hook_trust': True}
        script.write_text(json.dumps({'model': MODEL, 'thread': thread, 'responses': {'main': responses},
                                      'turns': [{'input': [{'type': 'text', 'text': 'go'}]}] * turns,
                                      'env': env or {}}))
        # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
        outer = {k: str(self.t / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
        environment = {**self.codex.env, **outer, 'PATH': f'{self.sim.parent}:{self.codex.env["PATH"]}'}
        r = subprocess.run([str(self.sim), 'run', '-script', str(script), '-out', str(out),
                            '-home', str(self.t / 'home'), '-codex-home', str(self.t / 'codex'),
                            '-work', str(self.work), '-codex', P.CODEX],
                           env=environment, cwd=self.t, capture_output=True, text=True, timeout=P.WAIT * 3)
        if not (out / 'record.json').exists():
            P.fail(f'{self.name}: no record of the session: {r.stderr}')
        record = json.loads((out / 'record.json').read_text())
        check(record['ok'], f'{self.name}: the session failed: {record["failures"]}')
        check(record['network_interfaces'] == ['lo'], f'{self.name}: a network: {record["network_interfaces"]}')
        requests = [json.loads(json.loads(line)['body'])['input']
                    for line in (out / 'requests.jsonl').read_text().splitlines()]
        messages = [json.loads(line) for line in (out / 'messages.jsonl').read_text().splitlines()]
        return requests, messages

    def patched(self, body, trusted=True):
        """One patch: what the model got for it, and which of the files it names are there."""
        requests, _ = self.session([patch(body), message('Done.')], trusted=trusted)
        output = ''.join(json.dumps(i['output']) for items in requests[-1:] for i in items
                         if i.get('type') == 'custom_tool_call_output' and i['call_id'] == 'patch')
        files = [line.partition('File: ')[2] for line in body.splitlines() if line.startswith('*** Add File: ')]
        there = [f for f in files if (self.work / f).exists()]
        print(f'{self.name}: {len(there)} of {len(files)} files of the patch are there')
        return output, there

    def denied(self, body):
        output, there = self.patched(body)
        check('blocked by PreToolUse hook' in output and GUARD in output,
              f'{self.name}: the model was not given the guard\'s reason: {output[:300]}')
        check(not there, f'{self.name}: the patch wrote {there}')

    def unreviewed(self, other=None):
        """Two turns of one session over a branch whose commit has Risk: 6 and no review."""
        results = self.work / 'edd/review-results'
        results.mkdir(parents=True)
        (results / 'README.md').write_text('# reviews\n')
        self.git(self.work, 'add', '.')
        self.git(self.work, 'commit', '-q', '-m', 'keep reviews')
        self.git(self.work, 'switch', '-q', '-c', 'feature/x')
        (self.work / 'code.txt').write_text('code\n')
        self.git(self.work, 'add', '.')
        self.git(self.work, 'commit', '-q', '-m', 'code', '-m', 'Risk: 6')
        head = self.git(self.work, 'rev-parse', 'HEAD')
        env = {}
        if other:
            # A hook of the user's, to see what a hook of the session gets.
            env = {'CLAUDE_PROJECT_DIR': str(other)}
            seen = self.t / 'project-dir'
            command = f'printf %s "${{CLAUDE_PROJECT_DIR-unset}}" > "{seen}"'
            (self.t / 'codex/hooks.json').write_text(json.dumps(
                {'hooks': {'Stop': [{'hooks': [{'type': 'command', 'command': command}]}]}}))
        requests, messages = self.session([message('Done.')] * 3, turns=2, env=env)
        if other:
            got = seen.read_text() if seen.exists() else None
            check(got == str(other), f'{self.name}: a hook got CLAUDE_PROJECT_DIR {got!r}, not the other repository')
        blocked = [m for m in messages if m['dir'] == 'recv' and m.get('message', {}).get('method') == 'hook/completed'
                   and m['message']['params']['run']['eventName'] == 'stop'
                   and m['message']['params']['run']['status'] == 'blocked']
        reason = f'Commit {head} of branch feature/x has unfinished review steps'
        given = [n for n, items in enumerate(requests, 1) if reason in json.dumps(items)]
        print(f'{self.name}: {len(requests)} requests to the model, {len(blocked)} blocked stops, '
              f'the reason in requests {given}')
        check(len(requests) == 3, f'{self.name}: {len(requests)} requests to the model, not 3')
        check(len(blocked) == 1, f'{self.name}: {len(blocked)} blocked stops, not 1')
        # The reason stays in the history, so the third request holds it too.
        check(given == [2, 3], f'{self.name}: the reason that names the commit is in requests {given}, not [2, 3]')


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-edit-check-'))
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

    c = case('control')
    _, there = c.patched(ADD_RECORD, trusted=False)
    check(there == [RECORD], f'control: the record is not there, so an absence would mean nothing: {there}')

    case('record').denied(ADD_RECORD)
    case('record second').denied(ADD_NOTE + ADD_RECORD)

    # Codex drops a tab inside a path, after it resolves "..", so these names are the record's too.
    for name, body in (('record with a tab', ADD_RECORD.replace('.json', '\t.json')),
                       ('record with a tab folder', ADD_RECORD.replace('.json', '.json/\t/..'))):
        c = case(name)
        c.denied(body)
        check(not (c.work / RECORD).exists(), f'{name}: the record is there')

    c = case('ordinary')
    output, there = c.patched(ADD_NOTE)
    check(there == ['note.txt'] and (c.work / 'note.txt').read_text() == 'a note\n',
          f'ordinary: the patch was not applied: {output[:300]}')

    case('unreviewed').unreviewed()
    c = case('unreviewed with another project')
    c.repository(c.t / 'other')
    c.unreviewed(other=c.t / 'other')

    print(f'{Case.sessions} sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

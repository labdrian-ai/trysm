#!/usr/bin/env python3
"""Checks what a session of an isolated Codex gets at its start from plugins/trysm-codex (unit U3a).

    python3 -I docs/playbook/works/trysm-codex/checks/session_start.py

Linux, with codex, node, git, go and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). For each case it installs the plugin, as plugin.py does, and drives sessions of Codex
with tools/codex-sim, started in a folder inside a repository whose wiki is the largest the hook loads
(9,000 bytes). Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no network, and the
hooks are trusted for the session.

It exits 1 unless, counted in the first request to the model of each session: the whole rules of the
build mode, the ask-first line, the folder of the installed plugin and the whole wiki are there; the two
builder rules and the builder line are there with "Build mode: builder" in the project's AGENTS.md and
with it in CODEX_HOME/AGENTS.md, and not with neither. And, counted in the record under the data folder
of the plugin: "absent" in a session that starts with no trysm.rules, still "absent" after a command of
that session writes the file and after a compaction, and "present" for the next session. The temporary
folder is left in place; its path is printed.
"""
import importlib.util
import json
import os
import pathlib
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve()
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

README_BYTES = 9000
BUILDER_RULES = ('(builder-load-2)', '(builder-load-3)')
WRITE_RULES = ('mkdir -p "$CODEX_HOME/rules" && '
               'printf \'prefix_rule(pattern=["git", "push"], decision="prompt")\\n\' > "$CODEX_HOME/rules/trysm.rules" && '
               'seq 1 2000')
problems = []


def check(ok, what):
    if not ok:
        problems.append(what)
        print('session_start.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


class Case:
    def __init__(self, t, name, market):
        self.name, self.t = name, t / name
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        [self.installed] = (self.t / 'codex/plugins/cache/trysm/trysm').glob('*')
        self.records = self.t / 'codex/plugins/data/trysm-trysm/command-rules'
        work = self.t / 'work'
        subprocess.run(['git', 'init', '-q', str(work)], env=self.codex.env, check=True)
        self.cwd = work / 'sub/folder'
        self.cwd.mkdir(parents=True)
        lines = ''.join(f'wiki line {i:04}\n' for i in range(1000))
        self.readme = lines[:README_BYTES - 4] + 'end\n'
        (work / 'docs/trysm').mkdir(parents=True)
        (work / 'docs/trysm/README.md').write_text(self.readme)
        # Every input of SessionStart, saved by a hook of the user that prints nothing.
        self.inputs = self.t / 'inputs.jsonl'
        (self.t / 'codex/hooks.json').write_text(json.dumps({'hooks': {'SessionStart': [{'hooks': [
            {'type': 'command', 'command': f'{{ cat; echo; }} >> "{self.inputs}"'}]}]}}))
        self.sessions = 0

    def session(self, sim, responses, codex_args=()):
        """One session with one turn; the requests to the model as (body, its text) and the record."""
        self.sessions += 1
        out = self.t / f'session-{self.sessions}'
        script = self.t / f'session-{self.sessions}.json'
        script.write_text(json.dumps({
            'model': 'gpt-5.5', 'codex_args': list(codex_args),
            'thread': {'approvalPolicy': 'never', 'cwd': str(self.cwd), 'config': {'bypass_hook_trust': True}},
            'turns': [{'input': [{'type': 'text', 'text': 'go'}]}],
            'responses': {'main': responses}}))
        # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
        outer = {k: str(self.t / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
        env = {**self.codex.env, **outer, 'PATH': f'{sim.parent}:{self.codex.env["PATH"]}'}
        r = subprocess.run([str(sim), 'run', '-script', str(script), '-out', str(out), '-home', str(self.t / 'home'),
                            '-codex-home', str(self.t / 'codex'), '-work', str(self.t / 'work'), '-codex', P.CODEX],
                           env=env, cwd=self.t, capture_output=True, text=True, timeout=P.WAIT * 2)
        if not (out / 'record.json').exists():
            P.fail(f'{self.name}: no record of the session: {r.stderr}')
        record = json.loads((out / 'record.json').read_text())
        check(record['ok'], f'{self.name}: the session failed: {record["failures"]}')
        check(record['network_interfaces'] == ['lo'], f'{self.name}: a network: {record["network_interfaces"]}')
        requests = [json.loads(json.loads(line)['body']) for line in (out / 'requests.jsonl').read_text().splitlines()]
        check(requests, f'{self.name}: no request to the model')
        texts = ['\n'.join(c.get('text', '') for item in body['input'] if item.get('type') == 'message'
                           for c in item['content']) for body in requests]
        held = self.records / record['thread_id']
        return texts, held.read_text() if held.exists() else None

    def first_request(self, text, mode):
        """The whole of what the session start gives, in the first request of a session."""
        what = f'{self.name}: the first request'
        rules = (self.installed / 'rules.md').read_text()
        if mode == 'main':
            rules = ''.join(x for x in rules.splitlines(True) if not any(r in x for r in BUILDER_RULES))
        check(rules.strip() in text, f'{what} does not hold the whole rules of the mode {mode}')
        check((self.installed / 'hooks/ask-first.md').read_text().strip() in text, f'{what} has no ask-first line')
        check(f'The folder of the trysm plugin is `{self.installed}`: it is what the skills write as `<plugin>`.' in text,
              f'{what} does not give the folder of the plugin')
        check(len(self.readme.encode()) == README_BYTES and self.readme.strip() in text,
              f'{what} does not hold the whole wiki of {README_BYTES} bytes')
        check('Full hook output saved to' not in text, f'{what} holds the preview of a longer output')
        for rule in BUILDER_RULES:
            check((rule in text) == (mode == 'builder'), f'{what}, mode {mode}: {rule} there: {rule in text}')
        line = (self.installed / 'hooks/builder-mode.md').read_text().strip()
        check((line in text) == (mode == 'builder'), f'{what}, mode {mode}: the builder line there: {line in text}')


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-session-check-'))
    print('temporary folder:', t)
    (t / 'sim').mkdir()
    sim = t / 'sim/codex-sim'
    subprocess.run(['go', 'build', '-o', str(sim), '.'], cwd=P.REPO / 'tools/codex-sim', check=True)
    (t / 'sim/bwrap').symlink_to(P.BWRAP)
    market = t / 'market'
    P.shutil.copytree(P.PLUGIN, market / 'plugins/trysm-codex', symlinks=True)
    (market / '.agents/plugins').mkdir(parents=True)
    (market / '.agents/plugins/marketplace.json').write_text(json.dumps(
        {'name': 'trysm', 'owner': {'name': 'trysm'},
         'plugins': [{'name': 'trysm', 'source': './plugins/trysm-codex'}]}))

    # No Build mode line and no command rules. The command of the first response writes the rules and prints
    # enough to be over the limit, so Codex compacts before it goes on; the second response is the summary.
    c = Case(t, 'main', market)
    texts, record = c.session(sim, [
        [{'type': 'function_call', 'call_id': 'write', 'name': 'exec_command',
          'arguments': json.dumps({'cmd': WRITE_RULES})}],
        message('Summary: the rules file was written.'), message('Done.')],
        codex_args=['-c', 'model_auto_compact_token_limit=1000'])
    c.first_request(texts[0], 'main')
    check((t / 'main/codex/rules/trysm.rules').is_file(), 'main: the command of the session wrote no trysm.rules')
    sources = [json.loads(x)['source'] for x in c.inputs.read_text().splitlines() if x]
    check(sources == ['startup', 'compact'], f'main: SessionStart ran on {sources}, not on startup and a compaction')
    check(len(texts) == 3 and 'The folder of the trysm plugin' in texts[-1],
          f'main: {len(texts)} requests, or the last one, after the compaction, has no session start')
    check(record == 'absent\n', f'main: the record after the write and the compaction is {record!r}, not absent')

    texts, record = c.session(sim, [message('Done.')])
    c.first_request(texts[0], 'main')
    check(record == 'present\n', f'main: the record of the next session is {record!r}, not present')

    for name, where in (('project', 'work/AGENTS.md'), ('user', 'codex/AGENTS.md')):
        c = Case(t, name, market)
        (c.t / where).write_text('Build mode: builder\n')
        texts, record = c.session(sim, [message('Done.')])
        c.first_request(texts[0], 'builder')
        check(record == 'absent\n', f'{name}: the record is {record!r}, not absent')

    print(f'4 sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

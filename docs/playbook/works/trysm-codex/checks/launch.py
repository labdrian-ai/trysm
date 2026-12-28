#!/usr/bin/env python3
"""Checks what an isolated Codex with plugins/trysm-codex does with a launch of the builder (unit U4a).

    python3 -I docs/playbook/works/trysm-codex/checks/launch.py

Linux, with codex, node, git, go and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). For each session it installs the plugin, as plugin.py does, puts the engine built from
this tree where the plugin's hooks look for it, the agent file trysm-builder in CODEX_HOME and a work spec
with the unit U1 in the repository, and drives Codex with tools/codex-sim. Codex gets a HOME, a
CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no network, and the hooks are trusted for the session,
but in the controls.

Counted in each session: the child agents that asked the model for anything, in each version of the launch
(v1, v2). It exits 1 unless:
- control, so that a 0 means something: with the hooks not trusted a launch with no "Spec:" line starts 1;
- a readable launch with no "Spec:" line starts 0, and the model is given the guard's reason;
- a launch that cites U1 starts 1, and the child receives its brief with a contract that gate-task adds;
- a v2 launch with an encrypted message starts 1, the guard's warning is recorded, and the child receives
  the message unchanged;
- with an engine that fails, a launch of the builder starts 0, even one that cites U1, and the model is told
  that the guard could not run; the hook's input is one line with tool_name before tool_input.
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

SPEC = '# f\n\n## Units\n\n| # | Unit | Check | State |\n|---|---|---|---|\n| U1 | one | check | Pending |\n'
ROLE = ('name = "trysm-builder"\ndescription = "Builds one unit of a work spec."\n'
        'developer_instructions = "Do the unit."\n')
NO_CITATION = 'Build the widget.'
CITED = 'Build the widget.\nSpec: docs/playbook/works/f/spec.md, U1'
CIPHER = 'c2ltdWxhdGVkLWNpcGhlcnRleHQ='
# For each version: a model that uses it, the namespace of its tool and the name its child has in a script.
VERSIONS = {'v1': ('gpt-5.6-luna', 'multi_agent_v1', 'child:1'),
            'v2': ('gpt-6-sol', 'collaboration', 'agent:/root/kid')}
WARNING = 'could not read the brief'
CONTRACTS = ('minimalism-contract.md', 'anti-generic-design.md')
problems = []


def check(ok, what):
    if not ok:
        problems.append(what)
        print('launch.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def spawn(version, brief, encrypted):
    arguments = {'agent_type': 'trysm-builder', 'message': brief}
    call = {'type': 'function_call', 'call_id': 'spawn', 'name': 'spawn_agent', 'namespace': VERSIONS[version][1]}
    if version == 'v2':
        arguments.update(task_name='kid', fork_turns='none')
        call['encrypted_function_args'] = ['message'] if encrypted else []
    call['arguments'] = json.dumps(arguments)
    return [call]


def texts(value):
    """Every string value holds, however deep."""
    if isinstance(value, str):
        yield value
    elif isinstance(value, (list, dict)):
        for item in value.values() if isinstance(value, dict) else value:
            yield from texts(item)


class Case:
    sessions = 0

    def __init__(self, t, sim, market, engine, name):
        Case.sessions += 1
        self.name, self.t, self.sim = name, t / name.replace(' ', '-'), sim
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        [self.installed] = (self.t / 'codex/plugins/cache/trysm/trysm').glob('*')
        self.engine = self.t / 'codex/plugins/data/trysm-trysm/bin/trysm'
        self.engine.parent.mkdir(parents=True, exist_ok=True)
        P.shutil.copy(engine, self.engine)
        (self.t / 'codex/agents').mkdir(exist_ok=True)
        (self.t / 'codex/agents/trysm-builder.toml').write_text(ROLE)
        self.work = self.t / 'work'
        spec = self.work / 'docs/playbook/works/f/spec.md'
        spec.parent.mkdir(parents=True)
        spec.write_text(SPEC)
        for args in (['init', '-q', '-b', 'main', '.'], ['add', '.'],
                     ['-c', 'user.name=check', '-c', 'user.email=check@example.invalid', 'commit', '-q', '-m', 'start']):
            subprocess.run(['git', *args], cwd=self.work, env=self.codex.env, check=True, capture_output=True)

    def session(self, version, brief, starts, encrypted=False, trusted=True):
        """One launch: the text the model got for it, what the child's request held, and the messages."""
        model, _, child = VERSIONS[version]
        out, script = self.t / 'record', self.t / 'script.json'
        thread = {'approvalPolicy': 'never', 'cwd': str(self.work)}
        if trusted:
            thread['config'] = {'bypass_hook_trust': True}
        responses = {'main': [spawn(version, brief, encrypted), message('Done.')]}
        if starts:
            responses[child] = [message('Child done.')]
        script.write_text(json.dumps({'model': model, 'thread': thread, 'responses': responses,
                                      'turns': [{'input': [{'type': 'text', 'text': 'go'}]}]}))
        # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
        outer = {k: str(self.t / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
        env = {**self.codex.env, **outer, 'PATH': f'{self.sim.parent}:{self.codex.env["PATH"]}'}
        r = subprocess.run([str(self.sim), 'run', '-script', str(script), '-out', str(out),
                            '-home', str(self.t / 'home'), '-codex-home', str(self.t / 'codex'),
                            '-work', str(self.work), '-codex', P.CODEX],
                           env=env, cwd=self.t, capture_output=True, text=True, timeout=P.WAIT * 3)
        if not (out / 'record.json').exists():
            P.fail(f'{self.name}: no record of the session: {r.stderr}')
        record = json.loads((out / 'record.json').read_text())
        check(record['ok'], f'{self.name}: the session failed: {record["failures"]}')
        check(record['network_interfaces'] == ['lo'], f'{self.name}: a network: {record["network_interfaces"]}')
        requests = [json.loads(line) for line in (out / 'requests.jsonl').read_text().splitlines()]
        output, received, children = '', [], set()
        for q in requests:
            items = json.loads(q['body'])['input']
            if q['thread'] == 'main':
                output += ''.join(json.dumps(i['output']) for i in items
                                  if i.get('type') == 'function_call_output' and i['call_id'] == 'spawn')
            else:
                children.add(q['thread'])
                received += list(texts(items))
        print(f'{self.name}: {len(children)} child agents started')
        check(len(children) == starts, f'{self.name}: {len(children)} child agents started, not {starts}: {output[:300]}')
        return output, received, (out / 'messages.jsonl').read_text()

    def got(self, received, brief):
        """The child received brief and after it a contract of the installed plugin. The two gate-task entries
        each rewrite the message and Codex keeps the one that ended last, so which contract arrives is printed."""
        held = [name for name in CONTRACTS for x in received
                if brief in x and str(self.installed / 'skills/_shared' / name) in x.partition(brief)[2]]
        print(f'{self.name}: the child received {sorted(set(held))}')
        check(held, f'{self.name}: the child did not receive the brief with a contract: '
                    f'{[x[:200] for x in received if brief.splitlines()[0] in x]}')

    def denied(self, output, cause):
        check('blocked by PreToolUse hook' in output and cause in output,
              f'{self.name}: the model was not given "{cause}": {output[:300]}')


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-launch-check-'))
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

    for v in VERSIONS:
        case(f'{v} control').session(v, NO_CITATION, 1, trusted=False)

        c = case(f'{v} no citation')
        output, _, _ = c.session(v, NO_CITATION, 0)
        c.denied(output, 'the prompt cites no unit')

        c = case(f'{v} cited')
        _, received, messages = c.session(v, CITED, 1)
        c.got(received, CITED)
        check(WARNING not in messages, f'{c.name}: a warning of a brief nobody read')

        c = case(f'{v} failed engine')
        stdin = c.t / 'guard.stdin'
        c.engine.write_text(f'#!/bin/sh\ncase "$*" in *builder-guard*) cat > "{stdin}" ;; esac\nexit 1\n')
        output, _, _ = c.session(v, CITED, 0)
        c.denied(output, 'the guard could not run')
        given = stdin.read_text() if stdin.exists() else ''
        check('\n' not in given.rstrip('\n') and 0 < given.find('"tool_name"') < given.find('"tool_input"'),
              f'{c.name}: the hook input is not one line with tool_name first: {given[:300]}')

    c = case('v2 encrypted')
    _, received, messages = c.session('v2', CIPHER, 1, encrypted=True)
    check(WARNING in messages, 'v2 encrypted: no warning was recorded')
    check(CIPHER in received and not any(x != CIPHER and CIPHER in x for x in received),
          'v2 encrypted: the child did not receive the message unchanged')

    print(f'{Case.sessions} sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

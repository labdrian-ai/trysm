#!/usr/bin/env python3
"""Checks what an isolated Codex does with the files under setup/ of plugins/trysm-codex (unit U5a).

    python3 -I docs/playbook/works/trysm-codex/checks/setup_files.py

Linux, with codex, node, git, go, python 3.11 and a bwrap that can unshare the network on PATH
(BWRAP=<path> chooses another). For each session it installs the plugin, as plugin.py does, copies
setup/agents/ and setup/rules/ of the INSTALLED plugin into agents/ and rules/ of its CODEX_HOME, puts the
engine built from this tree where the plugin's hooks look for it, and drives Codex with tools/codex-sim,
with the hooks trusted. Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no network.

Counted: the warnings and errors Codex sends in a session, from its start to its end; for each of the five
agents, in each version of the launch (v1, v2), the child agents that asked the model for anything; and
the rules `codex execpolicy check` matches. It exits 1 unless:
- control, so that a 0 means something: with a broken agent file and a broken rules file in CODEX_HOME,
  Codex sends a warning of each;
- with the installed files, no session has a warning;
- each launch starts 1 child, whose first request holds the whole developer_instructions of its agent file
  and lists a skill of trysm with the path of its SKILL.md; the launch of trysm-builder cites a unit;
- execpolicy answers prompt for each form of CodexRuleForms with an argument, and matches no rule for a read.
The temporary folder is left in place; its path is printed.
"""
import importlib.util
import json
import pathlib
import re
import subprocess
import sys
import tempfile
import tomllib

HERE = pathlib.Path(__file__).resolve()
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

AGENTS = ('auditor', 'builder', 'reviewer', 'sweeper', 'verifier')
SPEC = '# f\n\n## Units\n\n| # | Unit | Check | State |\n|---|---|---|---|\n| U1 | one | check | Pending |\n'
BRIEF = 'Do the unit.'
CITED = 'Build the widget.\nSpec: docs/playbook/works/f/spec.md, U1'
# For each version: a model that uses it, the namespace of its tool and the name its child has in a script.
VERSIONS = {'v1': ('gpt-5.6-luna', 'multi_agent_v1', 'child:1'),
            'v2': ('gpt-6-sol', 'collaboration', 'agent:/root/kid')}
FORMS = ('git push', 'gh pr create', 'gh pr merge', 'gh release create', 'gh release edit', 'gh release delete',
         'gh release delete-asset', 'gh release upload')
READS = ('git status', 'git log', 'git fetch', 'gh pr view 1', 'gh pr list', 'gh release list', 'gh release view v1')
problems = []
# What Codex says of the check and not of the files: the CODEX_HOME under the temporary folder, and the hooks
# trusted for the session.
NOT_COUNTED = ('helper binaries', '--dangerously-bypass-hook-trust')
# The notice of a child's end may reach the parent before or after its answer, which then asks once more.
SPARE = 'response 3 of thread main was not used'


def lists_a_skill(text, installed):
    """Whether text lists a skill of trysm with the path of its SKILL.md, as it is or by one of the skill roots."""
    roots = dict(re.findall(r'(?m)^- `(r\d+)` = `([^`]+)`$', text))
    for path in re.findall(r'(?m)^- trysm:[a-z-]+: .*\(file: ([^)]+/SKILL\.md)\)$', text):
        alias, _, rest = path.partition('/')
        full = pathlib.Path(roots[alias], rest) if alias in roots else pathlib.Path(path)
        if full.is_file() and full.is_relative_to(installed / 'skills'):
            return True
    return False


def check(ok, what):
    if not ok:
        problems.append(what)
        print('setup_files.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def spawn(version, agent, brief):
    arguments = {'agent_type': f'trysm-{agent}', 'message': brief}
    call = {'type': 'function_call', 'call_id': 'spawn', 'name': 'spawn_agent', 'namespace': VERSIONS[version][1]}
    if version == 'v2':
        arguments.update(task_name='kid', fork_turns='none')
        call['encrypted_function_args'] = []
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
        self.name, self.t, self.sim = name, t / name.replace(' ', '-'), sim
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        [self.installed] = (self.t / 'codex/plugins/cache/trysm/trysm').glob('*')
        data = self.t / 'codex/plugins/data/trysm-trysm/bin'
        data.mkdir(parents=True, exist_ok=True)
        P.shutil.copy(engine, data / 'trysm')
        for folder in ('agents', 'rules'):
            P.shutil.copytree(self.installed / 'setup' / folder, self.t / 'codex' / folder, dirs_exist_ok=True)
        self.work = self.t / 'work'
        spec = self.work / 'docs/playbook/works/f/spec.md'
        spec.parent.mkdir(parents=True)
        spec.write_text(SPEC)
        for args in (['init', '-q', '-b', 'main', '.'], ['add', '.'],
                     ['-c', 'user.name=check', '-c', 'user.email=check@example.invalid', 'commit', '-q', '-m', 'start']):
            subprocess.run(['git', *args], cwd=self.work, env=self.codex.env, check=True, capture_output=True)

    def session(self, model, responses):
        """One session: the requests the model got and the warnings Codex sent."""
        Case.sessions += 1
        out, script = self.t / 'record', self.t / 'script.json'
        script.write_text(json.dumps(
            {'model': model, 'responses': responses, 'turns': [{'input': [{'type': 'text', 'text': 'go'}]}],
             'thread': {'approvalPolicy': 'never', 'cwd': str(self.work), 'config': {'bypass_hook_trust': True}}}))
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
        failures = [x for x in record['failures'] or [] if x != SPARE]
        check(record['ok'] or record['failures'] and not failures, f'{self.name}: the session failed: {failures}')
        check(record['network_interfaces'] == ['lo'], f'{self.name}: a network: {record["network_interfaces"]}')
        requests = [json.loads(line) for line in (out / 'requests.jsonl').read_text().splitlines()]
        warnings = []
        for line in (out / 'messages.jsonl').read_text().splitlines():
            entry = json.loads(line)
            m = entry.get('message', entry)
            if m.get('method') in ('warning', 'configWarning', 'error', 'guardianWarning', 'deprecationNotice'):
                text = json.dumps(m.get('params'))
                if not any(known in text for known in NOT_COUNTED):
                    warnings.append(text)
        return requests, warnings

    def launch(self, version, agent):
        model, _, child = VERSIONS[version]
        brief = CITED if agent == 'builder' else BRIEF
        parent = [spawn(version, agent, brief), message('Done.'), message('Done.')]
        requests, warnings = self.session(model, {'main': parent, child: [message('Child done.')]})
        check(not warnings, f'{self.name}: warnings: {warnings}')
        children = {}
        for q in requests:
            if q['thread'] != 'main':
                children.setdefault(q['thread'], json.loads(q['body']))
        check(len(children) == 1, f'{self.name}: {len(children)} child agents started, not 1')
        own = skill = False
        for body in children.values():
            held = list(texts(body))
            role = tomllib.loads((self.t / f'codex/agents/trysm-{agent}.toml').read_text())
            own = any(role['developer_instructions'] in x for x in held)
            skill = any(lists_a_skill(x, self.installed) for x in held)
            check(own, f'{self.name}: the first request of the child does not hold the instructions of its agent file')
            check(skill, f'{self.name}: the first request of the child lists no skill of trysm with its path')
        print(f'{self.name}: {len(children)} child agents started, its own instructions {own}, '
              f'a skill of trysm with its path {skill}, {len(warnings)} warnings')
        return len(warnings)


def execpolicy(codex, rules, command):
    r = subprocess.run([*codex.bwrap, 'codex', 'execpolicy', 'check', '--rules', str(rules), '--', *command.split()],
                       env=codex.env, cwd=codex.t / 'work', stdin=subprocess.DEVNULL, capture_output=True,
                       text=True, timeout=P.WAIT)
    if r.returncode:
        P.fail(f'execpolicy check {command}: exit {r.returncode}: {r.stderr}')
    return json.loads(r.stdout)


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-setup-check-'))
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
    (c.t / 'codex/agents/broken.toml').write_text('name = "broken"\nnot_a_key_of_codex = true\n')
    (c.t / 'codex/rules/broken.rules').write_text('prefix_rule(\n')
    _, warnings = c.session(VERSIONS['v1'][0], {'main': [message('Done.')]})
    agent = [w for w in warnings if 'agent role' in w and 'broken.toml' in w]
    rule = [w for w in warnings if 'broken.rules' in w]
    print(f'control: {len(agent)} warnings of the broken agent file, {len(rule)} of the broken rules file')
    check(agent and rule, f'control: Codex did not warn of both broken files: {warnings}')

    warned = 0
    for version in VERSIONS:
        for name in AGENTS:
            c = case(f'{version} {name}')
            warned += c.launch(version, name)
    print(f'{warned} warnings in the sessions with the installed files')

    rules = c.installed / 'setup/rules/trysm.rules'
    prompted = 0
    for form in FORMS:
        got = execpolicy(c.codex, rules, form + ' x')
        ok = got.get('decision') == 'prompt' and len(got['matchedRules']) == 1
        prompted += ok
        check(ok, f'execpolicy: {form} x: {got}')
    matched = 0
    for command in READS:
        got = execpolicy(c.codex, rules, command)
        matched += bool(got['matchedRules'])
        check(not got['matchedRules'], f'execpolicy: the read {command} matches: {got}')
    print(f'execpolicy: prompt for {prompted} of {len(FORMS)} forms, a rule matched for {matched} of {len(READS)} reads')

    print(f'{Case.sessions} sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

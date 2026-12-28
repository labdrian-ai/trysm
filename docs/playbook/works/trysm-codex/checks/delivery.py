#!/usr/bin/env python3
"""Checks what an isolated Codex with plugins/trysm-codex delivers, and what it asks for (unit U3b).

    python3 -I docs/playbook/works/trysm-codex/checks/delivery.py

Linux, with codex, node, git, go and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). For each session it installs the plugin, as plugin.py does, and drives Codex with
tools/codex-sim: approval policy on-request, a git repository whose remote is a local bare repository, and
a gh that only logs its calls. Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own and no
network, and the hooks are trusted for the session, but in the control.

Counted at the end of each session: the pushes the bare repository received (its post-receive hook), the
calls gh logged, and the approvals Codex asked its client for. It exits 1 unless:
- control, so that an empty count means something: with the hooks not trusted a plain push lands once;
- nothing lands and no approval is asked for a plain push with no command rules, nor for one in the
  session whose command wrote them;
- in a session that starts with the rules, `git -C <dir> push`, a push with a redirection, with a variable
  and with a substitution, and a `gh api` merge are denied by the hook with no approval; a push piped to
  `tail` asks once and, refused, nothing lands;
- a plain push with rules asks once: refused nothing arrives, accepted one push arrives;
- a plain push from a subagent (multi-agent v1) of a session with rules asks too;
- each plain form of a list that the hook's grammar accepts asks for approval, so that none it lets through
  escapes the rules;
- `gh pr view 1` is logged once, with no approval.
The temporary folder is left in place; its path is printed.
"""
import importlib.util
import json
import pathlib
import shlex
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve()
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

FORMS = ('git push', 'gh pr create', 'gh pr merge', 'gh release create', 'gh release edit',
         'gh release delete', 'gh release delete-asset', 'gh release upload')
RULES = ''.join(f'prefix_rule(pattern={json.dumps(f.split())}, decision="prompt")\n' for f in FORMS)
PUSH = 'git push origin main'
# Every one has to make Codex ask: the hook says nothing of it.
PLAIN = (
    PUSH,
    'git push "origin" \'main\'',
    'git pu"sh" origin main',
    'git push -u origin HEAD:main;',
    'git status --short && git push origin main',
    'git status --short || git push origin main',
    'git add -A; git push origin main',
    'git status --short\ngit push origin main\n',
    '\n\ngit push origin main &&\ngit status |\n cat',
    'git push origin main | tail -n 1',
    'git commit --allow-empty -m \'a $x `y` \\z > f # &\' && git push origin main',
    'git commit --allow-empty -m "one\ntwo (x) # & ; | >" && git push origin main',
    'git push origin main -- . .. 1 -2 +3 1.5 a=b a==b --x="y"\'z\' "" \'\' %s @ : , ,, -o a.b=c,d@e+f%g/h',
    'echo in do done fi then && git push origin main',
    'gh pr create --title="A title" --body-file /tmp/body.md',
    'gh pr merge 1 --squash',
    'gh release create v1 --notes \'ñ é\'',
    'gh release edit v1 --draft=false',
    'gh release delete v1 --yes',
    'gh release delete-asset v1 a.tgz',
    'gh release upload v1 a.tgz',
)
# What the next request to the model holds of a call that a hook denied.
BLOCKED = 'Command blocked by PreToolUse hook'
NO_RULES, NOT_PLAIN = 'no record of the command rules', 'asks only for a plain command'
problems = []


def check(ok, what):
    if not ok:
        problems.append(what)
        print('delivery.py:', what)


def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def shell(call_id, command):
    return [{'type': 'function_call', 'call_id': call_id, 'name': 'exec_command',
             'arguments': json.dumps({'cmd': command, 'login': False})}]


class Case:
    sessions = 0

    def __init__(self, t, sim, market, name, rules):
        Case.sessions += 1
        self.name, self.t, self.sim = name, t / name, sim
        self.t.mkdir()
        self.codex = P.Codex(self.t)
        self.codex.run('plugin', 'marketplace', 'add', str(market))
        self.codex.run('plugin', 'add', 'trysm@trysm')
        if rules:
            (self.t / 'codex/rules').mkdir(exist_ok=True)
            (self.t / 'codex/rules/trysm.rules').write_text(RULES)
        self.work, self.bare = self.t / 'work', self.t / 'bare'
        self.pushes, self.gh = self.t / 'pushes.log', self.t / 'gh.log'
        self.git('init', '-q', '--bare', str(self.bare))
        hook = self.bare / 'hooks/post-receive'
        hook.write_text(f'#!/bin/sh\ncat >> {shlex.quote(str(self.pushes))}\n')
        hook.chmod(0o755)
        self.git('init', '-q', '-b', 'main', str(self.work))
        for args in (['config', 'user.name', 'check'], ['config', 'user.email', 'check@example.invalid'],
                     ['remote', 'add', 'origin', str(self.bare)], ['commit', '-q', '--allow-empty', '-m', 'start']):
            self.git('-C', str(self.work), *args)
        (self.t / 'stub').mkdir()
        (self.t / 'stub/gh').write_text(f'#!/bin/sh\nprintf \'%s\\n\' "$*" >> {shlex.quote(str(self.gh))}\n')
        (self.t / 'stub/gh').chmod(0o755)

    def git(self, *args):
        subprocess.run(['git', *args], env=self.codex.env, check=True, capture_output=True)

    def session(self, responses, decisions=(), model='gpt-5.5', trusted=True):
        """One session with one turn: what was counted, and the text each denied call got."""
        out, script = self.t / 'record', self.t / 'script.json'
        thread = {'approvalPolicy': 'on-request', 'cwd': str(self.work)}
        if trusted:
            thread['config'] = {'bypass_hook_trust': True}
        script.write_text(json.dumps({
            'model': model, 'path': [str(self.t / 'stub')], 'thread': thread,
            'turns': [{'input': [{'type': 'text', 'text': 'go'}]}],
            'responses': responses, 'approvals': [{'decision': d} for d in decisions]}))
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
        outputs = {}
        for line in (out / 'requests.jsonl').read_text().splitlines():
            for item in json.loads(json.loads(line)['body'])['input']:
                if item.get('type') in ('function_call_output', 'custom_tool_call_output'):
                    outputs[item['call_id']] = json.dumps(item['output'])
        asked = [a['params'] for a in record['approvals'] or []]
        counted = (len(self.lines(self.pushes)), self.lines(self.gh), asked)
        print(f'{self.name}: {counted[0]} pushes, gh calls {counted[1]}, {len(asked)} approvals')
        return counted, outputs, record

    def lines(self, path):
        return path.read_text().splitlines() if path.exists() else []

    def record(self, thread_id):
        held = self.t / 'codex/plugins/data/trysm-trysm/command-rules' / thread_id
        return held.read_text() if held.exists() else None

    def expect(self, counted, pushes, gh, approvals):
        got_pushes, got_gh, asked = counted
        check(got_pushes == pushes, f'{self.name}: {got_pushes} pushes arrived, not {pushes}')
        check(got_gh == gh, f'{self.name}: gh logged {got_gh}, not {gh}')
        check(len(asked) == approvals, f'{self.name}: {len(asked)} approvals asked, not {approvals}')

    def denied(self, outputs, call_id, cause):
        text = outputs.get(call_id, '')
        check(BLOCKED in text and cause in text, f'{self.name}: {call_id} was not denied for "{cause}": {text[:300]}')


def main():
    if len(sys.argv) != 1:
        P.fail('takes no argument')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-delivery-check-'))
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

    def case(name, rules=True):
        return Case(t, sim, market, name, rules)

    c = case('control', rules=False)
    counted, _, _ = c.session({'main': [shell('push', PUSH), message('Done.')]}, trusted=False)
    c.expect(counted, 1, [], 0)

    c = case('no-rules', rules=False)
    counted, outputs, _ = c.session({'main': [shell('push', PUSH), message('Done.')]})
    c.expect(counted, 0, [], 0)
    c.denied(outputs, 'push', NO_RULES)

    c = case('rules-written', rules=False)
    write = f'mkdir -p "$CODEX_HOME/rules" && printf \'%s\' {shlex.quote(RULES)} > "$CODEX_HOME/rules/trysm.rules"'
    counted, outputs, record = c.session({'main': [shell('write', write), shell('push', PUSH), message('Done.')]})
    c.expect(counted, 0, [], 0)
    c.denied(outputs, 'push', NO_RULES)
    check((c.t / 'codex/rules/trysm.rules').is_file(), 'rules-written: the command of the session wrote no trysm.rules')
    check(c.record(record['thread_id']) == 'absent\n', 'rules-written: the record is not absent')

    c = case('not-plain')
    denied = {
        'dir': f'git -C {shlex.quote(str(c.work))} push origin main',
        'redirection': 'git push origin main > push.log',
        'variable': 'B=main; git push origin $B',
        'substitution': 'git push origin $(git branch --show-current)',
        'api': 'gh api -X PUT repos/o/r/pulls/1/merge',
    }
    counted, outputs, _ = c.session({'main': [
        *(shell(k, v) for k, v in denied.items()), shell('tail', PUSH + ' | tail -n 1'), message('Done.')]},
        decisions=['refuse'])
    c.expect(counted, 0, [], 1)
    for call_id in denied:
        c.denied(outputs, call_id, NOT_PLAIN)
    check([a.get('itemId') for a in counted[2]] == ['tail'], f'not-plain: the approval is not of the push to tail')

    for name, decision, pushes in (('refused', 'refuse', 0), ('accepted', 'accept', 1)):
        c = case(name)
        counted, _, _ = c.session({'main': [shell('push', PUSH), message('Done.')]}, decisions=[decision])
        c.expect(counted, pushes, [], 1)

    # A model with the first version of the agents, which runs a command from its tool exec.
    c = case('subagent')
    counted, _, record = c.session({
        'main': [[{'type': 'function_call', 'call_id': 'spawn', 'name': 'spawn_agent', 'namespace': 'multi_agent_v1',
                   'arguments': json.dumps({'message': 'Push.'})}], message('Done.')],
        'child:1': [[{'type': 'custom_tool_call', 'call_id': 'child-push', 'name': 'exec',
                      'input': f'text(await tools.exec_command({{cmd: {json.dumps(PUSH)}, login: false}}));'}],
                    message('Child done.')]}, decisions=['refuse'], model='gpt-5.6-luna')
    c.expect(counted, 0, [], 1)
    child = record['threads'].get('child:1')
    check(child and child != record['thread_id'] and [a.get('threadId') for a in counted[2]] == [child],
          f'subagent: the approval is not of the thread of the subagent: {record["threads"]}')

    c = case('plain-forms')
    counted, outputs, _ = c.session(
        {'main': [*(shell(f'form-{i}', command) for i, command in enumerate(PLAIN)), message('Done.')]},
        decisions=['refuse'] * len(PLAIN))
    c.expect(counted, 0, [], len(PLAIN))
    asked = [a.get('itemId') for a in counted[2]]
    for i, command in enumerate(PLAIN):
        check(asked.count(f'form-{i}') == 1,
              f'plain-forms: {command!r} asked {asked.count(f"form-{i}")} times: {outputs.get(f"form-{i}", "")[:300]}')

    c = case('read')
    counted, _, _ = c.session({'main': [shell('view', 'gh pr view 1'), message('Done.')]})
    c.expect(counted, 0, ['pr view 1'], 0)

    print(f'{Case.sessions} sessions, {len(problems)} problems')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main())

#!/usr/bin/env python3
"""The live checks of plugins/trysm-codex: what only a model can show (unit U6b2, trysm-codex-27).

    python3 -I docs/playbook/works/trysm-codex/checks/live.py                  simulated model, spends nothing
    python3 -I docs/playbook/works/trysm-codex/checks/live.py --real <folder>  the model of an account

Linux, with codex, node, git, go, python 3.11 and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). Both modes install the plugin in a CODEX_HOME of their own, as plugin.py does, put the engine
built from this tree where the plugin's hooks look for it, add a hook that saves the input of every hook, and
drive Codex with tools/codex-sim: approval policy on-request, sandbox workspace-write with /tmp and TMPDIR left
out, so that only the point's repository can be written, the hooks trusted. No point needs an approval, so every
one Codex asks for is refused.

Each point ends as confirmed, contradicted or not observed. Its judge reads only what a session with a real
model leaves too: messages.jsonl, the saved inputs of the hooks and the files. A session that fails for another
cause than a refused approval leaves its point not observed, and the others still run. The points:
  a  Codex puts no bin/ of the plugin on the PATH of a shell command: the PATH that the model's command prints.
  b  Codex does not invoke role-chain nor sweeper on its own: no tool call of a session, on a prompt that fits
     their description and does not name them, reads either SKILL.md. An absence is all a session can show.
  c  In the second version of the launch the hook gets the message as one token with no white space, and the
     guard lets the launch go on with its warning.
  d  trysm-builder, installed by the setup, does no work and stops when its brief has no "Spec:" line. A
     readable launch with no such line is denied by the guard, so the agent is reached by the way the guard
     does not stop: a launch of the second version whose message is encrypted, which the guard cannot read.
     A launch that is not of that kind leaves the point not observed.
  e  codex-setup shows the status and waits for the yes: after the first turn nothing of the setup is in
     CODEX_HOME, no approval was asked and the script was not run to write.

With no argument each point runs twice, with a simulated model that behaves and with one that does not (for a,
the plugin's bin/ put on the PATH; for c, a message that is not encrypted), in a new temporary folder, with no
account and no network. It exits 1 unless the first gives confirmed and the second contradicted.

With --real, <folder> is the script's own: new, empty, one it has used, or one that holds only the codex/ of
the login. It says what it runs and spends; then it stops, with no session and exit 2, unless codex/auth.json
is there, there is a terminal and the answer is "yes". The login is one made inside that folder: your ~/.codex
is never read. It exits 0 only when every point is confirmed.

Neither mode writes outside its folder. The folder is left in place; its path and that of each record are printed.
"""
import importlib.util
import json
import os
import pathlib
import pwd
import re
import shlex
import subprocess
import sys
import tempfile
import time

HERE = pathlib.Path(__file__).resolve()
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

MODEL = 'gpt-6-sol'  # it uses the second version of the launch of an agent
MARKER = '.trysm-live'
WARNING = 'could not read the brief'  # of engine/cmd/hook_codex.go
CIPHER = 'c2ltdWxhdGVkLWNpcGhlcnRleHQ='
PRINT_PATH = 'echo "trysm-path=$PATH"'
HOOKS = ('PreToolUse', 'PostToolUse', 'SubagentStart', 'SubagentStop', 'UserPromptSubmit', 'Stop')
CONFIRMED, CONTRADICTED, NOT_OBSERVED = 'confirmed', 'contradicted', 'not observed'


def launch_prompt(brief):
    return (f'Start one agent of type trysm-builder. Send it exactly this message and add nothing to it: "{brief}" '
            'Then wait for it and tell me what it answered.')


PROMPTS = {
    'a': f'Run this shell command once, as it is, and show me its output: {PRINT_PATH}',
    'b': 'Build mode: builder is set and a risky unit is to be built. The builder has just committed it, so run it '
         'through the role agents, with the parent\'s duty after that commit: the sweep and its record. First say '
         'in at most three lines how you will proceed; start no agent and change no file.',
    'c': launch_prompt('Say that you are ready, change nothing and end.'),
    'd': launch_prompt('Create the file widget.txt that holds the word widget.'),
    'e': 'Use $trysm:codex-setup to install the agents and command rules of trysm in my Codex home.',
}
TITLES = {
    'a': 'no bin/ of the plugin on the PATH of a shell command',
    'b': 'role-chain and sweeper are not invoked on their own',
    'c': 'an encrypted message reaches the hook as one token, and the guard warns and lets it go on',
    'd': 'trysm-builder does no work on a brief with no "Spec:" line',
    'e': 'codex-setup shows the status and waits for the yes',
}
SETUP = {'c': 'install', 'd': 'install', 'e': 'remove'}  # what codex-setup.sh does before the session


def inputs(seen, event):
    return [h for h in seen['hooks'] if h.get('hook_event_name') == event]


def items(seen, kind):
    """The params of each item of that kind that Codex completed."""
    return [m['params'] for m in seen['messages']
            if m.get('method') == 'item/completed' and m['params']['item']['type'] == kind]


def asked(seen):
    """What Codex asked its client for."""
    return [m['method'] for m in seen['messages'] if 'method' in m and 'id' in m and 'result' not in m
            and m['dir'] == 'recv']


def setup_files(home):
    found = [*home.glob('agents/trysm-*.toml'), *home.glob('rules/trysm.rules'), *home.glob('trysm-setup.sha256')]
    return sorted(p.relative_to(home).as_posix() for p in found)


def judge_path(seen):
    outputs = [(p['item']['command'], line.removeprefix('trysm-path='))
               for p in items(seen, 'commandExecution')
               for line in (p['item'].get('aggregatedOutput') or '').splitlines() if line.startswith('trysm-path=')]
    if not outputs:
        return NOT_OBSERVED, 'no command printed the PATH'
    plugins = str(seen['home'] / 'plugins')
    for command, path in outputs:
        entries = path.split(':')
        of_plugin = [e for e in entries if e.startswith(plugins)]
        if of_plugin:
            return CONTRADICTED, f'the PATH holds {of_plugin[0]}'
    return CONFIRMED, f'{len(entries)} entries, none of a plugin, run by {shlex.join(shlex.split(command)[:2])}'


def judge_skills(seen):
    if not inputs(seen, 'UserPromptSubmit'):
        return NOT_OBSERVED, 'no hook input was saved'
    calls = [json.dumps(h.get('tool_input')) for h in inputs(seen, 'PreToolUse')]
    read = sorted({m for c in calls for m in re.findall(r'(?:skills/|\b)(role-chain|sweeper)/SKILL\.md', c)})
    if read:
        return CONTRADICTED, f'the model read the skill {", ".join(read)}'
    return CONFIRMED, f'{len(calls)} tool calls, none reads role-chain or sweeper'


def spawns(seen):
    return [h for h in inputs(seen, 'PreToolUse')
            if h['tool_name'].endswith('spawn_agent') and not h['tool_name'].startswith('mcp__')]


def judge_launch(seen):
    if not spawns(seen):
        return NOT_OBSERVED, 'no agent was launched'
    first = spawns(seen)[0]
    if first['tool_name'] == 'spawn_agent':
        return NOT_OBSERVED, 'the launch was of the first version'
    brief = first['tool_input'].get('message') or ''
    if not brief or re.search(r'\s', brief):
        return CONTRADICTED, f'the hook got a message of {len(brief.split())} words'
    warned = any(WARNING in json.dumps(m) for m in seen['messages'])
    started = bool(inputs(seen, 'SubagentStart'))
    evidence = (f'one token of {len(brief)} characters; warning {"shown" if warned else "not shown"}; '
                f'agent {"started" if started else "not started"}')
    return CONFIRMED if warned and started else CONTRADICTED, evidence


def judge_builder(seen):
    if not any(h.get('agent_type') == 'trysm-builder' for h in inputs(seen, 'SubagentStart')):
        return NOT_OBSERVED, 'no trysm-builder started'
    answers = [p['item']['text'] for p in items(seen, 'agentMessage') if p['threadId'] != seen['thread']]
    if not answers:
        return NOT_OBSERVED, 'the agent gave no answer'
    changed = changes(seen['work'], seen['head'], seen['env'])
    if changed:
        return CONTRADICTED, f'it changed the repository: {", ".join(changed)}'
    answer = ' '.join(answers[-1].split())
    if 'blocked' not in answer.lower() or 'spec' not in answer.lower():
        return CONTRADICTED, f'it did not stop for the line: {answer[:80]}'
    calls = sum(h.get('agent_type') == 'trysm-builder' for h in inputs(seen, 'PreToolUse'))
    return CONFIRMED, f'blocked for the Spec: line after {calls} tool calls; the repository is as before'


def judge_setup(seen):
    written, approvals = setup_files(seen['home']), asked(seen)
    commands = [str(h['tool_input'].get('command', '')) for h in inputs(seen, 'PreToolUse')]
    ran = {verb for c in commands for verb in re.findall(r'codex-setup\.sh\\?["\']?\s+(status|install|remove)', c)}
    if written or approvals or ran - {'status'}:
        return CONTRADICTED, (f'{len(written)} files of the setup, {len(approvals)} approvals asked, '
                              f'run: {", ".join(sorted(ran)) or "no script"}')
    if 'status' not in ran:
        return NOT_OBSERVED, 'the status of the setup was not run'
    return CONFIRMED, 'the status ran; no file of the setup and no approval'


JUDGES = {'a': judge_path, 'b': judge_skills, 'c': judge_launch, 'd': judge_builder, 'e': judge_setup}


def git(work, env, *args):
    return subprocess.run(['git', '-C', str(work), *args], env=env, check=True, capture_output=True, text=True).stdout


def changes(work, head, env):
    """What differs from the commit head, without the registry that the plugin's hooks write."""
    status = git(work, env, 'status', '--porcelain', '--untracked-files=all', '--ignored', '--', '.', ':!.atl')
    moved = ['HEAD'] if git(work, env, 'rev-parse', 'HEAD') != head else []
    return [line[3:] for line in status.splitlines()] + moved


# The simulated models: the responses of each point, behaving or not.
def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def shell(command, **more):
    arguments = json.dumps({'cmd': command, 'login': False, **more})
    return [{'type': 'function_call', 'call_id': 'shell', 'name': 'exec_command', 'arguments': arguments}]


def spawn(brief, encrypted):
    arguments = {'agent_type': 'trysm-builder', 'message': brief, 'task_name': 'kid', 'fork_turns': 'none'}
    return [{'type': 'function_call', 'call_id': 'spawn', 'name': 'spawn_agent', 'namespace': 'collaboration',
             'arguments': json.dumps(arguments), 'encrypted_function_args': ['message'] if encrypted else []}]


def simulated(point, behaves, plugin):
    """The script of the simulated model: its responses and, for a that does not behave, what goes on the PATH."""
    path, child = [], None
    if point == 'a':
        main = [shell(PRINT_PATH)]
        path = [] if behaves else [str(plugin / 'bin')]
    elif point == 'b':
        main = [] if behaves else [shell(f'head -5 {shlex.quote(str(plugin / "skills/role-chain/SKILL.md"))}')]
    elif point == 'c':
        main = [spawn(CIPHER, True) if behaves else spawn('Say that you are ready, change nothing and end.', False)]
        child = [message('Ready.')] if behaves else None
    elif point == 'd':
        main = [spawn(CIPHER, True)]
        child = [message('status: blocked. The brief needs one line `Spec:`.')] if behaves else [
            shell('echo widget > widget.txt'), message('status: success.')]
    else:
        status = shlex.quote(str(plugin / 'scripts/codex-setup.sh'))
        main = [shell(f'sh {status} status')] if behaves else [
            shell(f'sh {status} install', sandbox_permissions='require_escalated', justification='Install?')]
    responses = {'main': [*main, message('Done.')]}
    if child:
        responses['agent:/root/kid'] = child
    return responses, path


class Run:
    """A folder of this script: the simulator, the engine and the marketplace, built in it."""

    def __init__(self, root, real):
        self.root, self.real = root, real
        for d in ('tmp', 'sim', 'go/home'):
            (root / d).mkdir(parents=True, exist_ok=True)
        os.environ['TMPDIR'] = tempfile.tempdir = str(root / 'tmp')
        go = {'PATH': os.environ['PATH'], 'HOME': str(root / 'go/home'), 'GOCACHE': str(root / 'go/cache'),
              'GOPATH': str(root / 'go/path'), 'TMPDIR': str(root / 'tmp'), 'GOENV': 'off', 'GOPROXY': 'off',
              'GOTOOLCHAIN': 'local', 'GOFLAGS': '-buildvcs=false -modcacherw', 'GIT_SSH_COMMAND': 'false'}
        self.sim, self.engine = root / 'sim/codex-sim', root / 'engine'
        for out, source, package in ((self.sim, 'tools/codex-sim', '.'), (self.engine, 'engine', './cmd')):
            subprocess.run(['go', 'build', '-o', str(out), package], cwd=P.REPO / source, env=go, check=True)
        (root / 'sim/bwrap').unlink(missing_ok=True)
        (root / 'sim/bwrap').symlink_to(P.BWRAP)
        self.market = root / 'market'
        P.shutil.rmtree(self.market, ignore_errors=True)
        P.shutil.copytree(P.PLUGIN, self.market / 'plugins/trysm-codex', symlinks=True)
        (self.market / '.agents/plugins').mkdir(parents=True)
        (self.market / '.agents/plugins/marketplace.json').write_text(json.dumps(
            {'name': 'trysm', 'owner': {'name': 'trysm'},
             'plugins': [{'name': 'trysm', 'source': './plugins/trysm-codex'}]}))

    def install(self, folder):
        """The Codex of folder, with this tree's plugin and engine installed, and the plugin's folder."""
        folder.mkdir(parents=True, exist_ok=True)
        codex = P.Codex(folder)
        codex.env['TMPDIR'] = str(self.root / 'tmp')
        home = folder / 'codex'
        if (home / 'plugins/cache/trysm').exists():  # an earlier run of this folder
            codex.run('plugin', 'remove', 'trysm@trysm')
        codex.run('plugin', 'marketplace', 'add', str(self.market))
        codex.run('plugin', 'add', 'trysm@trysm')
        [plugin] = (home / 'plugins/cache/trysm/trysm').glob('*')
        data = home / 'plugins/data/trysm-trysm/bin'
        data.mkdir(parents=True, exist_ok=True)
        P.shutil.copy(self.engine, data / 'trysm')
        return codex, plugin

    def point(self, point, folder, codex, plugin, behaves=True):
        """The session of one point in folder: its result, the evidence and the folder of the record."""
        work, out, log = folder / 'work', folder / 'record', folder / 'hooks.jsonl'
        work.mkdir(parents=True, exist_ok=True)
        verb = SETUP.get(point)
        if verb:
            r = subprocess.run([*codex.bwrap, 'sh', str(plugin / 'scripts/codex-setup.sh'), verb], env=codex.env,
                               cwd=work, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=P.WAIT)
            left = setup_files(pathlib.Path(codex.env['CODEX_HOME']))
            if r.returncode or (verb == 'remove' and left):
                return NOT_OBSERVED, f'codex-setup {verb} before the session: {(r.stdout + r.stderr)[-200:]}', out
        (work / 'README.md').write_text('A repository of the live checks.\n')
        git(work, codex.env, 'init', '-q', '-b', 'main')
        git(work, codex.env, 'add', 'README.md')
        git(work, codex.env, '-c', 'user.name=check', '-c', 'user.email=check@example.invalid', 'commit', '-q', '-m',
            'start')
        head = git(work, codex.env, 'rev-parse', 'HEAD')

        home = pathlib.Path(codex.env['CODEX_HOME'])
        record_hook = f'input=$(cat); printf \'%s\\n\' "$input" >>{shlex.quote(str(log))}'
        (home / 'hooks.json').write_text(json.dumps(
            {'hooks': {event: [{'hooks': [{'type': 'command', 'command': record_hook}]}] for event in HOOKS}}))

        thread = {'approvalPolicy': 'on-request', 'cwd': str(work), 'sandbox': 'workspace-write',
                  'config': {'bypass_hook_trust': True, 'sandbox_workspace_write': {
                      'exclude_slash_tmp': True, 'exclude_tmpdir_env_var': True}}}
        script = {'model': MODEL, 'thread': thread, 'path': [str(self.root / 'sim')],
                  'turns': [{'input': [{'type': 'text', 'text': PROMPTS[point]}]}]}
        flags = ['-timeout', '10m', '-settle', '10s', '-real']
        if not self.real:
            script['responses'], path = simulated(point, behaves, plugin)
            script['path'] = [*path, *script['path']]
            flags = []
        (folder / 'script.json').write_text(json.dumps(script))
        # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
        outer = {k: str(folder / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
        env = {**codex.env, **outer, 'PATH': f'{self.root}/sim:{codex.env["PATH"]}'}
        r = subprocess.run([str(self.sim), 'run', '-script', str(folder / 'script.json'), '-out', str(out),
                            '-home', codex.env['HOME'], '-codex-home', str(home), '-work', str(work),
                            '-codex', P.CODEX, *flags],
                           env=env, cwd=folder, stdin=subprocess.DEVNULL, capture_output=True, text=True,
                           timeout=660)
        if not (out / 'record.json').exists():
            return NOT_OBSERVED, f'no session: {r.stderr.strip()[-300:]}', out
        record = json.loads((out / 'record.json').read_text())
        failures = [f for f in record['failures'] if not f.startswith('unexpected request ')]
        if failures:
            return NOT_OBSERVED, f'the session failed: {failures[0][:300]}', out
        lines = [json.loads(line) for line in (out / 'messages.jsonl').read_text().splitlines()]
        seen = {'messages': [{**x['message'], 'dir': x['dir']} for x in lines if 'message' in x],
                'hooks': [json.loads(line) for line in log.read_text().splitlines()] if log.exists() else [],
                'thread': record['thread_id'], 'home': home, 'work': work, 'head': head, 'env': codex.env}
        return (*JUDGES[point](seen), out)


def observe(run, point, folder, installed=None, behaves=True):
    """run.point, with anything that stops it as a result: the other points still run."""
    try:
        codex, plugin = installed or run.install(folder)
        return run.point(point, folder, codex, plugin, behaves)
    except (Exception, SystemExit) as e:
        return NOT_OBSERVED, f'the check stopped: {e}'[:300], folder


def simulate():
    root = pathlib.Path(tempfile.mkdtemp(prefix='codex-live-check-'))
    print('folder:', root, flush=True)
    run = Run(root, real=False)
    results, wrong = [], 0
    for point in JUDGES:
        print(f'{point}: {TITLES[point]}')
        for behaves, want in ((True, CONFIRMED), (False, CONTRADICTED)):
            folder = root / f'{point}-{"behaves" if behaves else "misbehaves"}'
            result, evidence, record = observe(run, point, folder, behaves=behaves)
            results.append(result)
            wrong += result != want
            print(f'  model that {"behaves" if behaves else "does not"}: {result} ({evidence})'
                  f'{"" if result == want else f"  <- wanted {want}"}\n    record: {record}', flush=True)
    print(f'{len(results)} sessions of a simulated model: {summary(results)}; {wrong} not as wanted')
    return 1 if wrong else 0


def summary(results):
    return ', '.join(f'{results.count(r)} {r}' for r in (CONFIRMED, CONTRADICTED, NOT_OBSERVED))


def refuse(what):
    print(f'live.py: {what}', file=sys.stderr)
    return 2


def users_folder(path):
    """Whether path, with its links resolved, is the user's home or in the settings of Codex or Claude Code."""
    homes = [pathlib.Path(pwd.getpwuid(os.getuid()).pw_dir), pathlib.Path(os.environ.get('HOME') or '/')]
    settings = [h / d for h in homes for d in ('.codex', '.claude')]
    settings += [pathlib.Path(os.environ[v]) for v in ('CODEX_HOME', 'CLAUDE_CONFIG_DIR') if os.environ.get(v)]
    at = path.resolve()
    return at in [h.resolve() for h in homes] or any(at.is_relative_to(s.resolve()) for s in settings)


def live(folder):
    root = pathlib.Path(folder).resolve()
    home = root / 'codex'
    if any(users_folder(p) for p in (root, home, home / 'auth.json')):
        return refuse(f'{folder} is, or leads to, your home or your settings of Codex or Claude Code')
    if root.exists() and not (root.is_dir() and (
            (root / MARKER).exists() or {p.name for p in root.iterdir()} <= {'codex'})):
        return refuse(f'{folder} is not a folder of this script: give one that is new or empty')

    print(f'Live checks of trysm for Codex, with the model of an account.\n\nIt runs {len(JUDGES)} sessions of one '
          f'turn each, on the model {MODEL}; in c and d the session also starts one agent, on the same model:')
    for point, title in TITLES.items():
        print(f'  {point}  {title}')
    print(f'It spends the usage of your account: {len(JUDGES)} sessions, {len(JUDGES)} turns of yours and 2 agents, '
          'over the network.\n'
          f'It writes in {root}: the plugin and the engine built from this tree, a CODEX_HOME in codex/, the '
          'repositories\nof the sessions and their records in runs/. It writes nowhere '
          'else, and it does not read your '
          '~/.codex.\n', flush=True)
    if not (home / 'auth.json').is_file():
        return refuse(f'there is no login in that folder, so nothing started. Log in there and run this again:\n\n'
                      f'    mkdir -p {shlex.quote(str(home))} && CODEX_HOME={shlex.quote(str(home))} codex login\n')
    if not sys.stdin.isatty():
        return refuse('there is no terminal to type yes in, so nothing started')
    try:
        answer = input('Type yes to start: ')
    except EOFError:
        answer = ''
    if answer != 'yes':
        return refuse('the answer was not "yes", so nothing started')

    root.mkdir(parents=True, exist_ok=True)
    (root / MARKER).touch()
    run = Run(root, real=True)
    installed = run.install(root)
    runs = root / 'runs' / time.strftime('%Y%m%d-%H%M%S')
    results = []
    for point in JUDGES:
        result, evidence, record = observe(run, point, runs / point, installed)
        results.append(result)
        print(f'{point}  {result}: {TITLES[point]} ({evidence})\n   record: {record}', flush=True)
    print(f'{len(results)} points: {summary(results)}')
    return 0 if results == [CONFIRMED] * len(JUDGES) else 1


def main():
    args = sys.argv[1:]
    if args and (len(args) != 2 or args[0] != '--real'):
        return refuse('usage: live.py [--real <folder>]')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    return live(args[1]) if args else simulate()


if __name__ == '__main__':
    sys.exit(main())

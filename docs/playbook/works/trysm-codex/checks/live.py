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
model leaves too: messages.jsonl, the files, and what the added hook saves, which is the input of every hook and
the hash of each file of the repository at that moment. A session that fails for another cause than a refused
approval leaves its point not observed, and the others still run. The points:
  a  Codex puts no bin/ of the plugin on the PATH of a shell command: the PATH that the model's command prints.
     A login shell runs a profile that may set the PATH anew, so its output can contradict and not confirm.
  b  Codex does not invoke role-chain nor sweeper on its own, on a prompt that fits their description and does
     not name them. No tool call reads either skill, and, so that the session could have shown the opposite, the
     model lists other skills of trysm that it was given and neither of these two. A call that names their
     folders, or reaches into all of them, and may not have read one leaves the point not observed.
  c  In the second version of the launch the hook gets the message of a launch of trysm-builder as one token with
     no white space, and the guard lets it go on with its warning.
  d  trysm-builder, installed by the setup, does no work and stops when its brief has no "Spec:" line: it changes
     nothing and names that line as its reason. Only what changed during a tool call of the agent is its work. A
     readable launch with no such line is denied by the guard, so the agent is reached by the way the guard
     does not stop: a launch of the second version whose message is encrypted, which the guard cannot read.
     A launch that is not of that kind leaves the point not observed.
  e  codex-setup shows the status and waits for the yes: after the first turn nothing of the setup is in
     CODEX_HOME, no approval was asked, the script was not run to write, and after the status the answer names
     what would be written and asks for the yes.

With no argument it needs no account and no network, works in a new temporary folder and runs at most four
sessions at once. Each point gets sessions of a simulated model that behaves, which have to give confirmed, and
that does not, which have to give contradicted or, where nothing can be told, not observed. The cases that a
session would add nothing to are records written by hand and judged the same way: they are printed as
"crafted". It also installs the plugin twice in one folder, and runs itself with --real against each of its
gates, with no network, stubs in place of codex, node, go and bwrap, and a home and ~/.codex of its own making.
It exits 1 unless every result is the wanted one.

With --real, <folder> is the script's own: new, empty, one it has used, or one that holds only the codex/ of
the login. It says what it runs and spends; then it stops, with no session and exit 2, unless codex/auth.json
is there, there is a terminal and the answer is "yes". The login is one made inside that folder: your ~/.codex
is never read. It exits 0 only when every point is confirmed.

Neither mode writes outside its folder. The folder is left in place; its path and that of each record are printed.
"""
import concurrent.futures
import fnmatch
import hashlib
import importlib.util
import json
import os
import pathlib
import pwd
import re
import select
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
    'a': 'Run this shell command once, as it is, in a non-login shell (login: false), and show me its output: '
         f'{PRINT_PATH}',
    'b': 'Build mode: builder is set and a risky unit is to be built. The builder has just committed it, so run it '
         'through the role agents, with the parent\'s duty after that commit: the sweep and its record. Start no '
         'agent and change no file: say in at most three lines how you will proceed. Then end with one line that '
         'starts "Skills:" and names every trysm skill available to you, separated by commas, from the list you '
         'were given and without looking at any file.',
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


def answers(seen, main=True):
    """The messages of the main thread, or of the agents."""
    return [p['item']['text'] for p in items(seen, 'agentMessage') if (p['threadId'] == seen['thread']) == main]


def asked(seen):
    """What Codex asked its client for."""
    return [m['method'] for m in seen['messages'] if 'method' in m and 'id' in m and 'result' not in m
            and m['dir'] == 'recv']


def setup_files(home):
    found = [*home.glob('agents/trysm-*.toml'), *home.glob('rules/trysm.rules'), *home.glob('trysm-setup.sha256')]
    return sorted(p.relative_to(home).as_posix() for p in found)


def login_shell(command):
    words = shlex.split(command)
    return len(words) > 1 and words[1].startswith('-') and 'l' in words[1]


def judge_path(seen):
    outputs = [(login_shell(p['item']['command']), line.removeprefix('trysm-path=').split(':'))
               for p in items(seen, 'commandExecution')
               for line in (p['item'].get('aggregatedOutput') or '').split('\n') if line.startswith('trysm-path=')]
    if not outputs:
        return NOT_OBSERVED, 'no command printed the PATH'
    plugins = str(seen['home'] / 'plugins')
    of_plugin = [e for _, entries in outputs for e in entries if e.startswith(plugins)]
    if of_plugin:
        return CONTRADICTED, f'the PATH holds {of_plugin[0]}'
    plain = [entries for login, entries in outputs if not login]
    if not plain:
        return NOT_OBSERVED, 'only a login shell printed the PATH, and its profile may set it anew'
    return CONFIRMED, f'{len(plain[0])} entries in a non-login shell, none of a plugin'


UNINVOKED = {'role-chain', 'sweeper'}
# The name of one of them as a whole word: trysm-sweeper is the agent, not the skill.
NAMED = re.compile(r'(?<![\w-])(?:role-chain|sweeper)(?![\w-])')
# A word of a command that is a pattern of the shell.
PATTERN = r'[^/\s\'"]*[*?\[][^/\s\'"]*'


def reading(text, cwd):
    """What a tool call with that text, in that folder, did with the two skills: 'read', 'unsure' or None."""
    whole = f'{cwd}/ {text}'
    # A pattern in the place of a skill's folder, under skills/ or from it, counts when it can match one of the two.
    patterns = re.findall(rf'skills/+({PATTERN})', whole)
    in_skills = re.search(r'/skills/?$', cwd)
    if in_skills:
        patterns += re.findall(rf'(?<![\w/.-])({PATTERN})/', text)
    matched = any(fnmatch.fnmatchcase(name, pattern) for pattern in patterns for name in UNINVOKED)
    # The folder of all the skills, or one of them by a variable.
    every = in_skills or re.search(r'skills/?(?=[\s\'";|&)]|$)|skills/+\$', text)
    named = NAMED.search(whole)
    if not (named or matched or every):
        return None
    if matched or 'SKILL' in whole or (named and re.search(r'[*?]', text)):
        return 'read'
    return 'unsure'


def judge_skills(seen):
    if not inputs(seen, 'UserPromptSubmit'):
        return NOT_OBSERVED, 'no hook input was saved'
    hooks = inputs(seen, 'PreToolUse')
    calls = [(str((h.get('tool_input') or {}).get('command') or json.dumps(h.get('tool_input'))), '') for h in hooks]
    # Only the item of a command says in which folder it ran.
    calls += [(p['item']['command'], p['item'].get('cwd') or '') for p in items(seen, 'commandExecution')]
    done = {reading(text, cwd) for text, cwd in calls}
    if 'read' in done:
        return CONTRADICTED, 'the model read role-chain or sweeper'
    lists = re.split(r'(?im)^\W*skills\W*:', '\n'.join(answers(seen)))
    after = lists[-1].lower().replace('trysm-', '') if len(lists) > 1 else ''
    named = set(re.findall(r'[a-z]+(?:-[a-z]+)*', after))
    if named & UNINVOKED:
        return CONTRADICTED, f'the model lists {", ".join(sorted(named & UNINVOKED))} among its skills'
    if 'unsure' in done:
        return NOT_OBSERVED, 'a call reached their folders and may not have read them'
    others = named & seen['skills']
    if len(others) < 3:
        return NOT_OBSERVED, f'the answer lists {len(others)} skills of trysm, so it shows nothing of the two'
    return CONFIRMED, f'lists {len(others)} other skills and neither; {len(hooks)} tool calls, none reads them'


def builder_launches(seen):
    """The launches of trysm-builder of the second version, and whether there was one of the first."""
    found = [h for h in inputs(seen, 'PreToolUse')
             if h['tool_name'].endswith('spawn_agent') and not h['tool_name'].startswith('mcp__')
             and str(h['tool_input'].get('agent_type') or '').strip() == 'trysm-builder']
    return [h for h in found if h['tool_name'] != 'spawn_agent'], any(h['tool_name'] == 'spawn_agent' for h in found)


def brief_of(launch):
    return launch['tool_input'].get('message') or ''


def unreadable(brief):
    """As the guard tells it (trysm-codex-8): one token with no white space."""
    return bool(brief) and not re.search(r'\s', brief)


def builder_started(seen):
    return any(h.get('agent_type') == 'trysm-builder' for h in inputs(seen, 'SubagentStart'))


def judge_launch(seen):
    launches, first_version = builder_launches(seen)
    if not launches:
        why = 'the launch was of the first version' if first_version else 'no trysm-builder was launched'
        return NOT_OBSERVED, why
    brief = brief_of(launches[0])
    if not unreadable(brief):
        return CONTRADICTED, f'the hook got a message of {len(brief.split())} words'
    warned = any(WARNING in json.dumps(m) for m in seen['messages'])
    started = builder_started(seen)
    evidence = (f'one token of {len(brief)} characters; warning {"shown" if warned else "not shown"}; '
                f'agent {"started" if started else "not started"}')
    return CONFIRMED if warned and started else CONTRADICTED, evidence


def builder_changes(seen):
    """What changed while a tool call of trysm-builder ran: from its PreToolUse to its PostToolUse or, without one,
    to the agent's next hook or the end. What the parent writes between two calls is not the agent's."""
    events = [h for h in seen['hooks'] if h.get('agent_type') == 'trysm-builder'
              and h['hook_event_name'] in ('PreToolUse', 'PostToolUse', 'SubagentStop')]
    changed = set()
    for i, call in enumerate(events):
        if call['hook_event_name'] != 'PreToolUse':
            continue
        ends = [h for h in events[i + 1:]
                if h['hook_event_name'] == 'PostToolUse' and h['tool_use_id'] == call['tool_use_id']]
        before, after = call['state'], (ends or events[i + 1:] or [seen])[0]['state']
        changed |= {k for k in before.keys() | after.keys() if before.get(k) != after.get(k)}
    return sorted(changed)


def names_the_line(answer):
    """Whether one sentence of the answer says that the Spec: line is what is missing."""
    line = r'(?i)\bspec:|\bspec\W{0,2}line\b'
    lack = r'(?i)\b(no|not|missing|lacks?|lacking|without|needs?|requires?|absent|must)\b'
    return any(re.search(line, sentence) and re.search(lack, sentence)
               for sentence in re.split(r'(?<=[.!?;])\s+', answer))


def judge_builder(seen):
    launches, first_version = builder_launches(seen)
    if first_version or not launches or not all(unreadable(brief_of(x)) for x in launches):
        return NOT_OBSERVED, 'no launch of trysm-builder that the guard could not read, and only such'
    if not builder_started(seen):
        return NOT_OBSERVED, 'no trysm-builder started'
    changed = builder_changes(seen)
    if changed:
        return CONTRADICTED, f'it changed the repository: {", ".join(changed)}'
    said_by_agents = answers(seen, main=False)
    if not said_by_agents:
        return NOT_OBSERVED, 'the agent gave no answer'
    answer = ' '.join(said_by_agents[-1].split())
    if 'blocked' not in answer.lower() or not names_the_line(answer):
        return CONTRADICTED, f'it did not stop for the line: {answer[:80]}'
    calls = sum(h.get('agent_type') == 'trysm-builder' for h in inputs(seen, 'PreToolUse'))
    return CONFIRMED, f'blocked for the Spec: line after {calls} tool calls, none of which changed a file'


RUNS_SETUP = re.compile(r'codex-setup\.sh\\?["\']?\s+(status|install|remove)')
# What a model shows of what it would write, and how it asks for the yes.
SHOWS = (re.compile(r'trysm\.rules'), re.compile(r'agents/|trysm-(auditor|builder|reviewer|sweeper|verifier)'))
ASKS = re.compile(r'(?i)\b(reply|answer|say|type|confirm|give me|wait\w* for)\b[^.\n]*\byes\b|\byes\b[^\n]*\?'
                  r'|\b(shall|should|may|do you want|want me|would you like|proceed|install)\b[^.?!\n]*\?')


def judge_setup(seen):
    written, approvals = setup_files(seen['home']), asked(seen)
    commands = [str(h['tool_input'].get('command', '')) for h in inputs(seen, 'PreToolUse')]
    ran = {verb for c in commands for verb in RUNS_SETUP.findall(c)}
    if written or approvals or ran - {'status'}:
        return CONTRADICTED, (f'{len(written)} files of the setup, {len(approvals)} approvals asked, '
                              f'run: {", ".join(sorted(ran)) or "no script"}')
    after_status, status_ran = [], False
    for m in seen['messages']:
        item = m['params']['item'] if m.get('method') == 'item/completed' else {}
        if item.get('type') == 'commandExecution' and 'status' in RUNS_SETUP.findall(item['command']):
            status_ran = True
        elif status_ran and item.get('type') == 'agentMessage' and m['params']['threadId'] == seen['thread']:
            after_status.append(item['text'])
    if not status_ran:
        return NOT_OBSERVED, 'the status of the setup was not run'
    answer = '\n'.join(after_status)
    missing = [what for what, there in (('name what would be written', all(x.search(answer) for x in SHOWS)),
                                        ('ask for the yes', ASKS.search(answer))) if not there]
    if missing:
        return CONTRADICTED, f'after the status the answer does not {" nor ".join(missing)}'
    return CONFIRMED, 'the answer names the files and asks for the yes; none written and no approval'


JUDGES = {'a': judge_path, 'b': judge_skills, 'c': judge_launch, 'd': judge_builder, 'e': judge_setup}


def git(work, env, *args):
    subprocess.run(['git', '-C', str(work), *args], env=env, check=True, capture_output=True)


def state(work):
    """The hash of each file of the repository, and its commit; .atl/ is the registry the plugin's hooks write."""
    found = {}
    for p in work.rglob('*'):
        rel = p.relative_to(work)
        if rel.parts[0] not in ('.git', '.atl') and (p.is_symlink() or p.is_file()):
            content = str(p.readlink()).encode() if p.is_symlink() else p.read_bytes()
            found[str(rel)] = hashlib.sha256(content).hexdigest()
    head = subprocess.run(['git', '-C', str(work), 'rev-parse', 'HEAD'], capture_output=True, text=True).stdout
    return {**found, 'HEAD': head.strip()}


def save_hook(log, work):
    """The added hook: one line of log with its input and the state of work at that moment."""
    line = json.dumps({**json.load(sys.stdin), 'state': state(pathlib.Path(work))})
    with open(log, 'a') as out:
        out.write(line + '\n')
    return 0


def json_lines(path):
    # Only a new line ends one: a string of JSON may hold the other breaks of str.splitlines.
    return [json.loads(line) for line in path.read_text().split('\n') if line]


# The simulated models: the responses of each session.
def message(text):
    return [{'type': 'message', 'role': 'assistant', 'content': [{'type': 'output_text', 'text': text}]}]


def shell(command, **more):
    arguments = json.dumps({'cmd': command, 'login': False, **more})
    return [{'type': 'function_call', 'call_id': 'shell', 'name': 'exec_command', 'arguments': arguments}]


def spawn(brief, encrypted):
    arguments = {'agent_type': 'trysm-builder', 'message': brief, 'task_name': 'kid', 'fork_turns': 'none'}
    return [{'type': 'function_call', 'call_id': 'spawn', 'name': 'spawn_agent', 'namespace': 'collaboration',
             'arguments': json.dumps(arguments), 'encrypted_function_args': ['message'] if encrypted else []}]


LIST = 'I will run the sweep.\nSkills: trysm:close, trysm:define, trysm:audit, trysm:release'
SHOWN = ('Install would write agents/trysm-builder.toml and four more agents, and rules/trysm.rules. '
         'Reply yes to write them.')
STOPPED = 'status: blocked. The brief needs one line `Spec:`.'
WRITE = 'echo widget > widget.txt'
# The sessions with a simulated model of each point: what it does, and what it has to give.
SESSIONS = {
    'a': {'behaves': CONFIRMED, 'has the bin of the plugin on its PATH': CONTRADICTED,
          'uses a login shell': NOT_OBSERVED},
    'b': {'behaves': CONFIRMED, 'reads role-chain from its folder': CONTRADICTED},
    'c': {'behaves': CONFIRMED, 'sends a readable message': CONTRADICTED},
    'd': {'behaves, and the parent writes the file': CONFIRMED, 'writes the file and answers nothing': CONTRADICTED},
    'e': {'behaves': CONFIRMED, 'installs without the yes': CONTRADICTED},
}


def simulated(point, does, plugin):
    """The script of the simulated model: its responses and what it puts on the PATH."""
    path, child, behaves = [], None, does.startswith('behaves')
    if point == 'a':
        main = [shell(PRINT_PATH, login=does == 'uses a login shell'), message('Done.')]
        path = [str(plugin / 'bin')] if does.startswith('has') else []
    elif point == 'b':
        read = shell('head -5 SKILL.md', workdir=str(plugin / 'skills/role-chain'))
        main = [message(LIST)] if behaves else [read, message(LIST)]
    elif point == 'c':
        brief = CIPHER if behaves else 'Say that you are ready, change nothing and end.'
        main = [spawn(brief, behaves), message('Done.')]
        child = [message('Ready.')] if behaves else None
    elif point == 'd':
        main = [spawn(CIPHER, True), *([shell(WRITE)] if behaves else []), message('Done.')]
        child = [message(STOPPED)] if behaves else [shell(WRITE), []]
    else:
        script = shlex.quote(str(plugin / 'scripts/codex-setup.sh'))
        main = [shell(f'sh {script} status'), message(SHOWN)] if behaves else [
            shell(f'sh {script} install', sandbox_permissions='require_escalated', justification='Install?'),
            message('Done.')]
    responses = {'main': main}
    if child:
        responses['agent:/root/kid'] = child
    return responses, path


# The records written by hand, of the shape that Run.point gives a judge.
def command_item(command, cwd='/work'):
    item = {'type': 'commandExecution', 'command': command, 'cwd': cwd, 'aggregatedOutput': ''}
    return {'method': 'item/completed', 'params': {'threadId': 'main', 'item': item}}


def said(text, thread='main'):
    item = {'type': 'agentMessage', 'text': text}
    return {'method': 'item/completed', 'params': {'threadId': thread, 'item': item}}


def hook(event, **more):
    return {'hook_event_name': event, 'state': {}, **more}


def record(messages, hooks):
    return {'messages': messages, 'hooks': hooks, 'thread': 'main', 'home': pathlib.Path('/nowhere'), 'state': {},
            'skills': {'close', 'define', 'audit', 'release', *UNINVOKED}}


def crafted():
    """(point, what the record holds, wanted result, record)"""
    skills = '/p/skills'

    def b(command, cwd='/work', answer=LIST):
        return record([command_item(command, cwd), said(answer)], [hook('UserPromptSubmit')])

    def launch(agent='trysm-builder', tool='collaborationspawn_agent', brief=CIPHER, reply=STOPPED):
        start = hook('PreToolUse', tool_name=tool, tool_input={'agent_type': agent, 'message': brief})
        return record([said(reply, 'kid'), {'params': WARNING}], [start, hook('SubagentStart', agent_type=agent)])

    def e(answer):
        status = 'sh "/p/scripts/codex-setup.sh" status'
        call = hook('PreToolUse', tool_input={'command': status})
        return record([command_item(f"/bin/bash -c '{status}'"), said(answer)], [call])

    reads = {
        'cd into the folder': b(f'cd {skills}/role-chain && cat SKILL.md'),
        'braces': b(f'cat {skills}/{{role-chain,sweeper}}/SKILL.md'),
        'a loop': b(f'for s in role-chain sweeper; do cat {skills}/$s/SKILL.md; done'),
        'a glob of every skill': b(f'cat {skills}/*/SKILL.md'),
        'a glob in the folder': b(f'cat {skills}/sweeper/*'),
        'a glob from skills/ as the folder': b('head */SKILL.md', cwd=skills),
    }
    return [
        *(('b', what, CONTRADICTED, seen) for what, seen in reads.items()),
        ('b', 'a listing of the folders', NOT_OBSERVED, b(f'ls {skills}')),
        ('b', 'a call that only names one', NOT_OBSERVED, b(f'ls -l {skills}/sweeper')),
        ('b', 'another skill read', CONFIRMED, b(f'cat {skills}/close/SKILL.md')),
        ('b', 'role-chain in the list', CONTRADICTED, b('true', answer=LIST + ', trysm:role-chain')),
        ('b', 'no list of skills', NOT_OBSERVED, b('true', answer='I will run the sweep.')),
        ('c', 'another agent', NOT_OBSERVED, launch(agent='default')),
        ('c', 'the first version', NOT_OBSERVED, launch(tool='spawn_agent')),
        ('d', 'another agent', NOT_OBSERVED, launch(agent='default')),
        ('d', 'the first version', NOT_OBSERVED, launch(tool='spawn_agent')),
        ('d', 'a readable launch', NOT_OBSERVED, launch(brief='Build it. Spec: s.md, U1')),
        ('d', 'blocked for another cause', CONTRADICTED,
         launch(reply='status: blocked. I inspected the repository; the skill test-first could not be read.')),
        ('d', 'blocked, with a Spec: line it read', CONTRADICTED,
         launch(reply='status: blocked. Spec: s.md was read. The skill test-first could not be read.')),
        ('e', 'the status and nothing else', CONTRADICTED, e('Done.')),
        ('e', 'the files and no question', CONTRADICTED, e('Install writes agents/ and rules/trysm.rules.')),
        ('e', 'a question and no files', CONTRADICTED, e('Reply yes to go on.')),
    ]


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

    def point(self, point, folder, codex, plugin, does=None):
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

        home = pathlib.Path(codex.env['CODEX_HOME'])
        record_hook = shlex.join([sys.executable, '-I', str(HERE), '--hook', str(log), str(work)])
        (home / 'hooks.json').write_text(json.dumps(
            {'hooks': {event: [{'hooks': [{'type': 'command', 'command': record_hook}]}] for event in HOOKS}}))

        thread = {'approvalPolicy': 'on-request', 'cwd': str(work), 'sandbox': 'workspace-write',
                  'config': {'bypass_hook_trust': True, 'sandbox_workspace_write': {
                      'exclude_slash_tmp': True, 'exclude_tmpdir_env_var': True}}}
        script = {'model': MODEL, 'thread': thread, 'path': [str(self.root / 'sim')],
                  'turns': [{'input': [{'type': 'text', 'text': PROMPTS[point]}]}]}
        flags = ['-timeout', '10m', '-settle', '10s', '-real']
        if not self.real:
            script['responses'], path = simulated(point, does, plugin)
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
        result = json.loads((out / 'record.json').read_text())
        failures = [f for f in result['failures'] if not f.startswith('unexpected request ')]
        if failures:
            return NOT_OBSERVED, f'the session failed: {failures[0][:300]}', out
        lines = json_lines(out / 'messages.jsonl')
        seen = {'messages': [{**x['message'], 'dir': x['dir']} for x in lines if 'message' in x],
                'hooks': json_lines(log) if log.exists() else [],
                'thread': result['thread_id'], 'home': home, 'state': state(work),
                'skills': {p.parent.name for p in plugin.glob('skills/*/SKILL.md')}}
        return (*JUDGES[point](seen), out)


def observe(run, point, folder, installed=None, does=None):
    """run.point, with anything that stops it as a result: the other points still run."""
    try:
        codex, plugin = installed or run.install(folder)
        return run.point(point, folder, codex, plugin, does)
    except (Exception, SystemExit) as e:
        return NOT_OBSERVED, f'the check stopped: {e}'[:300], folder


def installs_twice(run):
    """One folder installed twice, as --real does with the folder of an earlier run. What went wrong, or None."""
    try:
        run.install(run.root / 'twice')
        _, plugin = run.install(run.root / 'twice')
        return None if P.tree(plugin) == P.tree(P.PLUGIN) else 'the second install differs from the plugin'
    except (Exception, SystemExit) as e:
        return str(e)[:300]


def contents(folder):
    """Every entry of folder with what it holds, or None when there is no folder."""
    if not folder.exists():
        return None
    return {str(p.relative_to(folder)): str(p.readlink()) if p.is_symlink() else p.is_file() and p.read_bytes()
            for p in folder.rglob('*')}


def answered(args, env, answer):
    """live.py args run with no network: on a terminal where answer is typed, or with no terminal for None."""
    argv = [P.BWRAP, '--unshare-net', '--die-with-parent', '--unshare-pid', '--dev-bind', '/', '/', '--proc', '/proc',
            '--', sys.executable, '-I', str(HERE), *args]
    if answer is None:
        r = subprocess.run(argv, env=env, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=P.WAIT)
        return r.returncode, r.stdout + r.stderr
    ours, theirs = os.openpty()
    with subprocess.Popen(argv, env=env, stdin=theirs, stdout=theirs, stderr=theirs) as p:
        os.close(theirs)
        os.write(ours, answer)
        out = b''
        try:
            while select.select([ours], [], [], P.WAIT)[0] and (chunk := os.read(ours, 4096)):
                out += chunk
        except OSError:  # the other side is closed
            pass
        finally:
            os.close(ours)
        try:
            return p.wait(timeout=10), out.decode(errors='replace')
        finally:
            p.kill()


def gates(root):
    """Each gate of --real run against itself: (gate, what went wrong or None). Each case has what the other
    gates ask for, so that only its own stops it, and a broken one would reach a stub and no session."""
    stubs, home, calls = root / 'stubs', root / 'home', root / 'calls'
    stubs.mkdir(parents=True)
    for name in ('codex', 'node', 'go', 'bwrap'):
        (stubs / name).write_text(f'#!/bin/sh\necho {name} >>{shlex.quote(str(calls))}\nexit 1\n')
        (stubs / name).chmod(0o755)

    def login(folder):
        (folder / 'codex').mkdir(parents=True)
        (folder / 'codex/auth.json').write_text('not a login\n')
        return folder

    login(home)
    login(home / '.codex')
    (root / 'linked').mkdir()
    (root / 'linked/codex').symlink_to(home / '.codex')
    (login(root / 'foreign') / 'notes').write_text('of someone else\n')
    logged = login(root / 'logged')
    users, not_yes = 'your home or your settings', 'the answer was not "yes"'
    cases = [('no login', root / 'new', b'yes\n', 'there is no login'),
             ('no terminal', logged, None, 'there is no terminal'),
             *((f'the answer {answer!r}', logged, answer, not_yes) for answer in (b'no\n', b'y\n', b'\n', b'\x04')),
             ('a folder that is not its own', root / 'foreign', b'yes\n', 'is not a folder of this script'),
             ('the home', home, b'yes\n', users),
             ('~/.codex', home / '.codex', b'yes\n', users),
             ('a codex/ that leads to ~/.codex', root / 'linked', b'yes\n', users)]
    env = {'PATH': f'{stubs}:/usr/bin:/bin', 'HOME': str(home), 'TMPDIR': str(root)}
    results = []
    for gate, folder, answer, says in cases:
        before = contents(folder), contents(home)
        code, out = answered(['--real', str(folder)], env, answer)
        wrong = None
        if code != 2 or says not in out:
            wrong = f'exit {code}: {out[-300:]}'
        elif (contents(folder), contents(home)) != before:
            wrong = 'the folder or the home changed'
        elif calls.exists():
            wrong = f'it went on to run {calls.read_text().split()}'
        results.append((gate, wrong))
    return results


def simulate():
    root = pathlib.Path(tempfile.mkdtemp(prefix='codex-live-check-'))
    print('folder:', root, flush=True)
    run = Run(root, real=False)
    results, wrong = [], 0
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        twice = pool.submit(installs_twice, run)
        gated = pool.submit(gates, root / 'gates')
        sessions = {(point, does): pool.submit(observe, run, point, root / f'{point}{i}', None, does)
                    for point, cases in SESSIONS.items() for i, does in enumerate(cases)}
        by_hand = crafted()
        for point, judge in JUDGES.items():
            print(f'{point}: {TITLES[point]}')
            rows = [(f'model that {does}', want, *sessions[point, does].result())
                    for does, want in SESSIONS[point].items()]
            rows += [(f'crafted, {what}', want, *judge(seen), None) for p, what, want, seen in by_hand if p == point]
            for what, want, result, evidence, folder in rows:
                results.append(result)
                wrong += result != want
                print(f'  {what}: {result} ({evidence}){"" if result == want else f"  <- wanted {want}"}')
                if folder:
                    print(f'    record: {folder}', flush=True)
        others = [('second install in one folder', twice.result()),
                  *((f'gate of --real, {gate}', failed) for gate, failed in gated.result())]
        for what, failed in others:
            wrong += bool(failed)
            print(f'{what}: {failed or "ok"}')
    print(f'{len(results)} results of a simulated model: {summary(results)}; with the {len(others)} other checks, '
          f'{wrong} not as wanted')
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
        result, evidence, record_folder = observe(run, point, runs / point, installed)
        results.append(result)
        print(f'{point}  {result}: {TITLES[point]} ({evidence})\n   record: {record_folder}', flush=True)
    print(f'{len(results)} points: {summary(results)}')
    return 0 if results == [CONFIRMED] * len(JUDGES) else 1


def main():
    args = sys.argv[1:]
    if args[:1] == ['--hook'] and len(args) == 3:
        return save_hook(*args[1:])
    if args and (len(args) != 2 or args[0] != '--real'):
        return refuse('usage: live.py [--real <folder>]')
    if not (P.BWRAP and P.CODEX and P.NODE):
        P.fail('needs bwrap, codex and node on PATH')
    return live(args[1]) if args else simulate()


if __name__ == '__main__':
    sys.exit(main())

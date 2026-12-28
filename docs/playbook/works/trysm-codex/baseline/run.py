#!/usr/bin/env python3
"""Reproduces the runs of baseline.md: today's plugins/trysm, unchanged, in the installed Codex.

    python3 -I docs/playbook/works/trysm-codex/baseline/run.py [--update] [scenario ...]

Linux, with codex, node, git, go and a bwrap that can unshare the network on PATH (BWRAP=<path>
chooses another). Every process of Codex gets a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its
own inside a new temporary folder and runs with no network but loopback. Without --update the
observations and the recorded hook inputs are compared with results.json and fixtures/ beside this
file, and the exit status is 1 when they differ; with scenario names, only what those scenarios
observed is compared. With --update they are written there (all scenarios only). Any other argument
is refused. The temporary folder is left in place; its path is printed.
"""
import collections
import hashlib
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
REPO = HERE.parents[4]
SCRIPTS = HERE / 'scripts'
BWRAP = os.environ.get('BWRAP') or shutil.which('bwrap')
CODEX, NODE = shutil.which('codex'), shutil.which('node')
T = pathlib.Path(tempfile.mkdtemp(prefix='codex-baseline-'))
BW = [BWRAP, '--unshare-net', '--die-with-parent', '--unshare-pid', '--dev-bind', '/', '/', '--proc', '/proc']
AGENT_ROLE = 'name = "trysm-builder"\ndescription = "Builds."\ndeveloper_instructions = "You build."\n'
EVENTS = ('PreToolUse', 'PostToolUse', 'SessionStart', 'UserPromptSubmit', 'Stop', 'SubagentStart', 'SubagentStop')
RESULTS, FIXTURES = {}, {}


def check(ok, what):
    if not ok:
        sys.exit(f'run.py: {what}')


def write(path, text, mode=None):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)
    if mode:
        path.chmod(mode)


def env_of(c):
    return {'PATH': f'{T}/nbin:/usr/bin:/bin', 'HOME': str(c / 'home'), 'CODEX_HOME': str(c / 'codex'),
            'CLAUDE_CONFIG_DIR': str(c / 'claude'), 'GIT_SSH_COMMAND': 'false'}


def run(c, *args, over=None, bwrap=(), must=True):
    r = subprocess.run([*BW, *bwrap, '--', *args], env={**env_of(c), **(over or {})}, cwd=c,
                       capture_output=True, text=True, timeout=300)
    check(r.returncode == 0 or not must, f'{args}: exit {r.returncode}: {r.stderr}')
    return r


# --- a case: its own homes, the plugin installed, recorders, a repository with a local bare remote

def recorders(c):
    rec = c / 'rec'
    # Put first on the PATH of the session: records what the plugin's shell hooks get and print.
    write(c / 'bin/sh', f'''#!/bin/dash
case ${{1-}} in */hooks/*.sh) ;; *) exec /bin/sh "$@" ;; esac
d={rec}/sh/$(date +%s%N)-$$; mkdir -p "$d"
printf '%s\\n' "$@" > "$d/args"; env > "$d/env"; pwd > "$d/pwd"; cat > "$d/stdin"
/bin/sh "$@" < "$d/stdin" > "$d/stdout" 2> "$d/stderr"; rc=$?
echo "$rc" > "$d/rc"; cat "$d/stdout"; cat "$d/stderr" >&2; exit "$rc"
''', 0o755)
    write(c / 'bin/gh', f'#!/bin/dash\nprintf \'%s\\n\' "$*" >> {rec}/gh.log\necho stub\n', 0o755)
    write(c / 'rec.sh', f'#!/bin/dash\ncat > {rec}/hook/$(date +%s%N)-$$.json\n', 0o755)


def recorder_hooks(c):
    # Hooks of CODEX_HOME, not of the plugin: they only save stdin, for every tool.
    hook = [{'matcher': '*', 'hooks': [{'type': 'command', 'command': f'/bin/dash {c}/rec.sh'}]}]
    return {e: list(hook) for e in EVENTS}


def engine_wrapper(c):
    data = c / 'codex/plugins/data/trysm-trysm/bin'
    data.mkdir(parents=True)
    shutil.copy(T / 'engine', data / 'trysm.real')
    write(data / 'trysm', wrapper(c), 0o755)


def wrapper(c):
    return f'''#!/bin/dash
d={c}/rec/engine/$(date +%s%N)-$$; mkdir -p "$d"
printf '%s\\n' "$@" > "$d/args"; cat > "$d/stdin"
"$0.real" "$@" < "$d/stdin" > "$d/stdout" 2> "$d/stderr"; rc=$?
echo "$rc" > "$d/rc"; cat "$d/stdout"; cat "$d/stderr" >&2; exit "$rc"
'''


def install(c, market):
    run(c, 'codex', 'plugin', 'marketplace', 'add', str(market))
    run(c, 'codex', 'plugin', 'add', 'trysm@trysm')


def case(name, market=None):
    c = T / name
    for d in ('home', 'codex/rules', 'claude', 'bin', 'rec/sh', 'rec/engine', 'rec/hook', 'work', 'bare'):
        (c / d).mkdir(parents=True)
    recorders(c)
    install(c, market or T / 'mp')
    write(c / 'codex/hooks.json', json.dumps({'hooks': recorder_hooks(c)}))
    engine_wrapper(c)
    w, bare = c / 'work', c / 'bare'
    run(c, 'git', 'init', '-q', '--bare', str(bare))
    run(c, 'git', 'init', '-q', '-b', 'main', str(w))
    for a in (['config', 'user.name', 'sim'], ['config', 'user.email', 'sim@example.invalid'],
              ['remote', 'add', 'origin', str(bare)], ['commit', '-q', '--allow-empty', '-m', 'start']):
        run(c, 'git', '-C', str(w), *a)
    return c


def add_role(c):
    write(c / 'codex/agents/trysm-builder.toml', AGENT_ROLE)


def add_rules(c, text=None):
    write(c / 'codex/rules/test.rules', text or
          'prefix_rule(pattern=["git", "push"], decision="prompt")\n'
          'prefix_rule(pattern=["gh", "pr", "merge"], decision="prompt")\n')


# --- one session of the simulator

def lines(path):
    return [json.loads(x) for x in path.read_text().splitlines()]


def sim(c, name, out='out', bypass=True, etc=None, **change):
    s = json.loads((SCRIPTS / f'{name}.json').read_text())
    s.update(change)
    s['path'] = ['bin']
    if bypass:
        s.setdefault('thread', {}).setdefault('config', {})['bypass_hook_trust'] = True
    write(c / f'{out}.json', json.dumps(s))
    argv = [str(T / 'codex-sim'), 'run', '-script', str(c / f'{out}.json'), '-out', str(c / out),
            '-home', str(c / 'home'), '-codex-home', str(c / 'codex'), '-work', str(c / 'work'), '-codex', CODEX]
    bwrap = ()
    if etc:  # a private /etc/codex, seen by this run only
        bwrap = ('--overlay-src', '/etc', '--tmp-overlay', '/etc')
        write(c / 'requirements.toml', etc)
        argv = ['/bin/sh', '-c', 'mkdir -p /etc/codex && cp "$1" /etc/codex/requirements.toml && shift && exec "$@"',
                'sh', str(c / 'requirements.toml'), *argv]
    # The simulator refuses the HOME and CODEX_HOME of its own process, so it gets others.
    outer = {k: str(c / 'outer' / k) for k in ('HOME', 'CODEX_HOME', 'CLAUDE_CONFIG_DIR')}
    r = run(c, *argv, over=outer, bwrap=bwrap, must=False)
    check((c / out / 'record.json').exists(), f'{name}: {r.stderr}')
    record = json.loads((c / out / 'record.json').read_text())
    check(record['network_interfaces'] == ['lo'], f'{name}: a network: {record["network_interfaces"]}')
    requests = lines(c / out / 'requests.jsonl')
    messages = lines(c / out / 'messages.jsonl')
    return {'c': c, 'record': record, 'requests': requests, 'messages': messages,
            'bodies': [(q['thread'], json.loads(q['body'])) for q in requests]}


def session(s):
    """The part of every observation: how the session went."""
    r = s['record']
    return {'ok': r['ok'], 'failures': sorted(scrub(f, s['c']) for f in r['failures']),
            'turns': r['turns']}


def scrub(value, c):
    """Removes what is of this run or of this machine; fixtures keep absolute, neutral paths."""
    text = value if isinstance(value, str) else json.dumps(value)
    text = text.replace(str(c), '/baseline').replace(str(T), '/baseline-root')
    text = re.sub(r'/tmp/codex-sim-\d+', '/baseline/sim', text)
    text = text.replace(os.path.expanduser('~'), '/baseline-user')
    text = re.sub(r'rollout-[0-9T-]{19}-', 'rollout-0000-00-00T00-00-00-', text)
    text = re.sub(r'sessions/\d{4}/\d\d/\d\d', 'sessions/0000/00/00', text)
    text = re.sub(r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}',
                  '00000000-0000-0000-0000-000000000000', text)
    text = re.sub(r'("nickname\\?":\\?")[A-Za-z0-9 ]+', r'\1Nickname', text)
    return text if isinstance(value, str) else json.loads(text)


def fixture(c, name, value):
    FIXTURES[name] = scrub(value, c)


def hook_inputs(c, *events):
    out = [json.loads(f.read_text()) for f in sorted((c / 'rec/hook').iterdir())]
    return [d for d in out if d['hook_event_name'] in events]


def recorded(c, kind):
    """The plugin's shell hooks (kind 'sh') or its engine calls (kind 'engine'), in order."""
    out = []
    for d in sorted((c / 'rec' / kind).iterdir()):
        read = {f.name: f.read_text() for f in d.iterdir()}
        args = read['args'].splitlines()
        if kind == 'sh':
            read['name'] = pathlib.Path(args[0]).name
        else:
            read['name'] = ' '.join(args[:2]) if args[0] != 'gate-task' else ' '.join(args[:3])
            if args[0] == 'projection':
                read['name'] = ' '.join(args)
            if args[:3] == ['gate-task', '--plugin', '--embedded-contract']:
                read['name'] = 'gate-task --plugin --embedded-contract'
        try:
            read['input'] = json.loads(read['stdin'])
        except json.JSONDecodeError:
            read['input'] = {}
        out.append(read)
    return out


def hooks_of_call(c, call_id):
    """What of the plugin ran on one tool call, for each event."""
    out = {}
    for kind in ('sh', 'engine'):
        for h in recorded(c, kind):
            if h['input'].get('tool_use_id') == call_id:
                out.setdefault(h['input']['hook_event_name'], []).append(h['name'])
    return {event: {n: names.count(n) for n in sorted(set(names))} for event, names in out.items()}


def every_call(c):
    """hooks_of_call for each call the plugin ran on; 'no call' is what ran on none."""
    ids = {h['input'].get('tool_use_id') for kind in ('sh', 'engine') for h in recorded(c, kind)}
    return {i or 'no call': hooks_of_call(c, i) for i in ids}


def per_call(pairs):
    """(call, what) pairs as {call: {what: how many times}}."""
    out = {}
    for call, what in pairs:
        counts = out.setdefault(call or 'no call', {})
        counts[what] = counts.get(what, 0) + 1
    return out


def printed(hooks, name):
    """What the shell hook `name` printed on each call it ran on, silence included."""
    return per_call((h['input'].get('tool_use_id'), h['stdout'].strip()) for h in hooks if h['name'] == name)


def outputs(s):
    """call_id -> what Codex answered the model for it."""
    out = {}
    for _, body in s['bodies']:
        for i in body['input']:
            if i['type'] in ('function_call_output', 'custom_tool_call_output'):
                text = i['output'] if isinstance(i['output'], str) else ''.join(x.get('text', '') for x in i['output'])
                out[i['call_id']] = scrub(text.split('Output:\n')[-1].strip(), s['c'])
    return out


def offered(body):
    """The names of the tools a request offers, however the model takes them."""
    tools = list(body.get('tools', []))
    for i in body['input']:
        if i['type'] == 'additional_tools':
            tools += i['tools']
    names = []
    for t in tools:
        inner = [f"{t['name']}.{x['name']}" for x in t.get('tools', [])]
        names += inner or [t.get('name') or t['type']]
    return sorted(names)


def spawn_schema(body):
    found = []

    def walk(v):
        if isinstance(v, dict):
            if v.get('name') == 'spawn_agent' and 'parameters' in v:
                found.append(v['parameters'])
            for x in v.values():
                walk(x)
        elif isinstance(v, list):
            for x in v:
                walk(x)
    walk(body)
    if not found:
        return None
    p = found[0]['properties']
    return {'properties': sorted(p), 'message_declared_encrypted': bool(p.get('message', {}).get('encrypted'))}


def developer_text(body):
    return '\n'.join(x.get('text', '') for i in body['input'] if i['type'] == 'message' for x in i['content'])


def hook_runs(s):
    return [m['message']['params']['run'] for m in s['messages']
            if m['dir'] == 'recv' and m.get('message', {}).get('method') == 'hook/completed']


def asked(s):
    """The command of each approval Codex asked its client for."""
    out = []
    for a in s['record']['approvals'] or []:
        cmd = a['params'].get('command') or a['params'].get('reason') or a['method']
        out.append(scrub(re.sub(r"^/\S*?(?:ba|da)?sh -l?c ", '', cmd), s['c']))
    return out


def pushed(c):
    return run(c, 'git', '-C', str(c / 'bare'), 'for-each-ref', '--format=%(refname)').stdout.split()


def gh_log(c):
    p = c / 'rec/gh.log'
    return p.read_text().splitlines() if p.exists() else []


def answer(s, call_id):
    return outputs(s).get(call_id)


# --- scenarios

def base():
    c = case('base')
    s = sim(c, 'base')
    o = RESULTS['base'] = session(s)
    installed = c / 'codex/plugins/cache/trysm/trysm/local'
    o['installed_plugin_equals_repository'] = tree(installed) == tree(REPO / 'plugins/trysm')
    o['engine_release_file_installed'] = (installed / '.claude-plugin/engine.release').exists()
    # The hooks run bin/trysm: it is still the recorder, it recorded calls, and what it runs is the build.
    data = c / 'codex/plugins/data/trysm-trysm/bin'
    o['engine_that_ran_is_the_built_one'] = (bool(recorded(c, 'engine')) and (data / 'trysm').read_text() == wrapper(c)
                                             and digest(data / 'trysm.real') == digest(T / 'engine'))
    sh = recorded(c, 'sh')
    o['fetch_engine'] = [(h['rc'].strip(), h['stdout'], h['stderr']) for h in sh if h['name'] == 'fetch-engine.sh']
    o['calls'] = every_call(c)
    o['outputs'] = outputs(s)
    # The id of a hook run of a tool call ends with the id of the call, after the path of its file.
    o['hook_problems'] = per_call(
        (h['id'].split(h['sourcePath'])[-1].lstrip(':'),
         scrub(json.dumps([h['eventName'], h['source'], h['status'], h['entries']]), c))
        for h in hook_runs(s) if h['status'] != 'completed')
    o['ask_sh_stdout'] = printed(sh, 'ask.sh')
    o['commit_check_stdout'] = scrub(printed(sh, 'commit-check.sh'), c)
    o['approvals_asked'] = asked(s)
    o['bare_refs'] = pushed(c)
    o['gh_calls'] = gh_log(c)
    hook_env = dict(x.split('=', 1) for x in next(h for h in sh if h['name'] == 'ask.sh')['env'].splitlines() if '=' in x)
    o['hook_env'] = {k: scrub(v, c) for k, v in sorted(hook_env.items())
                     if k.startswith(('CLAUDE', 'PLUGIN')) or k in ('CODEX_HOME', 'SHELL')}
    o['hook_cwd'] = scrub(next(h for h in sh if h['name'] == 'ask.sh')['pwd'].strip(), c)
    first = s['bodies'][0][1]
    last = s['bodies'][-1][1]
    o['tools_offered'] = offered(first)
    skill = developer_text(last)
    o['skill_loaded_into_request'] = '<skill>' in skill and 'trysm:role-chain' in skill
    o['plugin_root_variable_literal_in_loaded_skill'] = '${CLAUDE_PLUGIN_ROOT}' in skill
    o['skill_files_naming_plugin_root'] = sum('CLAUDE_PLUGIN_ROOT' in f.read_text()
                                              for f in (installed / 'skills').rglob('*.md'))
    style = [x for x in (installed / 'output-styles/trysm.md').read_text().split('---', 2)[2].splitlines() if len(x) > 60]
    everything = json.dumps([b for _, b in s['bodies']])
    o['output_style_lines'] = len(style)
    o['output_style_lines_sent_to_model'] = sum(json.dumps(x)[1:-1] in everything for x in style)
    # .atl/ is left out: whether the registry is there depends on the order of hooks that run at once.
    o['work_files'] = [f for f in s['record']['work_files'] if not f.startswith('.atl/')]
    pre = {d['tool_use_id']: d for d in hook_inputs(c, 'PreToolUse')}
    fixture(c, 'pretooluse-bash', pre['push'])
    fixture(c, 'pretooluse-apply-patch', pre['patch'])
    fixture(c, 'posttooluse-bash', next(d for d in hook_inputs(c, 'PostToolUse') if d['tool_use_id'] == 'echo'))
    for event in ('SessionStart', 'UserPromptSubmit', 'Stop'):
        fixture(c, event.lower(), hook_inputs(c, event)[0])


def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()


def tree(root):
    return {str(p.relative_to(root)): (digest(p), bool(p.stat().st_mode & 0o100))
            for p in sorted(root.rglob('*')) if p.is_file()}


def launches():
    for name in ('v1-plain', 'v1-encrypted', 'v2-plain', 'v2-encrypted', 'v2-no-field', 'v1-code-mode'):
        c = case(name)
        add_role(c)
        s = sim(c, name)
        o = RESULTS[f'launch {name}'] = session(s)
        pre = [d for d in hook_inputs(c, 'PreToolUse') if 'spawn_agent' in d['tool_name']]
        o['hook_tool_name'] = [d['tool_name'] for d in pre]
        o['hook_tool_input'] = [d['tool_input'] for d in pre]
        o['hook_input_keys'] = [sorted(d) for d in pre]
        # A launch made from code mode has an id of its own.
        spawn = pre[0]['tool_use_id'] if pre else 'spawn'
        o['plugin_hooks_that_ran'] = hooks_of_call(c, spawn)
        engine = recorded(c, 'engine')
        o['gate_and_guard'] = [[h['name'], h['rc'].strip(), h['stdout'].strip(), h['stderr'].strip()]
                               for h in sorted(engine, key=lambda h: h['name'])
                               if h['input'].get('tool_use_id') == spawn and h['input']['hook_event_name'] == 'PreToolUse'
                               and h['name'].startswith(('gate-task', 'roles'))]
        o['answer_to_parent'] = answer(s, 'spawn')
        o['child_threads'] = sorted(t for t in s['record']['threads'] if t != 'main')
        got = []
        for thread, body in s['bodies']:
            if thread != 'main':
                got = [{'type': i['type'], 'role': i.get('role'), 'content': i['content']}
                       for i in body['input'] if i.get('role') == 'user' or i['type'] == 'agent_message'][-1:]
        o['child_received'] = got
        o['subagent_start'] = [d['agent_type'] for d in hook_inputs(c, 'SubagentStart')]
        o['user_prompt_submit_prompts'] = [scrub(d['prompt'], c) for d in hook_inputs(c, 'UserPromptSubmit')]
        o['spawn_schema_in_first_request'] = spawn_schema(s['bodies'][0][1])
        o['tools_offered'] = offered(s['bodies'][0][1])
        if pre:
            fixture(c, f'pretooluse-spawn-{name}', pre[0])
        if name in ('v1-plain', 'v2-plain'):
            fixture(c, f'subagentstart-{name[:2]}', hook_inputs(c, 'SubagentStart')[0])


def agents():
    for name, role in (('agents-without-file', False), ('agents-with-file', True)):
        c = case(name)
        if role:
            add_role(c)
        for version, script in (('v1', 'agents'), ('v2', 'agents-v2')):
            s = sim(c, script, out=version)
            everything = json.dumps([b for _, b in s['bodies']])
            RESULTS[f'{name} {version}'] = {
                **session(s), 'answers': outputs(s), 'role_of_the_file_listed_to_model': 'trysm-builder' in everything,
                'plugin_role_listed_to_model': 'trysm:builder' in json.dumps(
                    [i for _, b in s['bodies'] for i in b['input'] if i['type'] in ('additional_tools', 'tool_search_output')]
                    + [b.get('tools') for _, b in s['bodies']]),
                'spawn_schema': spawn_schema([b for _, b in s['bodies']]),
                'child_threads': sorted(t for t in s['record']['threads'] if t != 'main')}


def rules():
    c = case('rules')
    add_rules(c)
    check_ = {}
    for cmd in (['git', 'push', 'origin', 'main'], ['gh', 'pr', 'merge', '1'], ['gh', 'pr', 'view', '1'],
                ['git', '-C', 'dir', 'push']):
        r = run(c, 'codex', 'execpolicy', 'check', '--rules', str(c / 'codex/rules/test.rules'), '--', *cmd)
        check_[' '.join(cmd)] = json.loads(r.stdout)
    s = sim(c, 'rules')
    o = RESULTS['rules'] = session(s)
    o['execpolicy_check'] = check_
    o['approvals_asked'] = asked(s)
    o['outputs'] = outputs(s)


def late_rules():
    c = case('late')
    s = sim(c, 'late-rules')
    o = RESULTS['rules written during a session'] = session(s)
    o['approvals_asked_in_that_session'] = asked(s)
    o['bare_refs_after'] = pushed(c)
    s = sim(c, 'push-once', out='next')
    o['approvals_asked_in_the_next_session'] = asked(s)
    o['next_session_ok'] = s['record']['ok']


def plugin_rules():
    market = T / 'mp-rules'
    shutil.copytree(T / 'mp', market)
    plugin = market / 'plugins/trysm'
    write(plugin / 'rules/test.rules', 'prefix_rule(pattern=["git", "push"], decision="prompt")\n')
    manifest = json.loads((plugin / '.claude-plugin/plugin.json').read_text())
    manifest['rules'] = './rules/'
    write(plugin / '.claude-plugin/plugin.json', json.dumps(manifest))
    c = case('plugin-rules', market=market)
    s = sim(c, 'push-on-request')
    o = RESULTS['rules inside a plugin (test copy)'] = session(s)
    o['rules_file_installed'] = (c / 'codex/plugins/cache/trysm/trysm/local/rules/test.rules').exists()
    o['approvals_asked'] = asked(s)
    o['bare_refs'] = pushed(c)


EXEC = '''
import http.server, json, subprocess, sys, threading
steps = [[{"type": "function_call", "call_id": "push", "name": "exec_command",
           "arguments": json.dumps({"cmd": "git push origin main"})}],
         [{"type": "message", "role": "assistant", "content": [{"type": "output_text", "text": "Done."}]}]]
bodies = []
class Model(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):
        bodies.append(json.loads(self.rfile.read(int(self.headers["content-length"]))))
        self.send_response(200); self.send_header("content-type", "text/event-stream"); self.end_headers()
        events = [{"type": "response.created", "response": {"id": "r"}}]
        events += [{"type": "response.output_item.done", "item": i} for i in steps.pop(0)]
        events += [{"type": "response.completed", "response": {"id": "r", "usage": {"input_tokens": 0,
            "input_tokens_details": None, "output_tokens": 0, "output_tokens_details": None, "total_tokens": 0}}}]
        for e in events:
            self.wfile.write(f"event: {e['type']}\\ndata: {json.dumps(e)}\\n\\n".encode())
server = http.server.HTTPServer(("127.0.0.1", 0), Model)
threading.Thread(target=server.serve_forever, daemon=True).start()
q = json.dumps
args = ["codex", "exec", "-C", sys.argv[1], "-s", "danger-full-access", "-m", "gpt-5.5"]
for s in ['model_provider="sim"', 'model_providers.sim.name="sim"',
          f'model_providers.sim.base_url="http://127.0.0.1:{server.server_port}/v1"',
          'model_providers.sim.wire_api="responses"', 'model_providers.sim.requires_openai_auth=false',
          'model_providers.sim.supports_websockets=false', 'check_for_update_on_startup=false']:
    args += ["-c", s]
r = subprocess.run(args + ["go"], capture_output=True, text=True, stdin=subprocess.DEVNULL, timeout=60)
out = [i["output"] for i in bodies[-1]["input"] if i.get("call_id") == "push" and i["type"] == "function_call_output"]
print(json.dumps({"exit": r.returncode, "answer_to_model": out}))
'''


def codex_exec():
    c = case('exec')
    add_rules(c)
    write(c / 'exec_model.py', EXEC)
    r = run(c, shutil.which('python3'), '-I', str(c / 'exec_model.py'), str(c / 'work'))
    o = RESULTS['codex exec with a prompt rule'] = json.loads(r.stdout.splitlines()[-1])
    o['bare_refs'] = pushed(c)


def reviewer():
    c = case('reviewer')
    add_rules(c)
    s = sim(c, 'auto-review')
    o = RESULTS['configured reviewer answers a prompt rule'] = session(s)
    o['approvals_asked_of_the_user'] = asked(s)
    o['reviewer_requests'] = sum(t != 'main' for t, _ in s['bodies'])
    o['bare_refs'] = pushed(c)


def prompt_user():
    c = case('prompt-user')
    add_rules(c, 'prefix_rule(pattern=["git", "push"], decision="prompt-user")\n')
    r = run(c, 'codex', 'execpolicy', 'check', '--rules', str(c / 'codex/rules/test.rules'),
            '--', 'git', 'push', must=False)
    o = RESULTS['prompt-user in a rules file of the user'] = {
        'execpolicy_check_exit': r.returncode, 'execpolicy_check_stderr': scrub(r.stderr.strip(), c)}
    s = sim(c, 'push-on-request')
    o['session'] = session(s)
    o['approvals_asked'] = asked(s)
    o['bare_refs'] = pushed(c)
    o['warnings'] = sorted({scrub(json.dumps(m['message']['params']), c) for m in s['messages'] if m['dir'] == 'recv'
                            and m.get('message', {}).get('method') in ('configWarning', 'warning')
                            and 'rule' in json.dumps(m['message'])})
    c = case('managed')
    managed = '[rules]\nprefix_rules = [{ pattern = [{ token = "git" }, { token = "push" }], decision = "prompt-user" }]\n'
    s = sim(c, 'push-auto-review-client', etc=managed)
    o = RESULTS['prompt-user in managed requirements.toml'] = session(s)
    o['outputs'] = outputs(s)
    o['server_requests_resolved_unseen'] = sum(m.get('message', {}).get('method') == 'serverRequest/resolved'
                                               for m in s['messages'])
    o['approvals_asked_of_the_user'] = asked(s)
    o['reviewer_requests'] = sum(t != 'main' for t, _ in s['bodies'])
    o['bare_refs'] = pushed(c)


def context():
    c = case('context')
    wiki = 'WIKI-START\nLast audit: never\n' + ('A line of the wiki, to fill the budget it has.\n' * 33) + 'WIKI-END\n'
    write(c / 'work/docs/playbook/README.md', wiki)
    hooks = recorder_hooks(c)
    for mark, extra in (('BIG', {}), ('WIDE', {'additionalContextLimit': 10000})):
        write(c / f'{mark}.txt', f'{mark}-START\n' + 'x' * 12000 + f'\n{mark}-END\n')
        hooks['SessionStart'].append({'hooks': [{'type': 'command', 'command': f'/usr/bin/cat {c}/{mark}.txt', **extra}]})
    write(c / 'codex/hooks.json', json.dumps({'hooks': hooks}))
    s = sim(c, 'say')
    o = RESULTS['context at session start'] = session(s)
    text = developer_text(s['bodies'][0][1])
    plugin = next(h for h in recorded(c, 'sh') if h['name'] == 'session-start.sh')['stdout']
    o['rules_bytes'] = (REPO / 'plugins/trysm/rules.md').stat().st_size
    o['wiki_bytes'] = len(wiki)
    o['plugin_session_start_output_bytes'] = len(plugin.encode())
    o['plugin_session_start_output_whole_in_first_request'] = plugin.strip() in text
    o['wiki_printed'] = 'WIKI-START' in text and 'WIKI-END' in text
    for mark in ('BIG', 'WIDE'):
        o[f'{mark}_whole_in_request'] = (c / f'{mark}.txt').read_text().strip() in text
    o['spill_notices'] = sorted(set(scrub(x, c) for x in re.findall(r'[^\n]*hook_outputs[^\n]*', text)))
    o['spill_notices'] = [re.sub(r'/\S*hook_outputs/\S+', '<temp>/hook_outputs/<thread>/<id>.txt', x) for x in o['spill_notices']]


def markets():
    c = case('markets')
    both, repo, sub = c / 'both', c / 'repo', c / 'subdir'
    for folder, mark in (('agents-copy', 'from-agents'), ('claude-copy', 'from-claude')):
        shutil.copytree(REPO / 'plugins/trysm', both / 'plugins' / folder)
        write(both / 'plugins' / folder / f'{mark}.txt', mark)
    entry = lambda src: json.dumps({'name': 'two', 'owner': {'name': 'x'}, 'plugins': [{'name': 'trysm', 'source': src}]})
    write(both / '.agents/plugins/marketplace.json', entry('./plugins/agents-copy'))
    write(both / '.claude-plugin/marketplace.json', entry('./plugins/claude-copy'))
    o = RESULTS['two marketplace files'] = {}
    run(c, 'codex', 'plugin', 'marketplace', 'add', str(both))
    run(c, 'codex', 'plugin', 'add', 'trysm@two')
    o['installed_marks'] = sorted(p.name for p in (c / 'codex/plugins/cache/two').rglob('from-*.txt'))
    shutil.copytree(REPO / 'plugins/trysm', repo / 'plugins/trysm')
    run(c, 'git', 'init', '-q', '-b', 'main', str(repo))
    for a in (['add', '-A'], ['-c', 'user.name=sim', '-c', 'user.email=sim@example.invalid', 'commit', '-qm', 'plugin']):
        run(c, 'git', '-C', str(repo), *a)
    write(sub / '.claude-plugin/marketplace.json', json.dumps({'name': 'sub', 'owner': {'name': 'x'}, 'plugins': [
        {'name': 'trysm', 'source': {'source': 'git-subdir', 'url': f'file://{repo}', 'path': 'plugins/trysm', 'ref': 'main'}}]}))
    run(c, 'codex', 'plugin', 'marketplace', 'add', str(sub))
    r = run(c, 'codex', 'plugin', 'add', 'trysm@sub', must=False)
    found = list((c / 'codex/plugins/cache/sub').glob('trysm/*'))
    o['git_subdir'] = {'exit': r.returncode, 'stderr': scrub(re.sub(r'WARNING: proceeding.*\n?', '', r.stderr).strip(), c),
                       'installed_equals_repository': bool(found) and tree(found[0]) == tree(REPO / 'plugins/trysm')}


def rpc(c, *calls):
    """Requests to a codex app-server of its own, for what the simulator does not send."""
    p = subprocess.Popen([*BW, '--', 'codex', 'app-server'], env=env_of(c), cwd=c / 'work', text=True,
                         stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)

    def send(m):
        p.stdin.write(json.dumps(m) + '\n')
        p.stdin.flush()

    def wait(i):
        for line in p.stdout:
            m = json.loads(line)
            if m.get('id') == i and 'method' not in m:
                check('error' not in m, f'app-server: {m.get("error")}')
                return m['result']
        check(False, 'app-server ended early')

    send({'id': 0, 'method': 'initialize', 'params': {'clientInfo': {'name': 'baseline', 'version': '0'},
                                                     'capabilities': {'experimentalApi': True}}})
    wait(0)
    send({'method': 'initialized'})
    out = []
    for i, (method, params) in enumerate(calls, 1):
        send({'id': i, 'method': method, 'params': params})
        out.append(wait(i))
    p.stdin.close()
    p.wait(timeout=60)
    return out


def trust():
    market = T / 'mp-trust'
    shutil.copytree(T / 'mp', market)
    c = case('trust', market=market)
    listing = ('hooks/list', {'cwds': [str(c / 'work')]})

    def plugin_hooks():
        return [h for h in rpc(c, listing)[0]['data'][0]['hooks'] if h['source'] == 'plugin']

    def statuses(hooks):
        return {k: sum(h['trustStatus'] == k for h in hooks) for k in sorted({h['trustStatus'] for h in hooks})}

    def executed():
        # What the recorders saw of the plugin: its shell scripts and its engine. Not its inline commands.
        return collections.Counter(h['name'] for kind in ('sh', 'engine') for h in recorded(c, kind))

    def state(before, s):
        plugin = [h for h in hook_runs(s) if h['source'] == 'plugin']
        errors = sorted({e['text'] for h in plugin for e in h['entries'] if e['kind'] == 'error'})
        return {'ok': s['record']['ok'], 'plugin_hook_statuses': {k: sum(h['status'] == k for h in plugin)
                for k in sorted({h['status'] for h in plugin})}, 'errors': errors,
                'scripts_and_engine_calls_executed': dict(executed() - before)}

    hooks = plugin_hooks()
    o = RESULTS['trust of the plugin hooks'] = {'after_install': statuses(hooks)}
    listed = rpc(c, listing)[0]['data'][0]
    o['hooks_list_warnings_and_errors'] = scrub([listed['warnings'], listed['errors']], c)
    o['session_untrusted'] = state(executed(), sim(c, 'say', out='untrusted', bypass=False))
    # What /hooks of the TUI writes, by the same request.
    value = {h['key']: {'trusted_hash': h['currentHash']} for h in hooks}
    rpc(c, ('config/batchWrite', {'edits': [{'keyPath': 'hooks.state', 'value': value, 'mergeStrategy': 'upsert'}],
                                  'reloadUserConfig': True}))
    hooks = plugin_hooks()
    o['after_trusting'] = statuses(hooks)
    o['current_hash_shape'] = sorted({re.sub(r'[0-9a-f]{64}', '<hex>', h['currentHash']) for h in hooks})
    o['config_toml_keys'] = sorted({x.split(' =')[0] for x in (c / 'codex/config.toml').read_text().splitlines()
                                    if x.startswith('trusted')})
    o['session_trusted_without_bypass'] = state(executed(), sim(c, 'say', out='trusted', bypass=False))
    # An update that changes a file that is not a hook.
    with (market / 'plugins/trysm/NOTICE').open('a') as f:
        f.write('one more line\n')
    run(c, 'codex', 'plugin', 'add', 'trysm@trysm')
    o['after_update_of_another_file'] = statuses(plugin_hooks())
    o['session_after_update'] = state(executed(), sim(c, 'say', out='updated', bypass=False))


def questions():
    for name, script in (('default mode', 'question-default'), ('plan mode', 'question-plan'),
                         ('default mode with the flag', 'question-flag')):
        c = case('questions-' + script)
        s = sim(c, script)
        o = RESULTS[f'question with options, {name}'] = session(s)
        o['answers'] = outputs(s)
        o['client_requests'] = [a['method'] for a in s['record']['approvals'] or []]
        o['tool_offered'] = [n for n in offered(s['bodies'][0][1]) if 'user_input' in n]
        o['plugin_hooks_that_ran_on_it'] = hooks_of_call(c, 'ask')
        if name == 'plan mode':
            fixture(c, 'pretooluse-request-user-input',
                    next(d for d in hook_inputs(c, 'PreToolUse') if d['tool_use_id'] == 'ask'))
    # The gpt-6 models are offered a second tool, which does not wait for the answer.
    c = case('questions-question-async')
    s = sim(c, 'question-async')
    o = RESULTS['question with options, request_user_input_async in default mode'] = session(s)
    o['answers'] = outputs(s)
    o['client_requests'] = [a['method'] for a in s['record']['approvals'] or []]
    o['tool_offered'] = [n for n in offered(s['bodies'][0][1]) if 'user_input' in n]
    o['item_sent_to_the_client'] = [
        {k: m['message']['params']['item'].get(k) for k in ('type', 'delivery', 'text', 'questions')}
        for m in s['messages'] if m['dir'] == 'recv' and m.get('message', {}).get('method') == 'item/completed'
        and m['message']['params']['item'].get('delivery') == 'async']
    o['plugin_hooks_that_ran_on_it'] = hooks_of_call(c, 'ask')
    fixture(c, 'pretooluse-request-user-input-async',
            next(d for d in hook_inputs(c, 'PreToolUse') if d['tool_use_id'] == 'ask'))
    c = T / 'questions-question-default'
    r = run(c, 'codex', 'features', 'list')
    RESULTS['feature default_mode_request_user_input'] = next(
        ' '.join(x.split()) for x in r.stdout.splitlines() if x.startswith('default_mode_request_user_input'))


SCENARIOS = (base, launches, agents, rules, late_rules, plugin_rules, codex_exec, reviewer, prompt_user,
             context, markets, trust, questions)


def main():
    update = '--update' in sys.argv
    names = [a for a in sys.argv[1:] if a != '--update']
    known = [f.__name__ for f in SCENARIOS]
    unknown = ' '.join(a for a in names if a not in known)
    check(not unknown, f'no such scenario or option: {unknown}; the scenarios are {" ".join(known)}')
    check(not (update and names), '--update takes all scenarios')
    check(BWRAP and CODEX and NODE and shutil.which('go'), 'needs bwrap, codex, node and go on PATH')
    print('temporary folder:', T)
    (T / 'nbin').mkdir()
    (T / 'nbin/node').symlink_to(NODE)
    (T / 'nbin/codex').symlink_to(CODEX)
    for tool in ('memorycard', 'trysm'):
        check(not any(os.path.exists(f'{d}/{tool}') for d in ('/usr/bin', '/bin')), f'{tool} is on the runs\' PATH')
    subprocess.run(['go', 'build', '-o', T / 'codex-sim', '.'], cwd=REPO / 'tools/codex-sim', check=True)
    subprocess.run(['go', 'build', '-o', T / 'engine', './cmd'], cwd=REPO / 'engine', check=True,
                   env={**os.environ, 'CGO_ENABLED': '0'})
    shutil.copytree(REPO / 'plugins/trysm', T / 'mp/plugins/trysm')
    write(T / 'mp/.claude-plugin/marketplace.json', json.dumps(
        {'name': 'trysm', 'owner': {'name': 'trysm'}, 'plugins': [{'name': 'trysm', 'source': './plugins/trysm'}]}))
    (T / 'version').mkdir()
    for d in ('home', 'codex', 'claude'):
        (T / 'version' / d).mkdir()
    RESULTS['codex'] = run(T / 'version', 'codex', '--version').stdout.strip()
    for f in SCENARIOS:
        if not names or f.__name__ in names:
            print('scenario', f.__name__, flush=True)
            f()
    # A named run is compared as the committed record with what it ran put in place.
    results = {**json.loads((HERE / 'results.json').read_text()), **RESULTS} if names else RESULTS
    got = {'results.json': results,**{f'fixtures/{n}.json': v for n, v in FIXTURES.items()}}
    text = {n: json.dumps(v, indent=1, sort_keys=True) + '\n' for n, v in got.items()}
    out = HERE if update else T / 'out'
    for n, t in text.items():
        write(out / n, t)
    print('written to', out)
    if update:
        return 0
    differ = [n for n, t in text.items() if not (HERE / n).exists() or (HERE / n).read_text() != t]
    if not names:
        differ += [f'fixtures/{p.name}' for p in (HERE / 'fixtures').glob('*.json') if f'fixtures/{p.name}' not in text]
    print('differs from the committed record:' if differ else 'equal to the committed record', *differ)
    return 1 if differ else 0


if __name__ == '__main__':
    sys.exit(main())

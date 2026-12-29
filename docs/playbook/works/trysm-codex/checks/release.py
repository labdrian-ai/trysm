#!/usr/bin/env python3
"""Installs a trial release of plugins/trysm-codex in an isolated Codex and runs the engine it downloads (U6a).

    python3 -I docs/playbook/works/trysm-codex/checks/release.py release-test-<n>
        [--git-url URL] [--curl-config FILE]

Linux, with codex, node and git, and the network: the plugin and the engine come from GitHub. It makes, in a
new temporary folder, a marketplace of Codex whose entry trysm is of source git-subdir, with the plugin's
tag of the trial, trysm--release-test-<n>, as its ref, and installs trysm@trysm with `codex plugin add`.
Codex gets a PATH, a HOME, a CODEX_HOME and a CLAUDE_CONFIG_DIR of its own, and GIT_SSH_COMMAND=false.

It exits 1 unless: Codex sends no warning as it adds and installs; `codex plugin list --json` gives the
version 0.0.0-test.<n> for the installed plugin; the installed .codex-plugin/engine.release names the
binaries of the trial's GitHub release and a sha256 for each; the command of hooks/shell.json that runs
hooks/fetch-engine.sh, run with CLAUDE_PLUGIN_ROOT and CLAUDE_PLUGIN_DATA as Codex sets them, says nothing
and leaves an engine; and that engine, asked by `roles builder-guard --plugin`, denies a launch of
trysm-builder with no `Spec:` line. Each step that passes is printed.

To rehearse with no tag on GitHub: --git-url takes the plugin from another repository, such as a local
file:// one, and --curl-config is copied to the isolated HOME as .curlrc, with which the download can be
sent to a local server (connect-to and cacert). The temporary folder is left in place; its path is printed.
"""
import importlib.util
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve()
sys.dont_write_bytecode = True  # plugin.py is loaded as a module; leave no cache beside it
_spec = importlib.util.spec_from_file_location('plugin_check', HERE.with_name('plugin.py'))
P = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(P)

REPOSITORY = 'https://github.com/labdrian-ai/trysm'
USAGE = 'usage: release.py release-test-<n> [--git-url URL] [--curl-config FILE]'


def fail(what):
    sys.exit(f'release.py: {what}')


def arguments(args):
    """The tag and the value of each option."""
    options = {'--git-url': REPOSITORY + '.git', '--curl-config': None}
    if not args or len(args) % 2 == 0 or any(name not in options for name in args[1::2]):
        fail(USAGE)
    options.update(zip(args[1::2], args[2::2]))
    number = re.fullmatch(r'release-test-([0-9]+)', args[0])
    if not number:
        fail(USAGE)
    return args[0], number[1], options


def command(codex, args, stdin='', **extra):
    """What args printed, given stdin and run in the isolated environment."""
    env = {**codex.env, **extra}
    r = subprocess.run(args, env=env, cwd=codex.t / 'work', input=stdin, capture_output=True,
                       text=True, timeout=P.WAIT)
    if r.returncode:
        fail(f'{" ".join(map(str, args))}: exit {r.returncode}: {(r.stdout + r.stderr).strip()}')
    return r.stdout


def main():
    tag, number, options = arguments(sys.argv[1:])
    version = f'0.0.0-test.{number}'
    if not (P.CODEX and P.NODE):
        fail('needs codex and node on PATH')
    t = pathlib.Path(tempfile.mkdtemp(prefix='codex-release-check-'))
    print('temporary folder:', t)
    market = t / 'market'
    (market / '.agents/plugins').mkdir(parents=True)
    (market / '.agents/plugins/marketplace.json').write_text(json.dumps(
        {'name': 'trysm', 'plugins': [{'name': 'trysm', 'source': {
            'source': 'git-subdir', 'url': options['--git-url'], 'path': 'plugins/trysm-codex',
            'ref': f'trysm--{tag}'}}]}))

    codex = P.Codex(t)
    codex.bwrap = []  # plugin.py takes the network away; here the plugin and the engine come from it
    if options['--curl-config']:
        shutil.copyfile(options['--curl-config'], t / 'home/.curlrc')
    warnings = codex.run('plugin', 'marketplace', 'add', str(market)) + codex.run('plugin', 'add', 'trysm@trysm')
    if warnings:
        fail('Codex warned: ' + '; '.join(warnings))

    listed = json.loads(command(codex, ['codex', 'plugin', 'list', '--json']))['installed']
    got = [p.get('version') for p in listed if p.get('pluginId') == 'trysm@trysm']
    if got != [version]:
        fail(f'Codex gives the versions {got} for trysm@trysm, want {version}')
    print('installed by Codex, version', version)

    installed = list((t / 'codex/plugins/cache/trysm/trysm').glob('*'))
    if len(installed) != 1:
        fail(f'installed folders: {installed}')
    root = installed[0]
    release = root / '.codex-plugin/engine.release'
    if not release.is_file():
        fail(f'the installed plugin holds no {release.relative_to(root)}')
    want = (re.escape(f'url {REPOSITORY}/releases/download/{tag}\n') +
            ''.join(rf'[0-9a-f]{{64}}  trysm-linux-{arch}\n' for arch in ('amd64', 'arm64')))
    if not re.fullmatch(want, release.read_text()):
        fail(f'engine.release does not name the binaries of {tag}: {release.read_text()!r}')
    print('engine.release names the release', tag)

    hooks = json.loads((root / 'hooks/shell.json').read_text())['hooks']['SessionStart']
    fetch = [h['command'] for entry in hooks for h in entry['hooks'] if 'fetch-engine.sh' in h['command']]
    if len(fetch) != 1:
        fail(f'hooks/shell.json has {len(fetch)} commands that run fetch-engine.sh')
    data = t / 'codex/plugins/data/trysm-trysm'
    said = command(codex, ['sh', '-c', fetch[0]], CLAUDE_PLUGIN_ROOT=str(root), CLAUDE_PLUGIN_DATA=str(data))
    engine = data / 'bin/trysm'
    if said or not engine.is_file():
        fail(f'the download hook left {"an" if engine.is_file() else "no"} engine and said: {said!r}')
    print('the download hook left the engine')

    launch = {'tool_name': 'spawn_agent', 'tool_input': {'agent_type': 'trysm-builder', 'message': 'build it'}}
    answer = command(codex, [str(engine), 'roles', 'builder-guard', '--plugin'], stdin=json.dumps(launch))
    try:
        decision = json.loads(answer)['hookSpecificOutput']['permissionDecision']
    except (ValueError, KeyError, TypeError):
        decision = None
    if decision != 'deny':
        fail(f'the engine did not deny a launch of the builder with no Spec: line: {answer!r}')
    print('the engine denies a launch of the builder with no Spec: line')
    return 0


if __name__ == '__main__':
    sys.exit(main())

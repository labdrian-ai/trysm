# codex-sim

Drives a real session of the installed Codex CLI, with no account by default: a local server plays the model and answers from a script. With `-real` the model is that of an account. A client of `codex app-server` sends the user's turns, accepts or refuses each approval as the script says, and records the session. `codex exec` would not serve, since it never asks.

With the local server it shows what Codex does with a given answer of a model: hooks, command rules, approvals, agent launches. It does not show what a real model would answer; only `-real` does.

Run by hand from this folder, and by the checks of the CI job "Codex Plugin Checks"; it is not deployed and not in the plugin. Linux only. Built against codex-cli 0.167.0.

## Run

```
go run . run -script testdata/approvals.json -out /tmp/codex-sim-record
```

It needs `codex`, `git` and `node` on your `PATH`, and `bwrap` when the machine has a network or `-real` is set. Exit code: 0 the session went as the script says, 1 it did not, 2 no session started (bad usage, bad script, `-out` already holds a record, a folder of the user, no way to leave the network or, with `-real`, no `bwrap` that works, `codex --version` failing or too slow).

| Flag | Meaning |
|---|---|
| `-script`, `-out` | Required. A folder that already holds a record is refused, and so is one of yours (see "Isolation"). |
| `-codex` | The codex command, instead of the one on `PATH`. |
| `-home`, `-codex-home` | A `HOME` or a `CODEX_HOME` you prepared, for example with a plugin installed. Your own are refused. |
| `-work` | A working folder you prepared, instead of a new git repository. |
| `-keep` | Keep the temporary folders; the record then names them in `session_folder`. |
| `-timeout` | Limit of the whole session, 2m by default; the run returns within a few seconds of it. |
| `-settle` | Quiet time that ends a turn once no thread is working, 1s by default. |
| `-allow-network` | Do not leave the network. No effect with `-real`. |
| `-real` | Leave the model to the account of `-codex-home`, which it needs: see "A real account". |

## Isolation

The environment of Codex is built from nothing: `PATH` (the script's `path` folders, a folder with links to `codex` and `node`, `/usr/bin`, `/bin`), `HOME`, `CODEX_HOME`, `CLAUDE_CONFIG_DIR` and `TMPDIR` in a temporary folder, `GIT_SSH_COMMAND=false` and the script's `env`.

`-out`, `-home`, `-codex-home`, `-work` and the script's `thread.cwd` may not be your home, nor be in your `~/.codex`, `~/.claude`, `CODEX_HOME` or `CLAUDE_CONFIG_DIR`, also through a symbolic link.

Without `-real`: Codex 0.167.0 looks up `github.com` as it starts when its `plugins` feature is on, to fetch OpenAI's list of plugins. So on a machine with a network the command restarts itself under `bwrap --unshare-net`, where only loopback is left, and the record lists the interfaces it saw. That `bwrap` also gives the run a namespace of processes of its own and dies with its parent: ending the process you started ends the simulator and all of Codex at once, and **no `record.json` is written**, on Ctrl-C too. The temporary folders then stay. The settings it passes also turn off analytics, feedback, web search and the update check.

On a machine where the first `bwrap` of the `PATH` cannot bring loopback up (`Failed RTM_NEWADDR`), the command says so and exits 2; put a `bwrap` that can first on the `PATH`.

## A real account

```
go run . run -real -codex-home <folder with a login> -script <file.json> -out <dir>
```

No model server starts and no model provider is overridden, so Codex asks the model of the account it is logged in to in `-codex-home`, **over the network, and spends the usage of that account**. A script with `responses` is an error, and so is `-real` with no `-codex-home`. The script has to set `thread.sandbox` and `thread.approvalPolicy`: the defaults of "Script" give a model no sandbox, which is only for the scripted one. A `-codex-home` whose `auth.json` leads into a folder of yours is refused. Log in inside a folder of its own, with `CODEX_HOME=<folder> codex login`; do not copy the login of your `~/.codex`, which is refused. So that Codex, logged in to your account, does not outlive a simulator that was killed, the command restarts itself under a `bwrap --die-with-parent --unshare-pid` that keeps the network. As without the flag, ending the process you started then ends the simulator and all of Codex at once, and no `record.json` is written, on Ctrl-C too. Everything else is as without the flag: the refused folders, the environment built from nothing, the approvals of the script, the time limit, the killing of descendants and the record, where `requests.jsonl` stays empty and `requests` is 0. A thread of an agent has no name of the script, so `turns` names it by its id.

## Script

One JSON object; an unknown field is an error before Codex starts. [testdata/approvals.json](testdata/approvals.json) is an example.

| Field | Meaning |
|---|---|
| `turns` | Required. The params of each `turn/start`, without `threadId`: `{"input": [{"type": "text", "text": "..."}]}`. Each is sent when the one before is over. |
| `responses` | For each thread, its model responses in order. A response is a list of output items, sent as written; each needs a `type`. |
| `approvals` | The requests Codex is expected to make of its client. |
| `model` | Model name; empty leaves it to `CODEX_HOME`. It decides the tools Codex offers and the version of agent launch. |
| `thread` | Merged into the params of `thread/start`, whose defaults are `approvalPolicy: "untrusted"`, `approvalsReviewer: "user"`, `sandbox: "danger-full-access"` and the working folder. |
| `env` | Extra variables; those of "Isolation" cannot be set. |
| `path` | Folders put first on `PATH`; a relative one starts at the script's folder. |
| `config` | Lines of `config.toml`; an error if `CODEX_HOME` already has that file. |
| `codex_args` | Put on the command line before `app-server`, after the simulator's own `-c` settings, for example `["--disable", "plugins"]`. |

### Threads

`main` is the thread the client started. Another thread gets its name at its first request: `agent:<path>` when `responses` lists that path, as `agent:/root/kid`, and `child:<n>` otherwise, counting every other thread in order of first request. A turn of any thread that ends with a status other than `completed` fails the run.

Agents of the first version of Codex all call themselves `/root`, so only `child:<n>` names them; agents of the second version have `/root/<task_name>`. With two of them at work at once the order of `child:<n>` is not fixed, so the run fails: launch agents of the first version one after the other. Agents named `agent:<path>` may work together.

A request with no response left in its list ends the run. Every response and approval of the script has to be used.

### Approvals

`{"decision": "accept" | "refuse"}` or `{"response": {...}}`, a raw result for the request. `method` and `contains` narrow which request an entry answers; `contains` is looked up in the request's params followed by the item they name, since the request of a file change does not say the file. A request takes the first unused entry that fits.

`accept` and `refuse` are written in the shape of these methods: `item/commandExecution/requestApproval`, `item/fileChange/requestApproval`, `item/permissions/requestApproval`, `mcpServer/elicitation/request`, `execCommandApproval` and `applyPatchApproval`. Others need `response`.

A request with no entry is refused (or answered with an error when it has no refusal), recorded with `expected: false`, and the run goes on and fails. So is any request after the last turn is over, whatever the entries say; one that Codex sends once its stdin is closed cannot receive the answer.

### Hooks

A hook of a `CODEX_HOME` you prepared runs only when trusted. To trust all of them for one session, send `"thread": {"config": {"bypass_hook_trust": true}}`. The command line flag `--dangerously-bypass-hook-trust` had no effect on `app-server` 0.167.0.

## Record

| File | Content |
|---|---|
| `record.json` | `ok`, `failures`; codex path, version and arguments; `env`; `network_interfaces`; `work_folder` and the `work_files` left in it; `thread_id`, `threads` (name to id), `turns` (thread name, or id for one that never asked the model, to the status of each of its turns), `codex.exit` (how Codex ended, as `exit status 0` or `signal: killed`), `requests` (count) and `approvals` (method, params, item, `expected`, `decision`, `response`). |
| `requests.jsonl` | Each request to the model: number, thread, agent, headers, the whole body as a string, and the items sent back. |
| `messages.jsonl` | Each message between the client and `app-server`, with its direction. |
| `codex.stderr` | What Codex wrote to stderr. |

When the session ends, for whatever reason, every process that descends from Codex is killed, whatever its group, session or environment: the simulator adopts the orphans (`PR_SET_CHILD_SUBREAPER`). The same holds for `codex --version`.

Codex that closes its stdout or ends before the last turn is over fails the run. After the last turn its stdin is closed and it has 5s to end with exit status 0; anything else fails the run too. On a timeout what was recorded is written, and so it is on an interruption when the command did not restart under `bwrap` (see "Isolation" and "A real account").

## Tests

`go test ./...` needs no `codex`: the test binary stands in for `app-server`. The run of the example with the installed Codex is skipped unless asked for:

```
CODEX_SIM_LIVE=1 bwrap --unshare-net --dev-bind / / -- go test -run Live -v .
```

## Limits

- The server speaks the Responses API over server-sent events only, on `POST .../responses`. Any other request is recorded and fails the run.
- A response is a list of whole items: no partial deltas, no delays, no error answers from the model.
- A process that Codex asks a daemon outside the session to start, such as a service manager, is not a descendant and is not killed.
- Any request to the server fails the run, also one of another program of the machine that probes local ports. Without a network (`bwrap --unshare-net`) there is none.
- The client sends no request beyond `initialize`, `thread/start` and `turn/start`; it cannot interrupt or steer a turn.

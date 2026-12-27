# ldd-evals

Behavioral evals for the linter-driven-development plugins in
[weka/linter-driven-development](https://github.com/weka/linter-driven-development). Each
case runs an agent with a plugin installed over a deliberately bad fixture
project and grades what the agent did. Every run spends real money. Nobody
installs this repository.

## Dependency direction

This repository depends on the plugin repository. The plugin repository never
depends on this one: no submodule, no generated file, nothing a user installs.
The plugin repository carries only a two-line pointer README under the plugin's
`evals/` directory and a convenience script that clones this repository.

Every baseline records the plugin commit and version it measured. A run names
its plugin explicitly with `PLUGIN=<path to the plugin directory>`; without it,
the Go suite measures `../linter-driven-development/go-linter-driven-development`, the
Python suite `../linter-driven-development/python-linter-driven-development` and the
TypeScript + React suite `../linter-driven-development/ts-react-linter-driven-development`.

## Layout

    Taskfile.yaml        build · test · lint · docs:check · taskfiles:check · includes go:, py: and ts-react:
    runner/              ldd-eval, the language-neutral runner (Go)
    go/                  the Go suite: go-mini, manifest, cases, scaffold, postcheck
    py/                  the Python suite: py-mini, the same 156 ids with Python anchors, cases, scaffold, postcheck
    ts-react/            the TypeScript + React suite: ts-react-mini, the same 156 ids plus a React-only block, cases (with the neutral old-vs-new variants), scaffold, postcheck
    baselines/           committed reference runs: <lang>-<plugin version>-<plugin sha>/
    results/             ignored; where runs land until one is promoted to baselines/
    scripts/             promote-baseline.sh, check-docs.sh
    docs/                conventions and the architecture page

## Quick start

    task build                                  # bin/ldd-eval
    task go:manifest                            # manifest against the fixture
    task go:graders                             # regenerate review-full graders
    task go:ship-cases                          # prove the ship-* cases without an agent
    task go:run TIER=cheap CAP=1 CASE='trigger-*' PLUGIN=/path/to/go-linter-driven-development
    task go:regrade OUT=baselines/go-2.11.0-c78b55f TIER=cheap PLUGIN=...
    task py:manifest && task py:graders          # the Python suite's twins of the two checks
    task py:run TIER=cheap CAP=1 CASE='trigger-*' PLUGIN=/path/to/python-linter-driven-development
    task ts-react:manifest && task ts-react:graders  # the TypeScript + React suite's twins
    task ts-react:run TIER=cheap CAP=1 CASE='trigger-*' PLUGIN=/path/to/ts-react-linter-driven-development
    task ts-react:run TIER=neutral PLUGIN=/path/to/the/1.x/plugin CMD_PREFIX=ldd   # the old-vs-new A/B, see ts-react/cases/NEUTRAL.md

`go:run`, `py:run` and `ts-react:run` copy the cases, scaffold, postcheck helpers and fixture
into `<plugin>/evals/`, a path the plugin repository ignores, because the
built-in `claude plugin eval` gate expects cases below the plugin directory.
The agent model is pinned to `MODEL` (default `claude-sonnet-5-6`), its effort level to
`EFFORT` (default `medium`; `low`, `high`, `xhigh` and `max` also work), and every run
carries a cost cap `CAP` in USD. To compare a run with a baseline, pass the model and the
effort level of that baseline. A Sonnet 5 baseline needs `MODEL=claude-sonnet-5 EFFORT=high`.

A run uses the `claude` on the PATH. Its version must know the agent model and the judge
model. Use the version that `CLAUDE_CODE_VERSION` in `.github/workflows/evals.yml` pins:
2.1.347 does not know Sonnet 5.6.

Each fixture pins its tool versions. The PATH supplies only the runtimes:
- Go: `go`, `curl`, `task` and `jq`. Every go-mini task and Go postcheck runs on the Go
  toolchain go1.26.10, which the go command downloads once. The go-mini Taskfile pins
  golangci-lint v2.11.4, which cannot read the packages of Go 1.27. The scaffold installs
  golangci-lint once into `~/.cache/ldd-evals/go-tools` (or under `$XDG_CACHE_HOME`) and
  copies it into each scaffold's `.bin/`. A gremlins postcheck builds gremlins v0.6.0 into a
  temporary folder and deletes it when it exits, so no gremlins binary stays in the cache. go-mini's `.gremlins.yaml` sets the gremlins timeout
  coefficient to 50: with the default of 3, mutants time out at random on a fast host.
  The root `task lint` runs the same golangci-lint on the same toolchain over the runner.
- Python: `uv`, `task` and `jq`. The py-mini Taskfile and the postchecks run Python 3.11,
  ruff, mypy and pytest through `uv` at the versions the Taskfile pins. uv downloads
  Python 3.11 when the host has none.
- TypeScript + React: `node` 22, `npm`, `task` and `jq`. `package-lock.json` pins the tools.
  The scaffold installs `node_modules` from a shared npm cache under `$TMPDIR`.

## Baselines

Verdicts are always committed. Traces are not committed, because a trace can hold
data from the machine that ran it. `task leaks:check`, which CI runs on every pull
request and on every push to `main`, fails when a tracked file holds a home folder
path, a per-user macOS temp folder, a Weka email address, a claude.ai connector tool
name or a credential, and when a trace file or a binary file is tracked. A regrade needs the baseline's
`traces.tar.zst` from the internal `weka/ldd-evals-traces` repo, which only WEKA members can open, at the same path;
unpack it beside the verdicts before `task go:regrade`.
Scaffolds are not committed, so graders that read the working tree report
"needs the kept scaffold" when regraded from a clone. Experiments stay in the
ignored `results/` directory.

How the evals work is documented in the plugin repository, starting at
[docs/index.md](https://github.com/weka/linter-driven-development/blob/main/docs/index.md).
This repository's own docs start at [docs/index.md](docs/index.md).

## License

Apache-2.0, copyright WekaIO Ltd. See [LICENSE](LICENSE).

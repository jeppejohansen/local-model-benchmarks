# Local Model Benchmarks

Black-box benchmark harnesses for local coding agents.

The runner targets a `reasonait` binary through `REASONAIT_BIN` instead of
importing Reasonait internals. That keeps this repository independent from the
product repo and lets the same benchmark suite run against any Reasonait branch
or release.

## Layout

```text
cmd/localbench/     CLI runner
internal/bench/     task loading, Reasonait execution, verification
suites/             JSON task suites
docker/             verifier images for language toolchains
data/polyglot/      downloaded Exercism/Polyglot corpus (ignored)
runs/               raw run workspaces and logs (ignored)
results/            curated summaries
```

## Quickstart

Build or point to a Reasonait binary:

```bash
cd ../reasonait
go build -o /tmp/reasonait .
cd ../local-model-benchmarks
```

Run the smoke suite:

```bash
REASONAIT_BIN=/tmp/reasonait go run ./cmd/localbench \
  -suite suites/smoke/tasks.json \
  -model qwen2.5:0.5b \
  -timeout 10m
```

Use bundled Reasonait extension WASMs from a checkout:

```bash
REASONAIT_BIN=/tmp/reasonait go run ./cmd/localbench \
  -suite suites/smoke/tasks.json \
  -extensions-dir ../reasonait/extensions
```

## Polyglot

Download the Exercism language repositories into `data/polyglot`:

```bash
scripts/fetch-polyglot.sh
```

Run the loader/execution path:

```bash
REASONAIT_BIN=/tmp/reasonait go run ./cmd/localbench \
  -polyglot-root data/polyglot \
  -polyglot-language python \
  -task bowling
```

For toolchain-isolated verification, build and use the Docker image:

```bash
docker build -f docker/polyglot.Dockerfile -t local-model-benchmarks/polyglot .

REASONAIT_BIN=/tmp/reasonait go run ./cmd/localbench \
  -polyglot-root data/polyglot \
  -polyglot-language python \
  -docker
```

## Adding Benchmarks

Add JSON task files under `suites/`. A task has setup files, a prompt, and a
verification command that runs after Reasonait exits:

```json
{
  "tasks": [
    {
      "name": "fizzbuzz_py",
      "tier": 1,
      "language": "python",
      "prompt": "Create fizzbuzz.py with a fizzbuzz(n) function...",
      "setup_files": {},
      "verify": {
        "command": "python3 - <<'PY'\nfrom fizzbuzz import fizzbuzz\nassert fizzbuzz(3) == ['1','2','Fizz']\nPY"
      }
    }
  ]
}
```

Keep raw logs and downloaded corpora out of git. Commit only task definitions,
runner code, Docker setup, and curated results.

reasonait := env("REASONAIT_BIN", "/tmp/reasonait")
model := env("BENCH_MODEL", "qwen2.5:0.5b")

smoke:
    REASONAIT_BIN={{reasonait}} go run ./cmd/localbench -suite suites/smoke/tasks.json -model {{model}}

task name:
    REASONAIT_BIN={{reasonait}} go run ./cmd/localbench -suite suites/smoke/tasks.json -task {{name}} -model {{model}}

polyglot lang="python":
    REASONAIT_BIN={{reasonait}} go run ./cmd/localbench -polyglot-root data/polyglot -polyglot-language {{lang}} -model {{model}}

polyglot-docker lang="python":
    docker build -f docker/polyglot.Dockerfile -t local-model-benchmarks/polyglot .
    REASONAIT_BIN={{reasonait}} go run ./cmd/localbench -polyglot-root data/polyglot -polyglot-language {{lang}} -model {{model}} -docker

test:
    go test ./...

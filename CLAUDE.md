# CLAUDE.md

Guidance for Claude Code (claude.ai/code) working in this repository.

`github.com/braid-services/example` is a small project on braid that
someone trying it out clones and runs: the counter of braid.services's
front page, its contract in `proto/counter/v1/counter.proto`, generated
with protoc-gen-braid into `gen/counter/v1`, run as an actor under a
supervisor on the `worker` node (`internal/counter`, `cmd/worker`) and
called over gRPC from the `web` node's HTTP front (`internal/api`,
`cmd/web`); `internal/node` puts a node on a gRPC server.

It is the first user of proc, actor and protoc-gen-braid as an
application gets them: through braid.services and the Go proxy, pinned in
`go.mod`, never a `replace` or a `go.work`. What is hard here is a
finding for those repositories, not something to work around.

## Working rules

- **Small and plain.** It is read to learn braid: each file does one
  thing, as directly as Go allows. A feature belongs here only if someone
  trying braid out needs to see it.
- **The README is run, not read.** Its commands and what it says they
  print are checked by running them, both nodes up, and
  `example_test.go` does the same steps; a change to one changes the
  other.
- **The site quotes it.** braid.services's front page shows this
  repository's contract, the proto from `message Number` on
  (`site/src/content/contract-counter.proto.txt`), and links here for the
  Go; a change to the proto changes the site in step.
- **Comments are short**, and **review every change** with the gate and
  the `code-review` skill before committing, as in the other braid
  repositories. Invoke `modern-go-guidelines:use-modern-go` before
  writing Go.

## Commands

The gate, as CI runs it:

```sh
test -z "$(gofmt -l .)" && go vet ./... && golangci-lint run ./... \
  && go test -race -count=1 ./...
```

After editing the proto, regenerate (CI fails on a diff), and check the
options' copy:

```sh
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 lint && go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate
diff third_party/braid/v1/options.proto "$(go list -m -f '{{.Dir}}' braid.services/protoc-gen-braid)/proto/braid/v1/options.proto"
```

## Tooling caveats

- **Go 1.27**: the generated address calls `Addr.Call[R]`, a generic
  method. gopls may not know them yet and flag the generated file; `go
  build` is the judge.
- **golangci-lint v2** (CI pins v2.15.0), configured as in the other braid
  repositories.

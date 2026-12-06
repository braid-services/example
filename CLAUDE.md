# CLAUDE.md

Guidance for Claude Code (claude.ai/code) working in this repository.

`github.com/braid-services/example` is a small project on braid that
someone trying it out clones and runs: the counter of braid.services's
front page, its contract in `proto/counter/v1/counter.proto`, generated
with protoc-gen-braid into `gen/counter/v1`, run as an actor under a
supervisor (`internal/counter`) and called from an HTTP front
(`internal/api`). It runs two ways with the same counter and front: as
one program on one node (`cmd/app`), and as two, the counter on the
`worker` node and the front on `web`, over gRPC (`cmd/worker`,
`cmd/web`). `internal/node` starts a node, alone or on a gRPC server.

It is the first user of proc, actor and protoc-gen-braid as an
application gets them: through braid.services and the Go proxy, pinned in
`go.mod`, never a `replace` or a `go.work`. What is hard here is a
finding for those repositories, not something to work around.

## Working rules

- **Small and plain.** It is read to learn braid: each file does one
  thing, as directly as Go allows. A feature belongs here only if someone
  trying braid out needs to see it.
- **The README is run, not read.** Its commands and what it says they
  print are checked by running them, as one program and as two, and
  `example_test.go` does the same steps both ways; a change to one
  changes the other.
- **One counter, one front.** The front page's claim is that splitting
  the program changes the node in an address and nothing else. Keep it
  true here: what `cmd/app` and `cmd/web` pass `api.Handler` is the only
  difference between them in how the counter is reached.
- **The site quotes it.** braid.services's front page shows this
  repository's contract from `message Number` on, its messages on one
  line and its comments cut short
  (`site/src/content/contract-counter.proto.txt`). It also quotes the
  `api.Handler` line of `cmd/app` and of `cmd/web`, and the `counter.Sum`
  call in `internal/api` (`site/src/content/caller-counter.go.txt`), and
  links here for the rest. A change to any of them changes the site in
  step.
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

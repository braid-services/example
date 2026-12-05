# example

A small project on braid: the counter from
[braid.services](https://braid.services)'s front page, whole. Its contract
is a protobuf service, which
[protoc-gen-braid](https://braid.services/protoc-gen-braid) turns into
Go; it runs as an [actor](https://braid.services/actor) under a
supervisor on the `worker` node, and the `web` node calls it over gRPC
with [proc](https://braid.services/proc), behind a small HTTP front.

braid is pre-1.0 and not yet tagged: `go.mod` pins proc, actor and
protoc-gen-braid to commits.

## Run it

It needs Go 1.27. Start the two nodes, each in a terminal of its own:

```sh
git clone https://github.com/braid-services/example
cd example
go run ./cmd/worker
```

```sh
go run ./cmd/web
```

Then, from a third:

```sh
curl -d n=2 localhost:8080/add   # sends 2 to the counter: nothing answers
curl -d n=3 localhost:8080/sum   # calls it with 3, and prints its total: 5
curl -d n=-1 localhost:8080/add  # fails it: its supervisor starts a fresh one
curl -d n=0 localhost:8080/sum   # 0: the fresh counter
```

The worker's log shows the counter end with `a negative number` and start
again; a call in the moment between gets a `502`, `proc: no such
process`. Stop the worker, and a call fails at once, `502` with the error
of the link to it; start it again, and the counter is back, from 0.

Its supervisor gives up if the counter fails more than three times in five
seconds, and the worker then runs no counter until it is started again: a
call fails with `proc: no such process`, and a send is still answered
`202`, its number lost, as nothing answers a send.

## What is where

- `proto/counter/v1/counter.proto`: the contract, `service Counter`,
  marked `braid.v1.process` with the name `counter`: `Add`, a send, and
  `Sum`, a call answered with the total.
- `gen/counter/v1`: what protoc-gen-go and protoc-gen-braid write from
  it. `CounterAt("worker")` is the counter's address on that node, with
  a method per rpc; `CounterHandler` is what the counter implements,
  `CounterChild` the supervisor's child that runs it.
- `internal/counter`: the counter, which implements `CounterHandler`, and
  the supervisor that starts it.
- `internal/api`: the web node's HTTP front, which sends to and calls the
  counter through `CounterAt("worker")`, and answers `503` to a request
  that takes over five seconds.
- `internal/node`: a node on a gRPC server of its own, which the node's
  `Register` method mounts it on, beside any gRPC service of the
  application's.
- `cmd/worker` and `cmd/web`: the two programs. `-worker` and `-web` give
  the nodes' gRPC addresses, `127.0.0.1:7001` and `127.0.0.1:7002` by
  default, and `-http` the web node's HTTP one, `127.0.0.1:8080`.
- `example_test.go`: the walk-through above, as a test: both nodes over
  gRPC on loopback, and the HTTP front.

The nodes trust whoever reaches their ports, over plaintext
(`proc.AdmitAll`, insecure credentials), which is fine on one machine and
nowhere else: proc's `Config` has a mutual-TLS example of a node checking
its peers.

## Changing the contract

The generated code is committed. After editing the proto:

```sh
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate
```

`buf.gen.yaml` runs protoc-gen-go and protoc-gen-braid through `go tool`,
at the versions `go.mod` pins. The contract imports
`braid/v1/options.proto`, copied into `third_party` from the plugin's
module, as its README says; CI checks the copy against it:

```sh
diff third_party/braid/v1/options.proto "$(go list -m -f '{{.Dir}}' braid.services/protoc-gen-braid)/proto/braid/v1/options.proto"
```

To move to the latest braid, as CI's weekly upgrade job does:

```sh
go get braid.services/proc@main braid.services/actor@main braid.services/protoc-gen-braid@main
go mod tidy
cp "$(go list -m -f '{{.Dir}}' braid.services/protoc-gen-braid)/proto/braid/v1/options.proto" third_party/braid/v1/
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate
```

## License

MIT: see [LICENSE](LICENSE).

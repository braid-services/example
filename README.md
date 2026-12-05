<p align="center"><img src="https://raw.githubusercontent.com/braid-services/.github/main/braid.svg" alt="" width="100%"></p>

# example

The counter from [braid.services](https://braid.services), as a project
you can run. Its contract is a protobuf service, and
[protoc-gen-braid](https://braid.services/protoc-gen-braid) generates the
Go for it. The counter runs as an [actor](https://braid.services/actor)
under a supervisor on the `worker` node. The `web` node calls it over
gRPC with [proc](https://braid.services/proc) and serves it over HTTP.

`go.mod` requires proc v0.1.0. actor and protoc-gen-braid have no tagged
release yet, so it pins them to commits.

## Run it

You need Go 1.27. Start each node in its own terminal:

```sh
git clone https://github.com/braid-services/example
cd example
go run ./cmd/worker
```

```sh
go run ./cmd/web
```

Then, in a third terminal:

```sh
curl -d n=2 localhost:8080/add   # a send: nothing answers
curl -d n=3 localhost:8080/sum   # a call: prints the total, 5
curl -d n=-1 localhost:8080/add  # fails the counter; the supervisor restarts it
curl -d n=0 localhost:8080/sum   # 0: the restarted counter starts from 0
```

The worker logs the counter ending with `a negative number` and starting
again. A call made during the restart gets a `502`, `proc: no such
process`.

If you stop the worker, requests fail at once with a `502` and the link's
error. Start it again and the counter is back, at 0.

If the counter fails more than three times in five seconds, the supervisor
gives up, and the worker runs no counter until you restart it. Calls then
fail with `proc: no such process`. Sends still get a `202`, and their
numbers are lost, because nothing answers a send.

## Layout

- `proto/counter/v1/counter.proto`: the contract. `service Counter` is
  marked `braid.v1.process` with the name `counter`. `Add` is a send;
  `Sum` is a call that returns the total.
- `gen/counter/v1`: the code protoc-gen-go and protoc-gen-braid generate.
  `CounterAt("worker")` is the counter's address on that node, with a
  method per rpc. `CounterHandler` is the interface the counter
  implements, and `CounterChild` is the supervisor's child that runs it.
- `internal/counter`: the counter, and the supervisor that starts it.
- `internal/api`: the web node's HTTP front. It sends to and calls the
  counter through `CounterAt("worker")`, and answers `503` to a request
  that takes more than five seconds.
- `internal/node`: starts a node on its own gRPC server. The node's
  `Register` method mounts it on the server, which can serve the
  application's own gRPC services too.
- `cmd/worker` and `cmd/web`: the two programs. `-worker` and `-web` set
  the nodes' gRPC addresses (default `127.0.0.1:7001` and
  `127.0.0.1:7002`), and `-http` sets the web node's HTTP address
  (default `127.0.0.1:8080`).
- `example_test.go`: the four `curl` steps above as a test, with both
  nodes over gRPC on loopback.

The nodes accept anyone who can reach their ports, over plaintext
(`proc.AdmitAll`, insecure credentials). That is fine on one machine and
nowhere else. proc's `Config` has a mutual-TLS example of a node checking
its peers.

## Changing the contract

The generated code is committed. After you edit the proto, regenerate it:

```sh
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate
```

`buf.gen.yaml` runs protoc-gen-go and protoc-gen-braid with `go tool`, at
the versions in `go.mod`. The contract imports `braid/v1/options.proto`,
a copy of the file in the plugin's module, as the plugin's README
describes. CI checks that the copy is current:

```sh
diff third_party/braid/v1/options.proto "$(go list -m -f '{{.Dir}}' braid.services/protoc-gen-braid)/proto/braid/v1/options.proto"
```

To update to the latest braid, as CI's weekly upgrade job does:

```sh
go get braid.services/proc@main braid.services/actor@main braid.services/protoc-gen-braid@main
go mod tidy
cp "$(go list -m -f '{{.Dir}}' braid.services/protoc-gen-braid)/proto/braid/v1/options.proto" third_party/braid/v1/
go run github.com/bufbuild/buf/cmd/buf@v1.76.0 generate
```

## License

MIT: see [LICENSE](LICENSE).

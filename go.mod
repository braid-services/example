module github.com/braid-services/example

go 1.27.1

require (
	braid.services/actor v0.0.0-20261205054926-02ef3370faaf
	braid.services/proc v0.0.0-20261205043108-d07da5cd4aec
	braid.services/protoc-gen-braid v0.0.0-20261205055728-2213b9de5d87
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
)

tool (
	braid.services/protoc-gen-braid
	google.golang.org/protobuf/cmd/protoc-gen-go
)

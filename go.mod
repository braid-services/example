module github.com/braid-services/example

go 1.27.1

require (
	braid.services/actor v0.4.0
	braid.services/proc v0.4.2
	braid.services/protoc-gen-braid v0.4.0
	google.golang.org/protobuf v1.36.12
)

require (
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260817212433-ac3dfec99bb1 // indirect
	google.golang.org/grpc v1.85.0 // indirect
)

tool (
	braid.services/protoc-gen-braid
	google.golang.org/protobuf/cmd/protoc-gen-go
)

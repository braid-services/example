// Package node starts a braid node: on a gRPC server of its own, or alone.
package node

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"braid.services/proc"
)

// Addrs registers a flag per node, -worker and -web, for the address its
// gRPC server listens on, and returns what gives the cluster's resolver
// once flag.Parse has run.
func Addrs() func() proc.StaticResolver {
	worker := flag.String("worker", "127.0.0.1:7001", "the worker node's gRPC address")
	web := flag.String("web", "127.0.0.1:7002", "the web node's gRPC address")
	return func() proc.StaticResolver {
		return proc.StaticResolver{"worker": *worker, "web": *web}
	}
}

// Alone runs the node name with no gRPC server and no peers, for a program
// that is the whole cluster: what its processes send each other is handed
// over in memory. stop stops the node.
func Alone(ctx context.Context, name string) (n *proc.Node, stop func(context.Context) error, err error) {
	// Admit is required, though no node reaches one that is on no server.
	n, err = proc.NewNode(proc.Config{Name: name, Resolver: proc.StaticResolver{}, Admit: proc.AdmitAll})
	if err != nil {
		return nil, nil, err
	}
	if err := n.Start(ctx); err != nil {
		return nil, nil, errors.Join(err, n.Stop(context.WithoutCancel(ctx)))
	}
	return n, n.Stop, nil
}

// Start runs the node name on a gRPC server of its own, serving lis, with
// addrs giving every node's address. stop stops the node, then the server.
// A server that fails meanwhile is logged.
//
// The nodes trust whoever reaches their ports, over plaintext: fine on one
// machine. proc's mutual-TLS example shows a node checking its peers.
func Start(ctx context.Context, name string, lis net.Listener, addrs proc.StaticResolver) (n *proc.Node, stop func(context.Context) error, err error) {
	n, err = proc.NewNode(proc.Config{
		Name:     name,
		Resolver: addrs,
		Admit:    proc.AdmitAll,
		DialOptions: func(string) []grpc.DialOption {
			return []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
		},
	})
	if err != nil {
		return nil, nil, err
	}
	srv := grpc.NewServer()
	n.Register(srv)
	served := make(chan error, 1)
	go func() {
		err := srv.Serve(lis)
		if err != nil {
			slog.Error("node: its gRPC server failed", "node", name, "err", err)
		}
		served <- err
	}()
	if err := n.Start(ctx); err != nil {
		stopped := n.Stop(context.WithoutCancel(ctx))
		srv.Stop()
		return nil, nil, errors.Join(err, stopped, <-served)
	}
	return n, func(ctx context.Context) error {
		err := n.Stop(ctx)
		srv.Stop()
		return errors.Join(err, <-served)
	}, nil
}

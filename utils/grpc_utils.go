package utils

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

func ConnGrpc(addr string) (*grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return grpc.DialContext(ctx, addr, grpc.WithInsecure(), grpc.WithBlock(), grpc.WithInitialWindowSize(1<<30), grpc.WithInitialConnWindowSize(1<<30))
}

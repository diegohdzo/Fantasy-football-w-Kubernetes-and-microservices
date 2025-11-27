package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"fantasyfoot22/internal/score"
	scorepb "fantasyfoot22/proto/score"
)

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	repo := score.NewMemRepo()
	srv := score.NewServer(repo)

	scorepb.RegisterScoreServer(grpcServer, srv)

	log.Println("score gRPC escuchando en :50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

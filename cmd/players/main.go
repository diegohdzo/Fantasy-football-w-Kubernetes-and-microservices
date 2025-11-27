package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"fantasyfoot22/internal/players"
	playerspb "fantasyfoot22/proto/players"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	repo := players.NewMemRepo()
	srv := players.NewServer(repo)

	playerspb.RegisterPlayersServer(grpcServer, srv)

	log.Println("players gRPC escuchando en :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

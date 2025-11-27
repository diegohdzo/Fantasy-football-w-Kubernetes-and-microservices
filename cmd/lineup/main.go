package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"fantasyfoot22/internal/lineup"
	lineuppb "fantasyfoot22/proto/lineup"
)

func main() {
	addr := getenv("ADDR", ":50051")

	// repo en memoria por defecto
	var repo lineup.Repo
	ctx := context.Background()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Println("[lineup] usando repo en memoria")
		repo = lineup.NewMemoryRepo()
	} else {
		log.Printf("[lineup] usando Postgres: %s\n", dsn)
		r, err := lineup.NewPostgresRepo(ctx, dsn)
		if err != nil {
			log.Fatalf("no se pudo crear repo Postgres: %v", err)
		}
		repo = r
	}

	playersClient, err := lineup.NewPlayersClient(getenv("PLAYERS_ADDR", "players:50051"))
	if err != nil {
		log.Fatalf("no se pudo crear players client: %v", err)
	}
	scoreClient, err := lineup.NewScoreClient(getenv("SCORE_ADDR", "score:50051"))
	if err != nil {
		log.Fatalf("no se pudo crear score client: %v", err)
	}

	srv := grpc.NewServer()
	lineuppb.RegisterLineupServer(srv, lineup.NewServer(repo, playersClient, scoreClient))

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	go func() {
		log.Printf("[lineup] gRPC escuchando en %s", addr)
		if err := srv.Serve(lis); err != nil {
			log.Fatalf("Serve: %v", err)
		}
	}()

	// Manejo elegante de señales
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("[lineup] apagando…")

	srv.GracefulStop()
	time.Sleep(1 * time.Second)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

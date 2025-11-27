package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	lineuppb "fantasyfoot22/proto/lineup"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := getenv("LINEUP_ADDR", "localhost:50053")
	log.Printf("Conectando a lineup en %s", addr)

	conn, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("no se pudo conectar: %v", err)
	}
	defer conn.Close()

	client := lineuppb.NewLineupClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := "u1"

	// 1) Agregar un par de jugadores
	addReqs := []*lineuppb.AddRequest{
		{UserId: userID, Slot: "QB", PlayerId: "P1"},
		{UserId: userID, Slot: "RB1", PlayerId: "P2"},
		{UserId: userID, Slot: "WR1", PlayerId: "P3"},
	}

	for _, r := range addReqs {
		if _, err := client.Add(ctx, r); err != nil {
			log.Fatalf("error en Add(%s,%s,%s): %v", r.UserId, r.Slot, r.PlayerId, err)
		}
	}

	fmt.Println("Se agregaron jugadores al lineup.")

	// 2) Obtener el lineup
	getResp, err := client.Get(ctx, &lineuppb.GetRequest{UserId: userID})
	if err != nil {
		log.Fatalf("error en Get: %v", err)
	}

	fmt.Printf("Lineup de %s:\n", getResp.UserId)
	for slot, pid := range getResp.Slots {
		fmt.Printf("  %s -> %s\n", slot, pid)
	}

	// 3) Calcular el Score
	scoreResp, err := client.Score(ctx, &lineuppb.ScoreRequest{UserId: userID})
	if err != nil {
		log.Fatalf("error en Score: %v", err)
	}

	fmt.Printf("Score total de %s: %.2f\n", scoreResp.UserId, scoreResp.Total)
}

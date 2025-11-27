package lineup

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	scorepb "fantasyfoot22/proto/score"
)

// Interfaz que espera server.go
type ScoreClient interface {
	Calc(ctx context.Context, userID string, playerIDs []string) (float64, error)
}

type grpcScoreClient struct {
	c scorepb.ScoreClient
}

// NewScoreClient devuelve la interfaz ScoreClient.
func NewScoreClient(addr string) (ScoreClient, error) {
	conn, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial score service: %w", err)
	}

	return &grpcScoreClient{
		c: scorepb.NewScoreClient(conn),
	}, nil
}

// Calc llama al RPC Calc del servicio score.
func (g *grpcScoreClient) Calc(ctx context.Context, userID string, playerIDs []string) (float64, error) {
	req := &scorepb.CalcRequest{
		UserId:    userID,
		PlayerIds: playerIDs,
	}

	resp, err := g.c.Calc(ctx, req)
	if err != nil {
		return 0, err
	}

	return resp.Total, nil
}

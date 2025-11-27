package lineup

import (
	"context"

	playerspb "fantasyfoot22/proto/players"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PlayersClient interface {
	Exists(ctx context.Context, id string) (bool, error)
}

type grpcPlayersClient struct {
	c playerspb.PlayersClient
}

func NewPlayersClient(addr string) (PlayersClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	return &grpcPlayersClient{
		c: playerspb.NewPlayersClient(conn),
	}, nil
}

func (g *grpcPlayersClient) Exists(ctx context.Context, id string) (bool, error) {
	resp, err := g.c.GetPlayer(ctx, &playerspb.GetPlayerRequest{
		Id: id,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return false, nil
		}
		return false, err
	}
	_ = resp
	return true, nil
}

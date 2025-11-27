package score

import (
	"context"

	scorepb "fantasyfoot22/proto/score"
)

type Server struct {
	scorepb.UnimplementedScoreServer
	repo Repo
}

func NewServer(r Repo) *Server {
	return &Server{repo: r}
}

func (s *Server) Calc(ctx context.Context, in *scorepb.CalcRequest) (*scorepb.CalcResponse, error) {
	var total float64

	for _, id := range in.GetPlayerIds() {
		if v, ok := s.repo.Get(id); ok {
			total += v
		}
	}

	return &scorepb.CalcResponse{
		UserId: in.GetUserId(),
		Total:  total,
	}, nil
}

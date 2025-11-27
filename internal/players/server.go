package players

import (
	"context"

	playerspb "fantasyfoot22/proto/players"
)

type Server struct {
	playerspb.UnimplementedPlayersServer
	repo Repo
}

func NewServer(r Repo) *Server {
	return &Server{repo: r}
}

func (s *Server) GetPlayer(ctx context.Context, in *playerspb.GetPlayerRequest) (*playerspb.GetPlayerResponse, error) {
	p, ok := s.repo.Get(in.GetId())
	if !ok {
		// Si no existe -> player vacío
		return &playerspb.GetPlayerResponse{}, nil
	}

	return &playerspb.GetPlayerResponse{
		Player: &playerspb.Player{
			Id:   p.ID,
			Name: p.Name,
			Team: p.Team,
			Pos:  p.Pos,
		},
	}, nil
}

func (s *Server) ListPlayers(ctx context.Context, in *playerspb.ListPlayersRequest) (*playerspb.ListPlayersResponse, error) {
	all := s.repo.All()

	out := &playerspb.ListPlayersResponse{
		Players: make([]*playerspb.Player, 0, len(all)),
	}

	for _, p := range all {
		out.Players = append(out.Players, &playerspb.Player{
			Id:   p.ID,
			Name: p.Name,
			Team: p.Team,
			Pos:  p.Pos,
		})
	}

	return out, nil
}

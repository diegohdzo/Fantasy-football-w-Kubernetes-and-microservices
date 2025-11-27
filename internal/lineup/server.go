package lineup

import (
	"context"

	lineuppb "fantasyfoot22/proto/lineup"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	lineuppb.UnimplementedLineupServer
	repo    Repo
	players PlayersClient
	score   ScoreClient
}

func NewServer(r Repo, pc PlayersClient, sc ScoreClient) *Server {
	return &Server{
		repo:    r,
		players: pc,
		score:   sc,
	}
}

func (s *Server) Get(ctx context.Context, in *lineuppb.GetRequest) (*lineuppb.GetResponse, error) {
	lp := s.repo.Get(in.GetUserId())

	return &lineuppb.GetResponse{
		UserId: lp.UserID,
		Slots:  lp.Slots,
	}, nil
}

func (s *Server) Add(ctx context.Context, in *lineuppb.AddRequest) (*lineuppb.AddResponse, error) {
	ok, err := s.players.Exists(ctx, in.GetPlayerId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "players service error: %v", err)
	}
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "invalid player id")
	}

	s.repo.Put(in.GetUserId(), in.GetSlot(), in.GetPlayerId())
	return &lineuppb.AddResponse{}, nil
}

func (s *Server) Remove(ctx context.Context, in *lineuppb.RemoveRequest) (*lineuppb.RemoveResponse, error) {
	s.repo.Remove(in.GetUserId(), in.GetSlot())
	return &lineuppb.RemoveResponse{}, nil
}

func (s *Server) Score(
	ctx context.Context,
	req *lineuppb.ScoreRequest,
) (*lineuppb.ScoreResponse, error) {

	// Obtenemos el lineup del usuario desde el repo
	lp := s.repo.Get(req.GetUserId())

	// Armamos el slice de IDs de jugadores
	ids := make([]string, 0, len(lp.Slots))
	for _, id := range lp.Slots {
		ids = append(ids, id)
	}

	// Llamamos al microservicio de score vía gRPC client
	total, err := s.score.Calc(ctx, req.GetUserId(), ids)
	if err != nil {
		return nil, err
	}

	// Devolvemos respuesta gRPC de lineup
	return &lineuppb.ScoreResponse{
		UserId: req.GetUserId(),
		Total:  total,
	}, nil
}

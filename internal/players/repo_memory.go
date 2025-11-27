package players

type Player struct {
	ID   string
	Name string
	Team string
	Pos  string
}

type Repo interface {
	Get(id string) (Player, bool)
	All() []Player
}

type MemRepo struct {
	items map[string]Player
}

func NewMemRepo() *MemRepo {
	return &MemRepo{
		items: map[string]Player{
			"P1": {ID: "P1", Name: "Josh Allen", Team: "BUF", Pos: "QB"},
			"P2": {ID: "P2", Name: "Bijan Robinson", Team: "ATL", Pos: "RB"},
			"P3": {ID: "P3", Name: "Justin Jefferson", Team: "MIN", Pos: "WR"},
			"P4": {ID: "P4", Name: "Travis Kelce", Team: "KC", Pos: "TE"},
		},
	}
}

func (r *MemRepo) Get(id string) (Player, bool) {
	p, ok := r.items[id]
	return p, ok
}

func (r *MemRepo) All() []Player {
	out := make([]Player, 0, len(r.items))
	for _, p := range r.items {
		out = append(out, p)
	}
	return out
}

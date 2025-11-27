package score

type Repo interface {
	Get(id string) (float64, bool)
}

type MemRepo struct {
	values map[string]float64
}

func NewMemRepo() *MemRepo {
	return &MemRepo{
		values: map[string]float64{
			"P1": 24.5,
			"P2": 18.0,
			"P3": 22.3,
			"P4": 16.7,
		},
	}
}

func (r *MemRepo) Get(id string) (float64, bool) {
	v, ok := r.values[id]
	return v, ok
}

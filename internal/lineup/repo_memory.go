package lineup

type Lineup struct {
	UserID string
	Slots  map[string]string
}

type Repo interface {
	Get(user string) *Lineup
	Put(user, slot, playerID string)
	Remove(user, slot string)
}

type MemRepo struct {
	items map[string]*Lineup
}

func NewMemRepo() *MemRepo {
	return &MemRepo{
		items: make(map[string]*Lineup),
	}
}

func (r *MemRepo) Get(user string) *Lineup {
	lp, ok := r.items[user]
	if !ok {
		lp = &Lineup{
			UserID: user,
			Slots:  make(map[string]string),
		}
		r.items[user] = lp
	}
	return lp
}

func (r *MemRepo) Put(user, slot, playerID string) {
	lp := r.Get(user)
	lp.Slots[slot] = playerID
}

func (r *MemRepo) Remove(user, slot string) {
	lp := r.Get(user)
	delete(lp.Slots, slot)
}

// NewMemoryRepo devuelve un repositorio en memoria que implementa Repo.
func NewMemoryRepo() Repo {
	return NewMemRepo()
}

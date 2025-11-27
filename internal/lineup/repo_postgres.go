package lineup

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(ctx context.Context, dsn string) (*PostgresRepo, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	r := &PostgresRepo{pool: pool}
	if err := r.initSchema(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return r, nil
}

func (r *PostgresRepo) initSchema(ctx context.Context) error {
	const q = `
CREATE TABLE IF NOT EXISTS lineups (
  user_id   TEXT NOT NULL,
  slot      TEXT NOT NULL,
  player_id TEXT NOT NULL,
  PRIMARY KEY (user_id, slot)
);`
	_, err := r.pool.Exec(ctx, q)
	return err
}

// Get obtiene el lineup de un usuario desde la BD.
func (r *PostgresRepo) Get(user string) *Lineup {
	lp := &Lineup{
		UserID: user,
		Slots:  make(map[string]string),
	}

	rows, err := r.pool.Query(ctxOrBG(), `SELECT slot, player_id FROM lineups WHERE user_id = $1`, user)
	if err != nil {
		// Si algo falla, devolvemos lineup vacío pero no rompemos el servicio
		return lp
	}
	defer rows.Close()

	for rows.Next() {
		var slot, pid string
		if err := rows.Scan(&slot, &pid); err == nil {
			lp.Slots[slot] = pid
		}
	}

	return lp
}

// Put inserta o actualiza un slot.
func (r *PostgresRepo) Put(user, slot, playerID string) {
	_, _ = r.pool.Exec(ctxOrBG(), `
INSERT INTO lineups (user_id, slot, player_id)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, slot)
DO UPDATE SET player_id = EXCLUDED.player_id
`, user, slot, playerID)
}

// Remove borra un slot del lineup.
func (r *PostgresRepo) Remove(user, slot string) {
	_, _ = r.pool.Exec(ctxOrBG(),
		`DELETE FROM lineups WHERE user_id = $1 AND slot = $2`,
		user, slot)
}

// ctxOrBG nos da un contexto sencillo para llamadas cortas.
func ctxOrBG() context.Context {
	return context.Background()
}

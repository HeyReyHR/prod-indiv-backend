package feature_flag

import "github.com/jackc/pgx/v5"

type repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *repository {
	return &repository{
		db: db,
	}
}

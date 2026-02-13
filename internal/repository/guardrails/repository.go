package guardrails

import (
	"github.com/ClickHouse/clickhouse-go/v2"
)

type repository struct {
	db clickhouse.Conn
}

func NewRepository(db clickhouse.Conn) *repository {
	return &repository{
		db: db,
	}
}

package simple_sql

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func InsertRow(
	ctx context.Context,
	conn *pgx.Conn,
	title string,
	description string,
	completed bool,
	created_at time.Time,
) error {

	// ниже ручной ввод для БД через запрос
	// sqlQuery := `
	// INSERT INTO tasks (title, description, completed, created_at)
	// VALUES ('ПЭС', 'Погулять с бобиком', FALSE, '2026-11-26 00:13:24'
	// );
	// `

	sqlQuery := `
	INSERT INTO tasks (title, description, completed, created_at)
	VALUES ($1, $2, $3, $4
	);
	`
	_, err := conn.Exec(ctx, sqlQuery, title, description, completed, created_at)

	return err

}

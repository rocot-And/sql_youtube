package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func InsertRow(
	ctx context.Context,
	conn *pgx.Conn,
	task TaskModel,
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
	_, err := conn.Exec(
		ctx,
		sqlQuery,
		task.Title,
		task.Description,
		task.Completed,
		task.Created_at,
	)

	return err

}

package simpleconnection

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func CheckConnecton() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:1346@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}

	fmt.Println("Подключение к БД произошло успешно!")
}

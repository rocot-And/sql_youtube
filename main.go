package main

import (
	"context"
	"fmt"
	simpleconnection "postgres/feature_postgres/simple_connection"
	"postgres/feature_postgres/simple_sql"
)

func main() {

	// val := os.Getenv("phone_number")
	// if val != "" {
	// 	fmt.Println("val:", val)
	// } else {
	// 	fmt.Println("Переменная val не задана!")
	// }

	ctx := context.Background()

	conn, err := simpleconnection.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}

	if err := simple_sql.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	// for i := 9; i <= 15; i++ {
	// 	task := simple_sql.TaskModel{
	// 		Title:       fmt.Sprintf("Обед%d", i),
	// 		Description: fmt.Sprintf("Покушац надо_ %d", i),
	// 		Completed:   false,
	// 		Created_at:  time.Now(),
	// 	}
	// 	if err := simple_sql.InsertRow(ctx, conn, task); err != nil {
	// 		panic(err)
	// 	}

	// }

	// if err := simple_sql.UpdateRow(ctx, conn); err != nil {
	// 	panic(err)
	// }

	// if err := simple_sql.DeleteRow(ctx, conn); err != nil {
	// 	panic(err)
	// }

	// tasks, err := simple_sql.SelectRows(ctx, conn)
	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(tasks)

	// tasks, err := simple_sql.SelectRows(ctx, conn)
	// if err != nil {
	// 	panic(err)
	// }

	// for _, task := range tasks {
	// 	if task.ID == 3 {
	// 		task.Title = "Собака2 > Кошка"
	// 		task.Description = "После Бобика покормить Мурзика"
	// 		task.Completed = false
	// 		now := time.Now()
	// 		task.Completed_at = &now
	// 		if err := simple_sql.UpdateTask(ctx, conn, task); err != nil {
	// 			panic(err)
	// 		}
	// 		break
	// 	}
	// }

	fmt.Println("succeed!")
}

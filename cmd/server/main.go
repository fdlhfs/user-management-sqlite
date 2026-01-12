package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"

	cmd "go-user-crud/internal/application/user/command"
	qry "go-user-crud/internal/application/user/query"
	handler "go-user-crud/internal/infrastructure/http"
	repo "go-user-crud/internal/infrastructure/persistence"
	router "go-user-crud/internal/interfaces/http"
)

func main() {
	db, err := sql.Open("sqlite", "./users.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Pastikan koneksi DB valid
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// Auto create table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			email TEXT
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repo.NewSQLiteUserRepository(db)

	h := &handler.UserHandler{
		Create: &cmd.CreateUserCommand{Repo: userRepo},
		Update: &cmd.UpdateUserCommand{Repo: userRepo},
		Delete: &cmd.DeleteUserCommand{Repo: userRepo},
		Get:    &qry.GetUserQuery{Repo: userRepo},
		List:   &qry.ListUserQuery{Repo: userRepo},
	}

	r := router.NewRouter(h)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

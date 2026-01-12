package persistence

import (
	"database/sql"

	"go-user-crud/internal/domain/user"

	_ "modernc.org/sqlite"
)

type SQLiteUserRepository struct {
	DB *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{DB: db}
}

func (r *SQLiteUserRepository) Create(u *user.User) error {
	res, err := r.DB.Exec(
		"INSERT INTO users(name, email) VALUES (?, ?)",
		u.Name, u.Email,
	)
	if err != nil {
		return err
	}
	u.ID, _ = res.LastInsertId()
	return nil
}

func (r *SQLiteUserRepository) Update(u *user.User) error {
	_, err := r.DB.Exec(
		"UPDATE users SET name=?, email=? WHERE id=?",
		u.Name, u.Email, u.ID,
	)
	return err
}

func (r *SQLiteUserRepository) Delete(id int64) error {
	_, err := r.DB.Exec("DELETE FROM users WHERE id=?", id)
	return err
}

func (r *SQLiteUserRepository) FindByID(id int64) (*user.User, error) {
	row := r.DB.QueryRow(
		"SELECT id, name, email FROM users WHERE id=?", id,
	)

	u := &user.User{}
	err := row.Scan(&u.ID, &u.Name, &u.Email)
	return u, err
}

func (r *SQLiteUserRepository) FindAll() ([]*user.User, error) {
	rows, err := r.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*user.User{}
	for rows.Next() {
		u := &user.User{}
		rows.Scan(&u.ID, &u.Name, &u.Email)
		users = append(users, u)
	}
	return users, nil
}

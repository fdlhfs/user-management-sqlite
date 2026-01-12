package query

import "go-user-crud/internal/domain/user"

type ListUserQuery struct {
	Repo user.Repository
}

func (q *ListUserQuery) Execute() ([]*user.User, error) {
	return q.Repo.FindAll()
}

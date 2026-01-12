package query

import "go-user-crud/internal/domain/user"

type GetUserQuery struct {
	Repo user.Repository
}

func (q *GetUserQuery) Execute(id int64) (*user.User, error) {
	return q.Repo.FindByID(id)
}

package command

import "go-user-crud/internal/domain/user"

type DeleteUserCommand struct {
	Repo user.Repository
}

func (c *DeleteUserCommand) Execute(id int64) error {
	return c.Repo.Delete(id)
}

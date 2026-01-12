package command

import "go-user-crud/internal/domain/user"

type UpdateUserCommand struct {
	Repo user.Repository
}

func (c *UpdateUserCommand) Execute(u *user.User) error {
	return c.Repo.Update(u)
}

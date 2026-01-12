package command

import "go-user-crud/internal/domain/user"

type CreateUserCommand struct {
	Repo user.Repository
}

func (c *CreateUserCommand) Execute(u *user.User) error {
	return c.Repo.Create(u)
}

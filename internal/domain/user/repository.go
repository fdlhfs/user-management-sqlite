package user

type Repository interface {
	Create(user *User) error
	Update(user *User) error
	Delete(id int64) error
	FindByID(id int64) (*User, error)
	FindAll() ([]*User, error)
}

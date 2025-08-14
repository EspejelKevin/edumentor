package domain

type DBRepository interface {
	GetUserByEmail(email string) (*User, error)
	CreateUser(user User) error
}

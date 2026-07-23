package domain

type User struct {
	Id    int
	Name  string
	Email string
}

func NewUser(name, email string) *User {
	user := User{
		Name:  name,
		Email: email,
	}

	return &user
}

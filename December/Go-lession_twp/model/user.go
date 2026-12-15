package model

type User struct {
	ID   uint
	Name string
	Age  int
}

func NewUser(name string, age int) User {
	return User{
		Name: name,
		Age:  age,
	}
}

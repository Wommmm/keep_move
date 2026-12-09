package user

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func NewUser(name string, age int) User {
	return User{
		Name: name,
		Age:  age,
	}
}

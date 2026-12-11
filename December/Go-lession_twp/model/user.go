package model

type User struct {
	Name string `json:"name" binding:"required,max=50"`
	Age  int    `json:"age" binding:"gte=0,lte=150"`
}

func NewUser(name string, age int) User {
	return User{
		Name: name,
		Age:  age,
	}
}

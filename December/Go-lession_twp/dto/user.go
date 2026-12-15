package dto

type UserRequest struct {
	Name string `json:"name" binding:"required,max=50"`
	Age  *int   `json:"age" binding:"required,gte=0,lte=150"`
}

type UserResponse struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type CreateUserResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

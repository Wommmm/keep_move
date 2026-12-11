package main

import (
	"fmt"

	"go-learning/router"
)

func main() {
	r := router.SetupRouter()

	if err := r.Run("127.0.0.1:8080"); err != nil {
		fmt.Println(err)
	}

}

package main

import (
	"github.com/gin-gonic/gin"

	t "example/restapi/controller"
)

// main function initializes the Gin router and sets up the routes for the Todo API
// It listens on port 9090.
func main() {
	router := gin.Default()
	router.GET("/todos", t.GetTodos)
	router.GET("/todos/:id", t.GetTodo)
	router.POST("/todos", t.AddTodo)
	router.PATCH("/todos/:id", t.ToggleTodoStatus)
	router.DELETE("/todos/:id", t.DeleteTodo)
	router.PUT("/todos", t.UpdateTodo)
	router.Run("localhost:9090")
}

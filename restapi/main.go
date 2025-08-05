package main

import (
	"github.com/gin-gonic/gin"

	t "example/restapi/controller"
)

// var todos = []model.Todo{
// 	{ID: "1", Item: "Learn Go", Completed: false},
// 	{ID: "2", Item: "Build a REST API", Completed: false},
// 	{ID: "3", Item: "Deploy to production", Completed: false},
// }

// func getTodos(context *gin.Context) {
// 	context.IndentedJSON(http.StatusOK, todos)
// }

// func addTodo(context *gin.Context) {
// 	var newTodo model.Todo
// 	if err := context.BindJSON(&newTodo); err != nil {
// 		context.AbortWithStatus(http.StatusBadRequest)
// 		return
// 	}
// 	_, _, err := getTodoById(newTodo.ID)
// 	if err == nil {
// 		context.IndentedJSON(http.StatusConflict, gin.H{"message": "todo already exists"})
// 		return
// 	}
// 	todos = append(todos, newTodo)
// 	context.IndentedJSON(http.StatusCreated, newTodo)
// }

// func getTodoById(id string) (*model.Todo, int, error) {
// 	for i, t := range todos {
// 		if t.ID == id {
// 			return &todos[i], i, nil
// 		}
// 	}
// 	return nil, -1, errors.New("todo not found")
// }

// func getTodo(context *gin.Context) {
// 	id := context.Param("id")
// 	todo, _, err := getTodoById(id)
// 	if err != nil {
// 		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
// 		return
// 	}
// 	context.IndentedJSON(http.StatusOK, todo)
// }

// func toggleTodoStatus(context *gin.Context) {
// 	id := context.Param("id")
// 	todo, _, err := getTodoById(id)
// 	if err != nil {
// 		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
// 		return
// 	}
// 	todo.Completed = !todo.Completed
// 	context.IndentedJSON(http.StatusOK, todo)
// }

// func deleteTodo(context *gin.Context) {
// 	id := context.Param("id")
// 	_, index, err := getTodoById(id)
// 	if err != nil {
// 		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
// 		return
// 	}
// 	todos = append(todos[:index], todos[index+1:]...)
// 	context.IndentedJSON(http.StatusOK, gin.H{"message": "todo deleted"})
// }

// func updateTodo(context *gin.Context) {
// 	var updatedTodo model.Todo
// 	if err := context.BindJSON(&updatedTodo); err != nil {
// 		context.AbortWithStatus(http.StatusBadRequest)
// 		return
// 	}

// 	_, index, err := getTodoById(updatedTodo.ID)
// 	if err != nil {
// 		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
// 		return
// 	}
// 	todos[index] = updatedTodo
// 	context.IndentedJSON(http.StatusOK, updatedTodo)
// }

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

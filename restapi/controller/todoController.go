package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"example/restapi/model"
)

var todos = []model.Todo{
	{ID: "1", Item: "Learn Go", Completed: false},
	{ID: "2", Item: "Build a REST API", Completed: false},
	{ID: "3", Item: "Deploy to production", Completed: false},
}

func GetTodos(context *gin.Context) {
	context.IndentedJSON(http.StatusOK, todos)
}

func AddTodo(context *gin.Context) {
	var newTodo model.Todo
	if err := context.BindJSON(&newTodo); err != nil {
		context.AbortWithStatus(http.StatusBadRequest)
		return
	}
	_, _, err := GetTodoById(newTodo.ID)
	if err == nil {
		context.IndentedJSON(http.StatusConflict, gin.H{"message": "todo already exists"})
		return
	}
	todos = append(todos, newTodo)
	context.IndentedJSON(http.StatusCreated, newTodo)
}

func GetTodoById(id string) (*model.Todo, int, error) {
	for i, t := range todos {
		if t.ID == id {
			return &todos[i], i, nil
		}
	}
	return nil, -1, errors.New("todo not found")
}

func GetTodo(context *gin.Context) {
	id := context.Param("id")
	todo, _, err := GetTodoById(id)
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	context.IndentedJSON(http.StatusOK, todo)
}

func ToggleTodoStatus(context *gin.Context) {
	id := context.Param("id")
	todo, _, err := GetTodoById(id)
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	todo.Completed = !todo.Completed
	context.IndentedJSON(http.StatusOK, todo)
}

func DeleteTodo(context *gin.Context) {
	id := context.Param("id")
	_, index, err := GetTodoById(id)
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	todos = append(todos[:index], todos[index+1:]...)
	context.IndentedJSON(http.StatusOK, gin.H{"message": "todo deleted"})
}

func UpdateTodo(context *gin.Context) {
	var updatedTodo model.Todo
	if err := context.BindJSON(&updatedTodo); err != nil {
		context.AbortWithStatus(http.StatusBadRequest)
		return
	}

	_, index, err := GetTodoById(updatedTodo.ID)
	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	todos[index] = updatedTodo
	context.IndentedJSON(http.StatusOK, updatedTodo)
}

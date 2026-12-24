package main

import "github.com/gin-gonic/gin"

type createRequest struct {
	Title    string `json:"title" binding:"required"`
	Priority int    `json:"priority" binding:"required,min=1,max=3"`
}

func newRouter(store *Store) *gin.Engine {
	r := baseRouter()
	api := r.Group("/api/v1")
	api.GET("/tasks", listTasks(store))
	api.GET("/tasks/:id", getTask(store))
	api.POST("/tasks", createTask(store))
	return r
}

func listTasks(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !validStatus(status) {
			fail(c, 400, "invalid status")
			return
		}
		c.JSON(200, store.list(status))
	}

}

func getTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}
		task, found := store.get(id)
		if !found {
			fail(c, 404, "task not found")
			return
		}
		c.JSON(200, task)
		// TODO: implement getTask according to README.md.

	}
}

func createTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := createRequest{}
		if !readJSON(c, &req) {
			return
		}
		title := cleanTitle(req.Title)
		if title == "" {
			fail(c, 400, "title cannot be empty")
			return
		}
		task := store.add(title, req.Priority)
		c.JSON(201, task)
	}
}

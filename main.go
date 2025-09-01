package main

import (
	"gin_practice/db"
	Models "gin_practice/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	db.DbConfig()
	server := gin.Default()
	server.GET("/events", getEvents)
	server.POST("/add_event", addEvents)
	server.Run(":8080")
}

func getEvents(c *gin.Context) {
	var events = Models.GetAllEvent()
	c.JSON(http.StatusOK, events)
}
func addEvents(c *gin.Context) {
	var res Models.BaseResponse
	var event Models.Event
	c.ShouldBindJSON(&event)
	err := event.SaveEvent()
	if err != nil {
		res.StatusCode = http.StatusInternalServerError
		res.Message = "Can not add event"
		c.JSON(http.StatusInternalServerError, res)
		return
	}
	res.Data = event
	res.StatusCode = http.StatusOK
	res.Message = "Event Added"
	c.JSON(http.StatusOK, res)
}

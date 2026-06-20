package router

import (
	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	route := gin.Default()

	return route
}

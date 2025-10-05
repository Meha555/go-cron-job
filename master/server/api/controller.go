package api

import "github.com/gin-gonic/gin"

type Controller interface {
	RegisterRouter(router *gin.RouterGroup)
}

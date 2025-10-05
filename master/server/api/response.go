package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Errno
	Data interface{} `json:"data"`
}

func (r *Response) String() string {
	respStr, _ := json.Marshal(r)
	return string(respStr)
}

func RespFailed(c *gin.Context, httpCode int, eno Errno, data ...interface{}) {
	if len(data) > 1 {
		panic("len(data) shoudn't more than 1")
	}
	resp := Response{
		Errno: eno,
		Data:  data,
	}
	c.JSON(httpCode, resp)
}

func RespSuccess(c *gin.Context, data interface{}) {
	resp := Response{
		Errno: ErrOk,
		Data:  data,
	}
	c.JSON(http.StatusOK, resp)
}

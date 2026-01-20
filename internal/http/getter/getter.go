package getter

import (
	"github.com/gin-gonic/gin"
)

func GetRequest(c *gin.Context, obj any) error {

	contentType := c.Request.Header.Get("Content-Type")

	if contentType == "application/json" {
		err := c.ShouldBindJSON(obj)
		if err != nil {
			return err
		}
	} else {
		err := c.ShouldBind(obj)
		if err != nil {
			return err
		}
	}
	return nil
}
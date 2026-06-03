package router

import (
	"figurinhas-api/handler"

	"github.com/gin-gonic/gin"
)

func Setup(h *handler.FigurinhaHandler) *gin.Engine {
	r := gin.Default()

	figs := r.Group("/figurinha")
	{
		figs.POST("", h.Create)
		figs.GET("", h.List)
		figs.GET("/:id", h.GetByID)
		figs.PUT("/:id", h.Update)
		figs.DELETE("/:id", h.Delete)
	}

	return r
}

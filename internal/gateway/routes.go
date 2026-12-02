package gateway

import (
	"github.com/alfianX/jserver/internal/gateway/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, lg *logrus.Logger, db *gorm.DB) func() {
	h := handler.NewHandler(lg, r, db)

	r.Use(h.MiddlewareLogger())
	r.GET("/healthz", h.Health)
	s := r.Group("/api/jserver")
	s.Any("/*action", h.Actions)
	// s.GET("/createKeyRSA", handler.CreateKeyRSA)

	return h.Close
}

package billingremun

import (
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillingRemunServer struct {
	router     *gin.Engine
	service    *BillingRemunService
	controller *BillingRemunController
}

func NewBillingRemunServer(router *gin.Engine, db *gorm.DB) *BillingRemunServer {
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Cannot get sql.DB instance:", err)
	}

	service := NewBillingRemunService(sqlDB)
	controller := NewBillingRemunController(service)

	return &BillingRemunServer{
		router:     router,
		service:    service,
		controller: controller,
	}
}

func (s *BillingRemunServer) SetupRoutes(router *gin.Engine) {
	billingRemunGroup := router.Group("/api/billing-remun")
	{
		billingRemunGroup.GET("/send-data/:no_registrasi", s.controller.SendDataRemun)
	}
}

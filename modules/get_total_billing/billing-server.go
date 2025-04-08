package gettotalbilling

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillingServer struct {
	router  *gin.RouterGroup
	version string
	db      *gorm.DB
}

func NewBillingServer(router *gin.RouterGroup, db *gorm.DB) *BillingServer {
	return &BillingServer{
		router:  router,
		version: "/v1.0",
		db:      db,
	}
}

func (s *BillingServer) Init() {
	billingController := NewController(s.db)

	billingRouter := s.router.Group(s.version + "/billing")
	{
		billingRouter.GET("total/:no_registrasi", billingController.GetTotalBilling)
	}
}

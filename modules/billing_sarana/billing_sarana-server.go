package billingsarana

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillingSaranaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewBillingSaranaServer(router *gin.RouterGroup, db *gorm.DB) *BillingSaranaServer {
	return &BillingSaranaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *BillingSaranaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&BillingSarana{})
		if err != nil {
			log.Printf("Failed to auto migrate BillingSarana: %v", err)
		}
	}

	billingSaranaService := NewBillingSaranaService(s.db)
	billingSaranaController := NewBillingSaranaController(billingSaranaService)

	billingSaranaRouter := s.router.Group(s.version + "/billing-sarana")
	{
		billingSaranaRouter.GET("/getlist", billingSaranaController.GetAllBillingSarana)
		billingSaranaRouter.GET("/getlist-by-id-billing/:id_billing", billingSaranaController.GetBillingSaranaByIdBilling)
		billingSaranaRouter.GET("/getlist-by-no-registrasi/:no_registrasi", billingSaranaController.GetBillingSaranaBy)
		billingSaranaRouter.POST("/create", billingSaranaController.CreateBillingSarana)
		billingSaranaRouter.PUT("/update", billingSaranaController.UpdateBillingSarana)
		billingSaranaRouter.DELETE("/delete-by-id/:id", billingSaranaController.DeleteBillingSarana)
	}
}

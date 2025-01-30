package billingbarang

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillingBarangServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewBillingBarangServer(router *gin.RouterGroup, db *gorm.DB) *BillingBarangServer {
	return &BillingBarangServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *BillingBarangServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&BillingBarang{})
		if err != nil {
			log.Printf("Failed to auto migrate BillingBarang: %v", err)
		}
	}

	billingBarangService := NewBillingBarangService(s.db)
	billingBarangController := NewBillingBarangController(billingBarangService)

	billingBarangRouter := s.router.Group(s.version + "/billing-barang")
	{
		billingBarangRouter.GET("/getlist", billingBarangController.GetAllBillingBarang)
		billingBarangRouter.GET("/getlist-by-no-registrasi/:no_registrasi", billingBarangController.GetBillingBarangBy)
		billingBarangRouter.POST("/create", billingBarangController.CreateBillingBarang)
		billingBarangRouter.PUT("/update", billingBarangController.UpdateBillingBarang)
		billingBarangRouter.DELETE("/delete-by-id/:id", billingBarangController.DeleteBillingBarang)
	}
}

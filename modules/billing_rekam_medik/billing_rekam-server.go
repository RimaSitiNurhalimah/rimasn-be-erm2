package billingrekammedis

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BillingRekamMedikServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewBillingRekamMedikServer(router *gin.RouterGroup, db *gorm.DB, version string) *BillingRekamMedikServer {
	return &BillingRekamMedikServer{
		router:  router,
		db:      db,
		version: version,
	}
}

func (s *BillingRekamMedikServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&BillingRekamMedik{})
		if err != nil {
			log.Printf("Failed to auto migrate BillingRekamMedik: %v", err)
		}
	}

	billingRekamMedikService := NewBillingRekamMedikService(s.db)
	billingRekamMedikController := NewBillingRekamMedikController(billingRekamMedikService)

	billingRekamMedikRouter := s.router.Group(s.version + "/billing-rekam-medik")
	{
		billingRekamMedikRouter.GET("/getlist", billingRekamMedikController.GetAllBillingRekamMedik)
		billingRekamMedikRouter.GET("/getlist-by-id-billing/:id_billing", billingRekamMedikController.GetBillingRekamMedikByIdBilling)
		billingRekamMedikRouter.GET("/getlist-by-no-registrasi/:no_registrasi", billingRekamMedikController.GetBillingRekamMedikByNoRegistrasi)
		billingRekamMedikRouter.POST("/create", billingRekamMedikController.CreateBillingRekamMedik)
		billingRekamMedikRouter.PUT("/update", billingRekamMedikController.UpdateBillingRekamMedik)
		billingRekamMedikRouter.DELETE("/delete-by-id/:id", billingRekamMedikController.DeleteBillingRekamMedik)
	
}

}
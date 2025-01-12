package pasienmcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienMCUServer(router *gin.RouterGroup, db *gorm.DB) *PasienMCUServer {
	return &PasienMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.db.AutoMigrate(&PasienMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienMCU: %v", err)
		}
	}

	pasienMCUService := NewPasienMCUService(s.db)
	pasienMCUController := NewPasienMCUController(pasienMCUService)

	pasienMCURouter := s.router.Group(s.version + "/pasienmcu")
	{
		pasienMCURouter.GET("/getlist", pasienMCUController.GetList)
		pasienMCURouter.PUT("/update/status/:no_registrasi", pasienMCUController.UpdateStatus)
	}
}

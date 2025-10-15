package pemeriksaanklinisneuorologimcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PemeriksaanKlinisNeuorologiMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPemeriksaanKlinisNeuorologiMCUServer(router *gin.RouterGroup, db *gorm.DB) *PemeriksaanKlinisNeuorologiMCUServer {
	return &PemeriksaanKlinisNeuorologiMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PemeriksaanKlinisNeuorologiMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PemeriksaanKlinisNeuorologiMCU{}); err != nil {
			log.Printf("Failed to auto migrate PemeriksaanKlinisNeuorologiMCU: %v", err)
		}
	}

	service := NewPemeriksaanKlinisNeuorologiMCUService(s.db)
	controller := NewPemeriksaanKlinisNeuorologiMCUController(service)

	// Define API routes
	neurologiRouter := s.router.Group(s.version + "/pemeriksaan-klinis-neuorologi-mcu")
	{
		neurologiRouter.POST("/create", controller.Create)
		neurologiRouter.PUT("/update", controller.Update)
		neurologiRouter.DELETE("/delete/:id", controller.Delete)
		neurologiRouter.GET("/get-by-id/:id", controller.GetByID)
		neurologiRouter.GET("/get-list", controller.GetList)
	}
}

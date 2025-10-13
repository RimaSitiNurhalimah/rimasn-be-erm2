package hasilpemeriksaanekgmcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HasilPemeriksaanEKGMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewHasilPemeriksaanEKGMCUServer(router *gin.RouterGroup, db *gorm.DB) *HasilPemeriksaanEKGMCUServer {
	return &HasilPemeriksaanEKGMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *HasilPemeriksaanEKGMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&HasilPemeriksaanEKGMCU{}); err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanEKGMCU: %v", err)
		}
	}

	service := NewHasilPemeriksaanEKGMCUService(s.db)
	controller := NewHasilPemeriksaanEKGMCUController(service)

	// Define API routes
	ekgRouter := s.router.Group(s.version + "/hasil-pemeriksaan-ekg-mcu")
	{
		ekgRouter.POST("/create", controller.Create)
		ekgRouter.PUT("/update", controller.Update)
		ekgRouter.DELETE("/delete/:id", controller.Delete)
		ekgRouter.GET("/get-by-id/:id", controller.GetByID)
		ekgRouter.GET("/get-list", controller.GetList)
	}
}

package  suratketeranganscreeningtbanakmcu

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AutoMigrate
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&SuratKeteranganScreeningTBAnakMCU{}); err != nil {
		return fmt.Errorf("failed to migrate surat keterangan screening tb anak mcu table: %v", err)
	}

	return nil
}

// Struct server
type SuratKeteranganScreeningTBAnakMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// Constructor
func NewSuratKeteranganScreeningTBAnakMCUServer(router *gin.RouterGroup, db *gorm.DB) *SuratKeteranganScreeningTBAnakMCUServer {
	return &SuratKeteranganScreeningTBAnakMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init router dan migration
func (s *SuratKeteranganScreeningTBAnakMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SuratKeteranganScreeningTBAnakMCU{})
		if err != nil {
			log.Printf("Failed to auto migrate SuratKeteranganScreeningTBAnakMCU: %v", err)
		}
	}

	suratKeteranganScreeningTBAnakMCUService := NewSuratKeteranganScreeningTBAnakMCUService(s.db)
	suratKeteranganScreeningTBAnakMCUController := NewSuratKeteranganScreeningTBAnakMCUController(suratKeteranganScreeningTBAnakMCUService)

	suratKeteranganScreeningTBAnakMCURouter := s.router.Group(s.version + "/surat-keterangan-screening-tb-anak-mcu")
	{
		suratKeteranganScreeningTBAnakMCURouter.POST("/create", suratKeteranganScreeningTBAnakMCUController.Create)
		suratKeteranganScreeningTBAnakMCURouter.GET("/get-by-id/:id", suratKeteranganScreeningTBAnakMCUController.GetByID)
		suratKeteranganScreeningTBAnakMCURouter.GET("/get-list", suratKeteranganScreeningTBAnakMCUController.GetList)
		suratKeteranganScreeningTBAnakMCURouter.PUT("/update", suratKeteranganScreeningTBAnakMCUController.Update)
		suratKeteranganScreeningTBAnakMCURouter.DELETE("/delete/:id", suratKeteranganScreeningTBAnakMCUController.Delete)
	}
}

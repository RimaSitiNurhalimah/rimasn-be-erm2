package hasilpemeriksaankulitkelaminmcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HasilPemeriksaanKulitKelaminMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewHasilPemeriksaanKulitKelaminMCUServer membuat instance server baru
func NewHasilPemeriksaanKulitKelaminMCUServer(router *gin.RouterGroup, db *gorm.DB) *HasilPemeriksaanKulitKelaminMCUServer {
	return &HasilPemeriksaanKulitKelaminMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init inisialisasi route, service, dan controller
func (s *HasilPemeriksaanKulitKelaminMCUServer) Init() {
	// Load environment config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Auto migrate jika IsMigrate = "Y"
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&HasilPemeriksaanKulitKelaminMCU{}); err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanKulitKelaminMCU: %v", err)
		}
	}

	// Inisialisasi service & controller
	service := NewHasilPemeriksaanKulitKelaminMCUService(s.db)
	controller := NewHasilPemeriksaanKulitKelaminMCUController(service)

	// Definisi route API
	hasilpemeriksaankulitkelaminmcu := s.router.Group(s.version + "/hasil-pemeriksaan-kulit-kelamin-mcu")
	{
		hasilpemeriksaankulitkelaminmcu.POST("/create", controller.Create)
		hasilpemeriksaankulitkelaminmcu.PUT("/update", controller.Update)
		hasilpemeriksaankulitkelaminmcu.DELETE("/delete/:id", controller.Delete)
		hasilpemeriksaankulitkelaminmcu.GET("/get-by-id/:id", controller.GetByID)
		hasilpemeriksaankulitkelaminmcu.GET("/get-list", controller.GetList)
	}
}

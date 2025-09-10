package SuratPemeriksaanMata

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SuratPemeriksaanMataServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewSuratPemeriksaanMataServer(router *gin.RouterGroup, db *gorm.DB) *SuratPemeriksaanMataServer {
	return &SuratPemeriksaanMataServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *SuratPemeriksaanMataServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&SuratPemeriksaanMata{}); err != nil {
			log.Printf("Failed to auto migrate SuratPemeriksaanMata: %v", err)
		}
	}

	// inisialisasi service dan controller
	suratService := NewSuratPemeriksaanMataService(s.db)
	suratController := NewSuratPemeriksaanMataController(suratService)

	// definisi route
	suratRouter := s.router.Group(s.version + "/surat-pemeriksaan-mata")
	suratRouter.POST("/create", suratController.Create)
	suratRouter.PUT("/update", suratController.Update)
	suratRouter.DELETE("/delete/:id", suratController.Delete)
	suratRouter.GET("/get-by-id/:id", suratController.GetByID)
	suratRouter.GET("/get-list", suratController.GetList)
}
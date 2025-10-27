package suratketeranganhasilpemeriksaanmatamcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SuratKeteranganHasilPemeriksaanMataMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewSuratKeteranganHasilPemeriksaanMataMCUServer(router *gin.RouterGroup, db *gorm.DB) *SuratKeteranganHasilPemeriksaanMataMCUServer {
	return &SuratKeteranganHasilPemeriksaanMataMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *SuratKeteranganHasilPemeriksaanMataMCUServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate kalau config mengizinkan
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&SuratKeteranganHasilPemeriksaanMataMCU{}); err != nil {
			log.Printf("Failed to auto migrate SuratKeteranganHasilPemeriksaanMataMCU: %v", err)
		}
	}

	// init service & controller
	suratKeteranganHasilPemeriksaanMataMCUService := NewSuratKeteranganHasilPemeriksaanMataMCUService(s.db)
	suratKeteranganHasilPemeriksaanMataMCUController := NewSuratKeteranganHasilPemeriksaanMataMCUController(suratKeteranganHasilPemeriksaanMataMCUService)

	// definisi route
	suratKeteranganHasilPemeriksaanMataMCURouter := s.router.Group(s.version + "/surat-keterangan-hasil-pemeriksaan-mata-mcu")
	{
		suratKeteranganHasilPemeriksaanMataMCURouter.POST("/create", suratKeteranganHasilPemeriksaanMataMCUController.Create)
		suratKeteranganHasilPemeriksaanMataMCURouter.PUT("/update", suratKeteranganHasilPemeriksaanMataMCUController.Update)
		suratKeteranganHasilPemeriksaanMataMCURouter.DELETE("/delete/:id", suratKeteranganHasilPemeriksaanMataMCUController.Delete)
		suratKeteranganHasilPemeriksaanMataMCURouter.GET("/get-by-id/:id", suratKeteranganHasilPemeriksaanMataMCUController.GetByID)
		suratKeteranganHasilPemeriksaanMataMCURouter.GET("/get-list", suratKeteranganHasilPemeriksaanMataMCUController.GetList)
	}
}

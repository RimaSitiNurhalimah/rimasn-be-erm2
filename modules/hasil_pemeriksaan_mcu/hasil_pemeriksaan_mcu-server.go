package hasil_pemeriksaan_mcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HasilPemeriksaanMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewHasilPemeriksaanMCUServer(router *gin.RouterGroup, db *gorm.DB) *HasilPemeriksaanMCUServer {
	return &HasilPemeriksaanMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *HasilPemeriksaanMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&HasilPemeriksaanMCU{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanMCU: %v", err)
		}
	}

	hasilPemeriksaanMCUService := NewHasilPemeriksaanMCUService(s.db)
	hasilPemeriksaanMCUController := NewHasilPemeriksaanMCUController(hasilPemeriksaanMCUService)

	hasilPemeriksaanMCURouter := s.router.Group(s.version + "/erm/hasil-pemeriksaan-mcu")
	{
		hasilPemeriksaanMCURouter.POST("/create", hasilPemeriksaanMCUController.Create)
		hasilPemeriksaanMCURouter.PUT("/update", hasilPemeriksaanMCUController.Update)
		hasilPemeriksaanMCURouter.DELETE("/delete/:id", hasilPemeriksaanMCUController.Delete)
		hasilPemeriksaanMCURouter.GET("/getlist", hasilPemeriksaanMCUController.GetList)
		hasilPemeriksaanMCURouter.GET("/get-by-id/:id", hasilPemeriksaanMCUController.GetByID)
		hasilPemeriksaanMCURouter.GET("/get-by-no-rm/:no_rm", hasilPemeriksaanMCUController.GetByNoRM)
		hasilPemeriksaanMCURouter.GET("/get-by-no-registrasi/:no_registrasi", hasilPemeriksaanMCUController.GetByNoRegistrasi)
	}
}

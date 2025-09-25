package catatanpemindahanpasienantarruangan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatatanPemindahanPasienAntarRuanganServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewCatatanPemindahanPasienAntarRuanganServer(router *gin.RouterGroup, db *gorm.DB) *CatatanPemindahanPasienAntarRuanganServer {
	return &CatatanPemindahanPasienAntarRuanganServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *CatatanPemindahanPasienAntarRuanganServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CatatanPemindahanPasienAntarRuangan{})
		if err != nil {
			log.Printf("Failed to auto migrate CatatanPemindahanPasienAntarRuangan: %v", err)
		}
	}

	// init service & controller
	service := NewCatatanPemindahanPasienAntarRuanganService(s.db)
	controller := NewCatatanPemindahanPasienAntarRuanganController(service)

	// setup routes
	catatanRouter := s.router.Group(s.version + "/catatan-pemindahan-pasien-antar-ruangan")
	{
		catatanRouter.POST("/create", controller.Create)
		catatanRouter.PUT("/update", controller.Update)
		catatanRouter.DELETE("/delete/:id", controller.Delete)
		catatanRouter.GET("/get-by-id/:id", controller.GetByID)
		catatanRouter.GET("/get-list", controller.GetList)
	}
}

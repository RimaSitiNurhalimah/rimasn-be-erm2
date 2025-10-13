package laporanpengujiankesehatanmcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LaporanPengujianKesehatanMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewLaporanPengujianKesehatanMCUServer(router *gin.RouterGroup, db *gorm.DB) *LaporanPengujianKesehatanMCUServer {
	return &LaporanPengujianKesehatanMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *LaporanPengujianKesehatanMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&LaporanPengujianKesehatanMCU{}); err != nil {
			log.Printf("Failed to auto migrate LaporanPengujianKesehatanMCU: %v", err)
		}
	}

	service := NewLaporanPengujianKesehatanMCUService(s.db)
	controller := NewLaporanPengujianKesehatanMCUController(service)

	// Define API routes
	laporanRouter := s.router.Group(s.version + "/laporan-pengujian-kesehatan-mcu")
	{
		laporanRouter.POST("/create", controller.Create)
		laporanRouter.PUT("/update", controller.Update)
		laporanRouter.DELETE("/delete/:id", controller.Delete)
		laporanRouter.GET("/get-by-id/:id", controller.GetByID)
		laporanRouter.GET("/get-list", controller.GetList)
	}
}

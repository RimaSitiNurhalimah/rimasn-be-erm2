package laporanbrakhiterapiovoid

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LaporanBrakhiterapiOvoidServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewLaporanBrakhiterapiOvoidServer(router *gin.RouterGroup, db *gorm.DB) *LaporanBrakhiterapiOvoidServer {
	return &LaporanBrakhiterapiOvoidServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *LaporanBrakhiterapiOvoidServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&LaporanBrakhiterapiOvoid{}); err != nil {
			log.Printf("Failed to AutoMigrate LaporanBrakhiterapiOvoid: %v", err)
		}
	}

	// inisialisasi service dan controller
	service := NewLaporanBrakhiterapiOvoidService(s.db)
	controller := NewLaporanBrakhiterapiOvoidController(service)

	// definisi route
	router := s.router.Group(s.version + "/laporan-brakhiterapi-ovoid")
	router.POST("/create", controller.Create)
	router.PUT("/update", controller.Update)
	router.DELETE("/delete/:id", controller.Delete)
	router.GET("/get-by-id/:id", controller.GetByID)
	router.GET("/get-list", controller.GetList)
}

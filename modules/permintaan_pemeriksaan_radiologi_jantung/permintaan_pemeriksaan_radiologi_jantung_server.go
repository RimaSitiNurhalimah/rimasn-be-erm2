package PermintaanPemeriksaanRadiologiJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Struktur utama untuk server
type PermintaanPemeriksaanRadiologiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

// Constructor
func NewPermintaanPemeriksaanRadiologiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PermintaanPemeriksaanRadiologiJantungServer {
	return &PermintaanPemeriksaanRadiologiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

// Inisialisasi rute dan layanan
func (s *PermintaanPemeriksaanRadiologiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// AutoMigrate jika IsMigrate = "Y"
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PermintaanPemeriksaanRadiologiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate PermintaanPemeriksaanRadiologiJantung: %v", err)
		}
	}

	// Inisialisasi Service dan Controller
	permintaanPemeriksaanRadiologiJantungService := NewPermintaanPemeriksaanRadiologiJantungService(s.db, s.nc)
	permintaanPemeriksaanRadiologiJantungController := NewPermintaanPemeriksaanRadiologiJantungController(permintaanPemeriksaanRadiologiJantungService)

	// Routing
	permintaanPemeriksaanRadiologiJantungRouter := s.router.Group(s.version + "/permintaan-pemeriksaan-radiologi-jantung")
	{
		permintaanPemeriksaanRadiologiJantungRouter.POST("/create", permintaanPemeriksaanRadiologiJantungController.Create)
		permintaanPemeriksaanRadiologiJantungRouter.GET("/get-by-id/:id", permintaanPemeriksaanRadiologiJantungController.GetByID)
		permintaanPemeriksaanRadiologiJantungRouter.GET("/get-list", permintaanPemeriksaanRadiologiJantungController.GetList)
		permintaanPemeriksaanRadiologiJantungRouter.PUT("/update", permintaanPemeriksaanRadiologiJantungController.Update)
		permintaanPemeriksaanRadiologiJantungRouter.DELETE("/delete/:id", permintaanPemeriksaanRadiologiJantungController.Delete)
	}
}

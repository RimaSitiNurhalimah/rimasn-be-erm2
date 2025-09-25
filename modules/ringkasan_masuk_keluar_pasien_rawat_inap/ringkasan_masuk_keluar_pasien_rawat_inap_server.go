package ringkasanmasukkeluarpasienrawatinap

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RingkasanMasukKeluarPasienRawatInapServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewRingkasanMasukKeluarPasienRawatInapServer(router *gin.RouterGroup, db *gorm.DB) *RingkasanMasukKeluarPasienRawatInapServer {
	return &RingkasanMasukKeluarPasienRawatInapServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *RingkasanMasukKeluarPasienRawatInapServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&RingkasanMasukKeluarPasienRawatInap{}); err != nil {
			log.Printf("Failed to auto migrate RingkasanMasukKeluarPasienRawatInap: %v", err)
		}
	}

	// init service & controller
	service := NewRingkasanMasukKeluarPasienRawatInapService(s.db)
	controller := NewRingkasanMasukKeluarPasienRawatInapController(service)

	// routes
	router := s.router.Group(s.version + "/ringkasan-masuk-keluar-pasien-rawat-inap")
	{
		router.POST("/create", controller.Create)
		router.PUT("/update", controller.Update)
		router.DELETE("/delete/:id", controller.Delete)
		router.GET("/get-by-id/:id", controller.GetByID)
		router.GET("/get-list", controller.GetList)
	}
}

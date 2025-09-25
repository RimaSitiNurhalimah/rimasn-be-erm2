package RencanaKeperawatanJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Struktur utama untuk server
type RencanaKeperawatanJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

// Constructor untuk server
func NewRencanaKeperawatanJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *RencanaKeperawatanJantungServer {
	return &RencanaKeperawatanJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

// Inisialisasi route dan layanan
func (s *RencanaKeperawatanJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// AutoMigrate schema jika IsMigrate = "Y"
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&RencanaKeperawatanJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate RencanaKeperawatanJantung: %v", err)
		}
	}

	// Inisialisasi Service dan Controller
	rencanaKeperawatanJantungService := NewRencanaKeperawatanJantungService(s.db, s.nc)
	rencanaKeperawatanJantungController := NewRencanaKeperawatanJantungController(rencanaKeperawatanJantungService)

	// Routing
	rencanaKeperawatanJantungRouter := s.router.Group(s.version + "/rencana-keperawatan-jantung")
	{
		rencanaKeperawatanJantungRouter.POST("/create", rencanaKeperawatanJantungController.Create)
		rencanaKeperawatanJantungRouter.GET("/get-by-id/:id", rencanaKeperawatanJantungController.GetByID)
		rencanaKeperawatanJantungRouter.GET("/get-list", rencanaKeperawatanJantungController.GetList)
		rencanaKeperawatanJantungRouter.PUT("/update", rencanaKeperawatanJantungController.Update)
		rencanaKeperawatanJantungRouter.DELETE("/delete/:id", rencanaKeperawatanJantungController.Delete)
	}
}

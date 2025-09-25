package PengkajianSebelumSedasiJantung

import (
	"be-erm/helper" 
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Struktur utama untuk server
type PengkajianSebelumSedasiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

// Fungsi NewPengkajianSebelumSedasiJantungServer adalah constructor untuk server
func NewPengkajianSebelumSedasiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PengkajianSebelumSedasiJantungServer {
	return &PengkajianSebelumSedasiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

// Inisialisasi rute dan layanan
func (s *PengkajianSebelumSedasiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Otomatis migrasi skema database jika IsMigrate disetel ke "Y"
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianSebelumSedasiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianSebelumSedasiJantung: %v", err)
		}
	}

	// Inisialisasi Service dan Controller
	pengkajianSebelumSedasiJantungService := NewPengkajianSebelumSedasiJantungService(s.db, s.nc)
	pengkajianSebelumSedasiJantungController := NewPengkajianSebelumSedasiJantungController(pengkajianSebelumSedasiJantungService)

	// Routing
	pengkajianSebelumSedasiJantungRouter := s.router.Group(s.version + "/pengkajian-sebelum-sedasi-jantung")
	{
		pengkajianSebelumSedasiJantungRouter.POST("/create", pengkajianSebelumSedasiJantungController.Create)
		pengkajianSebelumSedasiJantungRouter.GET("/get-by-id/:id", pengkajianSebelumSedasiJantungController.GetByID)
		pengkajianSebelumSedasiJantungRouter.GET("/get-list", pengkajianSebelumSedasiJantungController.GetList)
		pengkajianSebelumSedasiJantungRouter.PUT("/update", pengkajianSebelumSedasiJantungController.Update)
		pengkajianSebelumSedasiJantungRouter.DELETE("/delete/:id", pengkajianSebelumSedasiJantungController.Delete)
	}
}
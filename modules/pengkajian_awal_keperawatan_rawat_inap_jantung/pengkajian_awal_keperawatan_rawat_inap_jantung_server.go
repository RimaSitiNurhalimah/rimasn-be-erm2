package PengkajianAwalKeperawatanRawatInapJantung

import (
	"log"
	
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// PengkajianAwalKeperawatanRawatInapJantungServer adalah struktur utama untuk server
type PengkajianAwalKeperawatanRawatInapJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

// NewPengkajianAwalKeperawatanRawatInapJantungServer adalah constructor untuk server
func NewPengkajianAwalKeperawatanRawatInapJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PengkajianAwalKeperawatanRawatInapJantungServer {
	return &PengkajianAwalKeperawatanRawatInapJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

// Init menginisialisasi rute dan layanan
func (s *PengkajianAwalKeperawatanRawatInapJantungServer) Init() {
	// Catatan: Asumsi `helper.LoadConfig` ada. Jika tidak ada, baris ini harus disesuaikan atau dihapus.
	// configEnv, err := helper.LoadConfig(".")
	// if err != nil {
	// 	log.Fatal("Cannot load config:", err)
	// }

	// Otomatis migrasi skema database jika IsMigrate disetel ke "Y"
	// if configEnv.IsMigrate == "Y" {
	err := s.db.AutoMigrate(&PengkajianAwalKeperawatanRawatInapJantung{})
	if err != nil {
		log.Printf("Failed to auto migrate PengkajianAwalKeperawatanRawatInapJantung: %v", err)
	}
	// }

	// Inisialisasi Service dan Controller
	pengkajianAwalKeperawatanRawatInapJantungService := NewPengkajianAwalKeperawatanRawatInapJantungService(s.db, s.nc)
	pengkajianAwalKeperawatanRawatInapJantungController := NewPengkajianAwalKeperawatanRawatInapJantungController(pengkajianAwalKeperawatanRawatInapJantungService)

	// Routing
	pengkajianAwalKeperawatanRawatInapJantungRouter := s.router.Group(s.version + "/pengkajian-awal-keperawatan-rawat-inap-jantung")
	{
		pengkajianAwalKeperawatanRawatInapJantungRouter.POST("/create", pengkajianAwalKeperawatanRawatInapJantungController.Create)
		pengkajianAwalKeperawatanRawatInapJantungRouter.GET("/get-by-id/:id", pengkajianAwalKeperawatanRawatInapJantungController.GetByID)
		pengkajianAwalKeperawatanRawatInapJantungRouter.GET("/get-list", pengkajianAwalKeperawatanRawatInapJantungController.GetList)
		pengkajianAwalKeperawatanRawatInapJantungRouter.PUT("/update", pengkajianAwalKeperawatanRawatInapJantungController.Update)
		pengkajianAwalKeperawatanRawatInapJantungRouter.DELETE("/delete/:id", pengkajianAwalKeperawatanRawatInapJantungController.Delete)
	}
}
package laporanigdsirs

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanIgdSirsServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanIgdSirsServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanIgdSirsServer {
	return &LaporanIgdSirsServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanIgdSirsServer) Init() {
	// Inisialisasi service dan controller
	laporanIgdSirsService := NewLaporanIgdSirsService(s.db)
	laporanIgdSirsController := NewLaporanIgdSirsController(laporanIgdSirsService)

	// Setup routing
	laporanIgdSirsRouter := s.router.Group(s.version + "/erm/laporan-igd-sirs")
	{
		// Endpoint untuk laporan RL 3.3 lengkap
		laporanIgdSirsRouter.GET("/rl33", laporanIgdSirsController.GetLaporanRL33)

		// Endpoint untuk ringkasan laporan RL 3.3
		laporanIgdSirsRouter.GET("/rl33/summary", laporanIgdSirsController.GetLaporanRL33Summary)
	}
}

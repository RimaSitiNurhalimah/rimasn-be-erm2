package laporanranapsirs

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanRanapSirsServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanRanapSirsServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanRanapSirsServer {
	return &LaporanRanapSirsServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanRanapSirsServer) Init() {
	// Inisialisasi service dan controller
	laporanRanapSirsService := NewLaporanRanapSirsService(s.db)
	laporanRanapSirsController := NewLaporanRanapSirsController(laporanRanapSirsService)

	// Setup routing
	laporanRanapSirsRouter := s.router.Group(s.version + "/erm/laporan-ranap-sirs")
	{
		// Endpoint untuk laporan RL 3.2 lengkap
		laporanRanapSirsRouter.GET("/rl32", laporanRanapSirsController.GetLaporanRL32)

		// Endpoint untuk ringkasan laporan RL 3.2
		laporanRanapSirsRouter.GET("/rl32/summary", laporanRanapSirsController.GetLaporanRL32Summary)

	}
}

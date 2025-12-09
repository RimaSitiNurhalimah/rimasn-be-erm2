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
	laporanRanapSirsService := NewLaporanRanapSirsService(s.db)
	laporanRanapSirsController := NewLaporanRanapSirsController(laporanRanapSirsService)

	laporanRanapSirsRouter := s.router.Group(s.version + "/erm/laporan-ranap-sirs")
	{
		laporanRanapSirsRouter.GET("/rl32", laporanRanapSirsController.GetLaporanRL32)

		laporanRanapSirsRouter.GET("/rl32/summary", laporanRanapSirsController.GetLaporanRL32Summary)

	}
}

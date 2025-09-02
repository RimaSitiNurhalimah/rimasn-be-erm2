package laporanruangan

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type laporanRuanganServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanRuanganServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *laporanRuanganServer {
	return &laporanRuanganServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *laporanRuanganServer) Init() {
	laporanService := NewLaporanRuanganService(s.db)
	laporanController := NewLaporanRuanganController(laporanService)

	laporanRouter := s.router.Group(s.version + "/erm/laporan-ruangan")
	{
		laporanRouter.GET("/getlist", laporanController.GetLaporanRuangan)
	}
}

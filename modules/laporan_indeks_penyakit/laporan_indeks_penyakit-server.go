package laporanindekspenyakit

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanIndeksPenyakitServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanIndeksPenyakitServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanIndeksPenyakitServer {
	return &LaporanIndeksPenyakitServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanIndeksPenyakitServer) Init() {

	laporanService := NewLaporanIndeksPenyakitService(s.db)
	laporanController := NewLaporanIndeksPenyakitController(laporanService)

	laporanRouter := s.router.Group(s.version + "/erm/laporan-indeks-penyakit")
	{
		laporanRouter.GET("/getlist", laporanController.GetLaporanIndeksPenyakit)
	}
}


// test
package laporanindekspenyakit

import (
	"be-erm/helper"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanIndeksPenyakitServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
	config  *helper.Config
}

func NewLaporanIndeksPenyakitServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, config *helper.Config) *LaporanIndeksPenyakitServer {
	return &LaporanIndeksPenyakitServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
		config:  config,
	}
}

func (s *LaporanIndeksPenyakitServer) Init() {
	laporanService := NewLaporanIndeksPenyakitService(s.db, s.config)
	laporanController := NewLaporanIndeksPenyakitController(laporanService)

	laporanRouter := s.router.Group(s.version + "/erm/laporan-indeks-penyakit")
	{
		laporanRouter.GET("/getlist", laporanController.GetLaporanIndeksPenyakit)
		laporanRouter.GET("/get-all", laporanController.GetAllLaporanIndeksPenyakit)
	}
}

package laporanrl37

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type laporanRL37Server struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
	service LaporanRL37Service
	ctrl    *LaporanRL37ControllerImpl
}

func NewLaporanRL37Server(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *laporanRL37Server {
	return &laporanRL37Server{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *laporanRL37Server) Init() {
	s.service = NewLaporanRL37Service()
	s.ctrl = NewLaporanRL37Controller(s.service)

	rl37 := s.router.Group(s.version + "/erm/laporan-bayi")
	{
		rl37.GET("/rl37", s.ctrl.GetLaporanRL37)
	}
}

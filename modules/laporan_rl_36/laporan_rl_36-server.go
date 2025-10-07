package laporanrl36

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type laporanRL36Server struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	service LaporanRL36Service
	ctrl    *LaporanRL36ControllerImpl
	version string
}

func NewLaporanRL36Server(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) LaporanRL36Server {
	return &laporanRL36Server{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *laporanRL36Server) Init() {
	s.service = NewLaporanRL36Service()
	s.ctrl = NewLaporanRL36Controller(s.service)

	rl36Router := s.router.Group(s.version + "/erm/laporan-kebidanan")
	{
		rl36Router.GET("/rl36", s.ctrl.GetLaporanRL36)
	}
}

package laporantindakankhusus

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanTindakanKhususServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanTindakanKhususServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanTindakanKhususServer {
	return &LaporanTindakanKhususServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanTindakanKhususServer) Init() {
	laporanTindakanKhususService := NewLaporanTindakanKhususService(s.db)
	laporanTindakanKhususController := NewLaporanTindakanKhususController(laporanTindakanKhususService)

	laporanTindakanKhususRouter := s.router.Group(s.version + "/erm/laporan-pelayanan-khusus")
	{
		laporanTindakanKhususRouter.GET("/rl314", laporanTindakanKhususController.GetLaporanTindakanKhusus)
		laporanTindakanKhususRouter.GET("/summary", laporanTindakanKhususController.GetLaporanTindakanKhususSummary)
	}
}

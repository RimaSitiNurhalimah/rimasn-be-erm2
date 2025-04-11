package laporankemenkes

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	return nil
}

type LaporanKemenkesServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanKemenkesServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanKemenkesServer {
	return &LaporanKemenkesServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanKemenkesServer) Init() {
	sqlDB, err := s.db.DB()
	if err != nil {
		log.Fatal("Cannot get sql.DB instance:", err)
	}

	laporanService := NewService(sqlDB)
	laporanController := NewController(laporanService)

	laporanRouter := s.router.Group(s.version + "/laporan-kemenkes")
	{
		laporanRouter.POST("get", laporanController.GetLaporanKemenkes)
	}
}

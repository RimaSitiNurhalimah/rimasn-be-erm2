package laporanindekspenyakit

import (
	"be-erm/helper"
	"log"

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
	envConfig, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config from file:", err)
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := helper.LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	laporanService := NewLaporanIndeksPenyakitService(s.db, &configEnv)
	laporanController := NewLaporanIndeksPenyakitController(laporanService)

	laporanRouter := s.router.Group(s.version + "/erm/laporan-indeks-penyakit")
	{
		laporanRouter.GET("/getlist", laporanController.GetLaporanIndeksPenyakit)
	}
}

package laporan_kematian_penyakit

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LaporanKematianPenyakitServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewLaporanKematianPenyakitServer(router *gin.RouterGroup, db *gorm.DB) *LaporanKematianPenyakitServer {
	return &LaporanKematianPenyakitServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *LaporanKematianPenyakitServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Auto migrate jika diperlukan
	if configEnv.IsMigrate == "Y" {
		// Tidak ada model yang perlu di-migrate karena menggunakan tabel yang sudah ada
		log.Printf("Laporan kematian penyakit menggunakan tabel yang sudah ada")
	}

	laporanKematianPenyakitService := NewLaporanKematianPenyakitService(s.db)
	laporanKematianPenyakitController := NewLaporanKematianPenyakitController(laporanKematianPenyakitService)

	laporanKematianPenyakitRouter := s.router.Group(s.version + "/erm/laporan-kematian-penyakit")
	{
		laporanKematianPenyakitRouter.GET("/10-besar", laporanKematianPenyakitController.GetLaporanKematianPenyakit)
	}
}

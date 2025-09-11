package laporan_icd_10

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LaporanIcd10Server struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewLaporanIcd10Server(router *gin.RouterGroup, db *gorm.DB) *LaporanIcd10Server {
	return &LaporanIcd10Server{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *LaporanIcd10Server) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Auto migrate jika diperlukan
	if configEnv.IsMigrate == "Y" {
		// Tidak ada model yang perlu di-migrate karena menggunakan tabel yang sudah ada
		log.Printf("Laporan ICD-10 menggunakan tabel yang sudah ada")
	}

	laporanIcd10Service := NewLaporanIcd10Service(s.db)
	laporanIcd10Controller := NewLaporanIcd10Controller(laporanIcd10Service)

	laporanIcd10Router := s.router.Group(s.version + "/erm/laporan-icd-10")
	{
		laporanIcd10Router.GET("/getlist", laporanIcd10Controller.GetLaporanIcd10)
	}
}

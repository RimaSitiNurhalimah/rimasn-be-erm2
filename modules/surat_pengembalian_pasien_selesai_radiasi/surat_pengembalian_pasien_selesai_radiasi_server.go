package SuratPengembalianPasienSelesaiRadiasi

import (
    "be-erm/helper"
    "log"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type SuratPengembalianPasienSelesaiRadiasiServer struct {
    router  *gin.RouterGroup
    db      *gorm.DB
    version string
}

func NewSuratPengembalianPasienSelesaiRadiasiServer(router *gin.RouterGroup, db *gorm.DB) *SuratPengembalianPasienSelesaiRadiasiServer {
    return &SuratPengembalianPasienSelesaiRadiasiServer{
        router:  router,
        db:      db,
        version: "/v1.0",
    }
}

func (s *SuratPengembalianPasienSelesaiRadiasiServer) Init() {
    configEnv, err := helper.LoadConfig(".")
    if err != nil {
        log.Fatal("Cannot load config:", err)
    }

    if configEnv.IsMigrate == "Y" {
        if err := s.db.AutoMigrate(&SuratPengembalianPasienSelesaiRadiasi{}); err != nil {
            log.Printf("Failed to auto migrate SuratPengembalianPasienSelesaiRadiasi: %v", err)
        }
    }

    // inisialisasi service dan controller
    suratService := NewSuratPengembalianPasienSelesaiRadiasiService(s.db)
    suratController := NewSuratPengembalianPasienSelesaiRadiasiController(suratService)

    // definisi route
    suratRouter := s.router.Group(s.version + "/surat-pengembalian-pasien-selesai-radiasi")
    suratRouter.POST("/create", suratController.Create)
    suratRouter.PUT("/update", suratController.Update)
    suratRouter.DELETE("/delete/:id", suratController.Delete)
    suratRouter.GET("/get-by-id/:id", suratController.GetByID)
    suratRouter.GET("/get-list", suratController.GetList)
}
package pasienrawatinap

import (
    "be-erm/helper"
    "log"

    "github.com/gin-gonic/gin"
    "github.com/nats-io/nats.go"
    "gorm.io/gorm"
    "be-erm/modules/tindakan" // Import the tindakan module
)

type PasienRawatInapServer struct {
    router  *gin.RouterGroup
    db      *gorm.DB
    nc      *nats.Conn
    version string
}

func NewPasienRawatInapServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRawatInapServer {
    return &PasienRawatInapServer{
        router:  router,
        db:      db,
        nc:      nc,
        version: "/v1.0",
    }
}

func (s *PasienRawatInapServer) Init() {
    configEnv, err := helper.LoadConfig(".")
    if err != nil {
        log.Fatal("Cannot load config:", err)
    }
    if configEnv.IsMigrate == "Y" {
        err := s.db.AutoMigrate(&PasienRawatInap{})
        if err != nil {
            log.Printf("Failed to auto migrate PasienRawatInap: %v", err)
        }
    }
    
    tindakanService := tindakan.NewTindakanService(s.db, s.nc)
    
    pasienRawatInapService := NewPasienRawatInapService(s.db, s.nc)
    pasienRawatInapController := NewPasienRawatInapController(pasienRawatInapService, tindakanService)

    pasienRawatInapRouter := s.router.Group(s.version + "/pasien-rawat-inap")
    {
        pasienRawatInapRouter.GET("/getlist", pasienRawatInapController.GetList)
        pasienRawatInapRouter.PUT("/update/status/:no_registrasi", pasienRawatInapController.UpdateStatus)
        pasienRawatInapRouter.GET("/getlist/selesai-layanan", pasienRawatInapController.GetListSelesaiLayanan)
        pasienRawatInapRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRawatInapController.GetByNoRegistrasi)
    }
}

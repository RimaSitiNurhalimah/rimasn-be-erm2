package permintaanpemeriksaanradiologi

import (
    "be-erm/helper"
    "log"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type PermintaanPemeriksaanRadiologiServer struct {
    router  *gin.RouterGroup
    db      *gorm.DB
    version string
}

func NewPermintaanPemeriksaanRadiologiServer(router *gin.RouterGroup, db *gorm.DB) *PermintaanPemeriksaanRadiologiServer {
    return &PermintaanPemeriksaanRadiologiServer{
        router:  router,
        db:      db,
        version: "/v1.0",
    }
}

func (s *PermintaanPemeriksaanRadiologiServer) Init() {
    configEnv, err := helper.LoadConfig(".")
    if err != nil {
        log.Fatal("Cannot load config:", err)
    }

    if configEnv.IsMigrate == "Y" {
        if err := s.db.AutoMigrate(&PermintaanPemeriksaanRadiologi{}); err != nil {
            log.Printf("Failed to auto migrate PermintaanPemeriksaanRadiologi: %v", err)
        }
    }

    // inisialisasi service dan controller
    radiologiService := NewPermintaanPemeriksaanRadiologiService(s.db)
    radiologiController := NewPermintaanPemeriksaanRadiologiController(radiologiService)

    // definisi route
    radiologiRouter := s.router.Group(s.version + "/permintaan-pemeriksaan-radiologi")
    radiologiRouter.POST("/create", radiologiController.Create)
    radiologiRouter.PUT("/update", radiologiController.Update)
    radiologiRouter.DELETE("/delete/:id", radiologiController.Delete)
    radiologiRouter.GET("/get-by-id/:id", radiologiController.GetByID)
    radiologiRouter.GET("/get-list", radiologiController.GetList)
}

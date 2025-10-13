package permintaanpemeriksaanradiologimcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PermintaanPemeriksaanRadiologiMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPermintaanPemeriksaanRadiologiMCUServer(router *gin.RouterGroup, db *gorm.DB) *PermintaanPemeriksaanRadiologiMCUServer {
	return &PermintaanPemeriksaanRadiologiMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PermintaanPemeriksaanRadiologiMCUServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate kalau config mengizinkan
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PermintaanPemeriksaanRadiologiMCU{}); err != nil {
			log.Printf("Failed to auto migrate PermintaanPemeriksaanRadiologiMCU: %v", err)
		}
	}

	// init service & controller
	permintaanPemeriksaanRadiologiMCUService := NewPermintaanPemeriksaanRadiologiMCUService(s.db)
	permintaanPemeriksaanRadiologiMCUController := NewPermintaanPemeriksaanRadiologiMCUController(permintaanPemeriksaanRadiologiMCUService)

	// definisi route
	permintaanPemeriksaanRadiologiMCURouter := s.router.Group(s.version + "/permintaan-pemeriksaan-radiologi-mcu")
	{
		permintaanPemeriksaanRadiologiMCURouter.POST("/create", permintaanPemeriksaanRadiologiMCUController.Create)
		permintaanPemeriksaanRadiologiMCURouter.PUT("/update", permintaanPemeriksaanRadiologiMCUController.Update)
		permintaanPemeriksaanRadiologiMCURouter.DELETE("/delete/:id", permintaanPemeriksaanRadiologiMCUController.Delete)
		permintaanPemeriksaanRadiologiMCURouter.GET("/get-by-id/:id", permintaanPemeriksaanRadiologiMCUController.GetByID)
		permintaanPemeriksaanRadiologiMCURouter.GET("/get-list", permintaanPemeriksaanRadiologiMCUController.GetList)
	}
}

package PengkajianObgin

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianobginServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianobginServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianobginServer {
	return &PengkajianobginServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianobginServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate kalau config mengizinkan
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PengkajianObgin{}); err != nil {
			log.Printf("Failed to auto migrate PengkajianObgin: %v", err)
		}
	}

	// init service & controller
	pengkajianobginService := NewPengkajianObginService(s.db)
	pengkajianobginController := NewPengkajianObginController(pengkajianobginService)

	// definisi route
	pengkajianobginRouter := s.router.Group(s.version + "/pengkajian-obgin")
	{
		pengkajianobginRouter.POST("/create", pengkajianobginController.Create)
		pengkajianobginRouter.PUT("/update", pengkajianobginController.Update)
		pengkajianobginRouter.DELETE("/delete/:id", pengkajianobginController.Delete)
		pengkajianobginRouter.GET("/get-by-id/:id", pengkajianobginController.GetByID)
		pengkajianobginRouter.GET("/get-list", pengkajianobginController.GetList)
	}
}

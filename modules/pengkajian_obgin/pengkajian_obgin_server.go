package pengkajianobgin

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianObginServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianObginServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianObginServer {
	return &PengkajianObginServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianObginServer) Init() {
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
	pengkajianObginService := NewPengkajianObginService(s.db)
	pengkajianObginController := NewPengkajianObginController(pengkajianObginService)

	// definisi route
	pengkajianObginRouter := s.router.Group(s.version + "/pengkajian-obgin")
	{
		pengkajianObginRouter.POST("/create", pengkajianObginController.Create)
		pengkajianObginRouter.PUT("/update", pengkajianObginController.Update)
		pengkajianObginRouter.DELETE("/delete/:id", pengkajianObginController.Delete)
		pengkajianObginRouter.GET("/get-by-id/:id", pengkajianObginController.GetByID)
		pengkajianObginRouter.GET("/get-list", pengkajianObginController.GetList)
	}
}

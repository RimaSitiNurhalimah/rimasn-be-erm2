package asesmenkeperawataninstalasigawatdarurat

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenKeperawatanInstalasiGawatDaruratServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenKeperawatanInstalasiGawatDaruratServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenKeperawatanInstalasiGawatDaruratServer {
	return &AsesmenKeperawatanInstalasiGawatDaruratServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenKeperawatanInstalasiGawatDaruratServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Auto migrate entity
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&AsesmenKeperawatanInstalasiGawatDarurat{}); err != nil {
			log.Printf("Failed to auto migrate AsesmenKeperawatanInstalasiGawatDarurat: %v", err)
		}
	}

	// init service dan controller
	service := NewAsesmenKeperawatanInstalasiGawatDaruratService(s.db)
	controller := NewAsesmenKeperawatanInstalasiGawatDaruratController(service)

	// define API routes
	igdRouter := s.router.Group(s.version + "/asesmen-keperawatan-instalasi-gawat-darurat")
	{
		igdRouter.POST("/create", controller.Create)
		igdRouter.PUT("/update", controller.Update)
		igdRouter.DELETE("/delete/:id", controller.Delete)
		igdRouter.GET("/get-by-id/:id", controller.GetByID)
		igdRouter.GET("/get-list", controller.GetList)
	}
}

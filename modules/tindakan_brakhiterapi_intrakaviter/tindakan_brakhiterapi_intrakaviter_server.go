package tindakanbrakhiterapiintrakaviter

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TindakanBrakhiterapiIntrakaviterServer struct {
	router  *gin.RouterGroup
	db 		*gorm.DB
	version string
}

func NewTindakanBrakhiterapiIntrakaviterServer(router *gin.RouterGroup, db *gorm.DB) *TindakanBrakhiterapiIntrakaviterServer {
	return &TindakanBrakhiterapiIntrakaviterServer{
		router: router,
		db: 	db,
		version: "/v1.0",
	}
}

func (s *TindakanBrakhiterapiIntrakaviterServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&TindakanBrakhiterapiIntrakaviter{}); err != nil {
			log.Printf("Failed to auto migrate TindakanBrakhiterapiIntrakaviter: %v", err)
		}
	}

	// inisialisasi service dan controller
	tindakanService := NewTindakanBrakhiterapiIntrakaviterService(s.db)
	tindakanController := NewTindakanBrakhiterapiIntrakaviterController(tindakanService)

	// definisi route
	tindakanRouter := s.router.Group(s.version + "/tindakan-brakhiterapi-intrakaviter")
	tindakanRouter.POST("/create", tindakanController.Create)
	tindakanRouter.PUT("/update", tindakanController.Update)
	tindakanRouter.DELETE("/delete/:id", tindakanController.Delete)
	tindakanRouter.GET("/get-by-id/:id", tindakanController.GetByID)
	tindakanRouter.GET("/get-list", tindakanController.GetList)
}
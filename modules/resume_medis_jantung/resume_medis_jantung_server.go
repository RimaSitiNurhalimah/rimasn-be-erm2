package resumemedisjantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResumeMedisJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewResumeMedisJantungServer(router *gin.RouterGroup, db *gorm.DB) *ResumeMedisJantungServer {
	return &ResumeMedisJantungServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *ResumeMedisJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Auto migrate tabel ResumeMedisJantung
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&ResumeMedisJantung{}); err != nil {
			log.Printf("Failed to auto migrate ResumeMedisJantung: %v", err)
		}
	}

	service := NewResumeMedisJantungService(s.db)
	controller := NewResumeMedisJantungController(service)

	// Define API routes
	resumeRouter := s.router.Group(s.version + "/resume-medis-jantung")
	{
		resumeRouter.POST("/create", controller.Create)
		resumeRouter.PUT("/update", controller.Update)
		resumeRouter.DELETE("/delete/:id", controller.Delete)
		resumeRouter.GET("/get-by-id/:id", controller.GetByID)
		resumeRouter.GET("/get-list", controller.GetList)
	}
}

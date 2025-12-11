package pengkajiananak

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianAnakServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianAnakServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianAnakServer {
	return &PengkajianAnakServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianAnakServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianAnak{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pengkajianAnakService := NewPengkajianAnakService(s.db)
	pengkajianAnakController := NewPengkajianAnakController(pengkajianAnakService)

	pengkajianAnakRouter := s.router.Group(s.version + "/pengkajiananak")
	{
		pengkajianAnakRouter.POST("/create", pengkajianAnakController.Create)
		pengkajianAnakRouter.PUT("/update", pengkajianAnakController.Update)
		pengkajianAnakRouter.PUT("/update-status", pengkajianAnakController.UpdateStatus)
		pengkajianAnakRouter.DELETE("/delete/:id", pengkajianAnakController.Delete)
		pengkajianAnakRouter.GET("/getlist", pengkajianAnakController.GetList)
	}
}

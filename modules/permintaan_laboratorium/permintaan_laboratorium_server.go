package permintaanlaboratorium

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PermintaanLaboratoriumServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPermintaanLaboratoriumServer(router *gin.RouterGroup, db *gorm.DB) *PermintaanLaboratoriumServer {
	return &PermintaanLaboratoriumServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PermintaanLaboratoriumServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PermintaanLaboratorium{})
		if err != nil {
			log.Printf("Failed to auto migrate PermintaanLaboratorium: %v", err)
		}
	}

	service := NewPermintaanLaboratoriumService(s.db)
	controller := NewPermintaanLaboratoriumController(service)

	permintaanRouter := s.router.Group(s.version + "/permintaan-laboratorium")
	{
		permintaanRouter.POST("/create", controller.Create)
		permintaanRouter.PUT("/update", controller.Update)
		permintaanRouter.DELETE("/delete/:id", controller.Delete)
		permintaanRouter.GET("/get-by-id/:id", controller.GetByID)
		permintaanRouter.GET("/get-list", controller.GetList)
	}
}

package asesmenawaligd

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalIgdServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalIgdServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalIgdServer {
	return &AsesmenAwalIgdServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalIgdServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalIgd{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalIgd: %v", err)
		}
	}

	asesmenService := NewAsesmenAwalIgdService(s.db)
	asesmenController := NewAsesmenAwalIgdController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-igd")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/getlist", asesmenController.GetList)
	}
}

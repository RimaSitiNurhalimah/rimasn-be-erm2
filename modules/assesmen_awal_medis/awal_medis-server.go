package assesmenawalmedis

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalMedisServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalMedisServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalMedisServer {
	return &AsesmenAwalMedisServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalMedisServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalMedis{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalMedis: %v", err)
		}
	}

	asesmenService := NewAsesmenAwalMedisService(s.db)
	asesmenController := NewAsesmenAwalMedisController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-medis")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/getlist", asesmenController.GetList)
	}
}

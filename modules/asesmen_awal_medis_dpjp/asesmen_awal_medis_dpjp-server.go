package asesmenawalmedisdpjp

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalMedisDpjpServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalMedisDpjpServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalMedisDpjpServer {
	return &AsesmenAwalMedisDpjpServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalMedisDpjpServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalMedisDpjp{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalMedisDpjp: %v", err)
		}
	}

	asesmenService := NewAsesmenAwalMedisDpjpService(s.db)
	asesmenController := NewAsesmenAwalMedisDpjpController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-medis-dpjp")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/getlist", asesmenController.GetList)
		asesmenRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenController.GetListDpjp)
	}
}

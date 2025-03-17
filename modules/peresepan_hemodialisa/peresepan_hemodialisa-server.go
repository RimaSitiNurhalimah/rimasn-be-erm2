package peresepan_hemodialisa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PeresepanHemodialisaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPeresepanHemodialisaServer(router *gin.RouterGroup, db *gorm.DB) *PeresepanHemodialisaServer {
	return &PeresepanHemodialisaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PeresepanHemodialisaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PeresepanHemodialisa{})
		if err != nil {
			log.Printf("Failed to auto migrate PeresepanHemodialisa: %v", err)
		}
	}

	peresepanHdService := NewPeresepanHemodialisaService(s.db)
	peresepanHdController := NewPeresepanHemodialisaController(peresepanHdService)

	peresepanHdRouter := s.router.Group(s.version + "/peresepan-hd")
	{
		peresepanHdRouter.POST("/create", peresepanHdController.Create)
		peresepanHdRouter.PUT("/update", peresepanHdController.Update)
		peresepanHdRouter.DELETE("/delete/:id", peresepanHdController.Delete)
		peresepanHdRouter.GET("/getlist", peresepanHdController.GetList)
		peresepanHdRouter.GET("/get-by-no-registrasi/:noRegistrasi", peresepanHdController.GetByNoRegistrasi)
	}
}

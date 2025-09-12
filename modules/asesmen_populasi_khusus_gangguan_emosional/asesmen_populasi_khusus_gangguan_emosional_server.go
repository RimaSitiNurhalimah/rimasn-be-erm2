package asesmenpopulasikhususgangguanemosional

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenPopulasiKhususGangguanEmosionalServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenPopulasiKhususGangguanEmosionalServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenPopulasiKhususGangguanEmosionalServer {
	return &AsesmenPopulasiKhususGangguanEmosionalServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenPopulasiKhususGangguanEmosionalServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenPopulasiKhususGangguanEmosional{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenPopulasiKhususGangguanEmosional: %v", err)
		}
	}
	
	asesmenService := NewAsesmenPopulasiKhususGangguanEmosionalService(s.db)
	asesmenController := NewAsesmenPopulasiKhususGangguanEmosionalController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-populasi-khusus-gangguan-emosional")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/get-by-id/:id", asesmenController.GetByID)
		asesmenRouter.GET("/get-list", asesmenController.GetList)
	}
}
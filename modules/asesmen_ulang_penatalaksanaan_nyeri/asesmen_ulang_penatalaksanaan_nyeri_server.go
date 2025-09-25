package asesmenulangpenatalaksanaannyeri

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenUlangPenatalaksanaanNyeriServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenUlangPenatalaksanaanNyeriServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenUlangPenatalaksanaanNyeriServer {
	return &AsesmenUlangPenatalaksanaanNyeriServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenUlangPenatalaksanaanNyeriServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenUlangPenatalaksanaanNyeri{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenUlangPenatalaksanaannyeri: %v", err)
		}
	}

	// init service & controller
	service := NewAsesmenUlangPenatalaksanaanNyeriService(s.db)
	controller := NewAsesmenUlangPenatalaksanaanNyeriController(service)

	// setup routes
	asesmenRouter := s.router.Group(s.version + "/asesmen-ulang-penatalaksanaan-nyeri")
	{
		asesmenRouter.POST("/create", controller.Create)
		asesmenRouter.PUT("/update", controller.Update)
		asesmenRouter.DELETE("/delete/:id", controller.Delete)
		asesmenRouter.GET("/get-by-id/:id", controller.GetByID)
		asesmenRouter.GET("/get-list", controller.GetList)
	}
}

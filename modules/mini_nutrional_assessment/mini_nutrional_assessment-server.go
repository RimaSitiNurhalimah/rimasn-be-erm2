package mini_nutrional_assessment

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MiniNutritionalAssessmentServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewMiniNutritionalAssessmentServer(router *gin.RouterGroup, db *gorm.DB) *MiniNutritionalAssessmentServer {
	return &MiniNutritionalAssessmentServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *MiniNutritionalAssessmentServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&MiniNutritionalAssessment{})
		if err != nil {
			log.Printf("Failed to auto migrate MiniNutritionalAssessment: %v", err)
		}
	}

	miniNutritionalAssessmentService := NewMiniNutritionalAssessmentService(s.db)
	miniNutritionalAssessmentController := NewMiniNutritionalAssessmentController(miniNutritionalAssessmentService)

	miniNutritionalAssessmentRouter := s.router.Group(s.version + "/erm/mini-nutritional-assessment")
	{
		miniNutritionalAssessmentRouter.POST("/create", miniNutritionalAssessmentController.Create)
		miniNutritionalAssessmentRouter.PUT("/update", miniNutritionalAssessmentController.Update)
		miniNutritionalAssessmentRouter.DELETE("/delete/:id", miniNutritionalAssessmentController.Delete)
		miniNutritionalAssessmentRouter.GET("/getlist", miniNutritionalAssessmentController.GetList)
		miniNutritionalAssessmentRouter.GET("/get-by-id/:id", miniNutritionalAssessmentController.GetByID)
		miniNutritionalAssessmentRouter.GET("/get-by-no-rm/:no_rm", miniNutritionalAssessmentController.GetByNoRM)
		miniNutritionalAssessmentRouter.GET("/get-by-no-registrasi/:no_registrasi", miniNutritionalAssessmentController.GetByNoRegistrasi)
	}
}

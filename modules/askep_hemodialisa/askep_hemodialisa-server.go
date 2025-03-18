package askep_hemodialisa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AskepHdServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAskepHdServer(router *gin.RouterGroup, db *gorm.DB) *AskepHdServer {
	return &AskepHdServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AskepHdServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AskepHd{})
		if err != nil {
			log.Printf("Failed to auto migrate AskepHd: %v", err)
		}
	}

	askepHdService := NewAskepHdService(s.db)
	askepHdController := NewAskepHdController(askepHdService)

	askepHdRouter := s.router.Group(s.version + "/askep-hd")
	{
		askepHdRouter.POST("/create", askepHdController.Create)
		askepHdRouter.PUT("/update", askepHdController.Update)
		askepHdRouter.DELETE("/delete/:id", askepHdController.Delete)
		askepHdRouter.GET("/getlist", askepHdController.GetList)
		askepHdRouter.GET("/get-by-no-registrasi/:noRegistrasi", askepHdController.GetByNoRegistrasi)
	}
}

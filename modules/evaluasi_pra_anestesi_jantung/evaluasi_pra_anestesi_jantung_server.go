package EvaluasiPraAnestesiJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type EvaluasiPraAnestesiJantungServer interface {
	Init()
}

type evaluasiPraAnestesiJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewEvaluasiPraAnestesiJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) EvaluasiPraAnestesiJantungServer {
	return &evaluasiPraAnestesiJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *evaluasiPraAnestesiJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&EvaluasiPraAnestesiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate EvaluasiPraAnestesiJantung: %v", err)
		}
	}

	service := NewEvaluasiPraAnestesiJantungService(s.database, s.nc)
	controller := NewEvaluasiPraAnestesiJantungController(service)

	evaluasiPraAnestesiJantungRouter := s.apiRoutes.Group("/v1.0/erm/evaluasi-pra-anestesi-jantung")
	{
		evaluasiPraAnestesiJantungRouter.POST("/create", controller.Create)
		evaluasiPraAnestesiJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		evaluasiPraAnestesiJantungRouter.GET("/get-list", controller.GetList)
		evaluasiPraAnestesiJantungRouter.PUT("/update", controller.Update)
		evaluasiPraAnestesiJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
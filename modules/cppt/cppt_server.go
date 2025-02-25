package cppt

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"

	"gorm.io/gorm"
)

type CpptServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCpptServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CpptServer {
	return &CpptServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CpptServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Cppt{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	cpptService := NewCpptService(s.db, s.nc)
	cpptController := NewCpptController(cpptService)

	cpptRouter := s.router.Group(s.version + "/cppt")
	{
		cpptRouter.GET("/get-list-all", cpptController.GetListAll)
		cpptRouter.GET("/get-list-by", cpptController.GetListBy)
		cpptRouter.POST("/create", cpptController.Create)
		cpptRouter.PUT("/update", cpptController.Update)
		cpptRouter.PUT("/update-evaluasi", cpptController.UpdateEvaluasi)
		cpptRouter.DELETE("/deletebyid/:id_cppt", cpptController.Delete)
		cpptRouter.PUT("/sendtormbyid", cpptController.SendToRmById)
		cpptRouter.GET("/riwayat-cppt/:no_registrasi/:no_rm", cpptController.RiwayatCppt)
	}
}

package verifikasiclaimbpjs

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type VerifikasiClaimBPJSServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewVerifikasiClaimBPJSServer(router *gin.RouterGroup, db *gorm.DB) *VerifikasiClaimBPJSServer {
	return &VerifikasiClaimBPJSServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *VerifikasiClaimBPJSServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&VerifikasiClaimBPJS{})
		if err != nil {
			log.Printf("Failed to auto migrate VerifikasiClaimBPJS: %v", err)
		}
	}

	verifikasiClaimBPJSService := NewVerifikasiClaimBPJSService(s.db)
	verifikasiClaimBPJSController := NewVerifikasiClaimBPJSController(verifikasiClaimBPJSService)

	verifikasiClaimBPJSRouter := s.router.Group(s.version + "/verifikasi-claim-bpjs")
	{
		verifikasiClaimBPJSRouter.POST("/create", verifikasiClaimBPJSController.Create)
		verifikasiClaimBPJSRouter.PUT("/update", verifikasiClaimBPJSController.Update)
		verifikasiClaimBPJSRouter.DELETE("/delete/:id", verifikasiClaimBPJSController.Delete)
		verifikasiClaimBPJSRouter.GET("/getlist", verifikasiClaimBPJSController.GetList)
	}
}

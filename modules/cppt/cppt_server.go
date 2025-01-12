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
	cpptService := NewCpptService(s.db, s.nc)        // Menyediakan service yang diperlukan
	cpptController := NewCpptController(cpptService) // Menyediakan controller yang diperlukan

	// Menginisialisasi grup route untuk CPPT
	cpptRouter := s.router.Group(s.version + "/cppt")
	{
		cpptRouter.GET("/get-list-all", cpptController.GetListAll)       // Get list semua CPPT
		cpptRouter.GET("/get-list-by", cpptController.GetListBy)         // Get CPPT berdasarkan parameter
		cpptRouter.POST("/create", cpptController.Create)                // Create CPPT baru
		cpptRouter.PUT("/update", cpptController.Update)                 // Update CPPT
		cpptRouter.DELETE("/deletebyid/:id_cppt", cpptController.Delete) // Delete CPPT berdasarkan ID
		cpptRouter.PUT("/sendtormbyid", cpptController.SendToRmById)     // Send CPPT ke RM berdasarkan ID
	}
}

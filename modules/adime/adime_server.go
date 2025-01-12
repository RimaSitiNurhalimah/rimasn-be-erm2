package adime

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"

	"gorm.io/gorm"
)

type AdimeServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewAdimeServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *AdimeServer {
	return &AdimeServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *AdimeServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Adime{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	adimeService := NewAdimeService(s.db, s.nc)         // Menyediakan service yang diperlukan
	adimeController := NewAdimeController(adimeService) // Menyediakan controller yang diperlukan

	adimeRouter := s.router.Group(s.version + "/adime")
	{
		adimeRouter.GET("/get-list-all", adimeController.GetListAll)        // Get list semua CPPT
		adimeRouter.GET("/get-list-by", adimeController.GetListBy)          // Get CPPT berdasarkan parameter
		adimeRouter.POST("/create", adimeController.Create)                 // Create CPPT baru
		adimeRouter.PUT("/update", adimeController.Update)                  // Update CPPT
		adimeRouter.DELETE("/deletebyid/:id_adime", adimeController.Delete) // Delete CPPT berdasarkan ID
		adimeRouter.PUT("/sendtormbyid", adimeController.SendToRmById)      // Send CPPT ke RM berdasarkan ID
	}
}

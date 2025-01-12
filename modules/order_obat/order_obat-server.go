package orderobat

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderObatServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderObatServer {
	return &OrderObatServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderObatServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.database.AutoMigrate(&OrderObatNonRacikan{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}
	service2 := NewOrderObatService(s.database, s.nc)
	controller := NewAdmLayananController(service2)
	orderObat := s.apiRoutes.Group("/v1.0/orderobat/nonracikan")
	{
		orderObat.POST("/create", controller.Create)
		orderObat.GET("/getlist", controller.GetList)
		orderObat.POST("/send/:id", controller.Publish)
		orderObat.DELETE("/delete/:id", controller.Delete)
		orderObat.PUT("/update", controller.Update)
		orderObat.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)

	}
}

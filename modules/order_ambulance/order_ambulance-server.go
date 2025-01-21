package order_ambulance

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderAmbunceServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderAmbuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderAmbunceServer {
	return &OrderAmbunceServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderAmbunceServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&OrderAmbulance{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Order Ambunce: %v", err)
		}
	}
	service2 := NewOrderAmbulanceService(s.database, s.nc)
	controller := NewOrderAmbulanceController(service2)
	orderAmbunce := s.apiRoutes.Group("/v1.0/order-ambulance")
	{
		orderAmbunce.POST("/create-order", controller.CreateOrder)
		orderAmbunce.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderAmbunce.PUT("/update-order", controller.UpdateOrder)
		orderAmbunce.POST("/send-order/:nomor_order", controller.PublishOrder)
		orderAmbunce.DELETE("delete-order/:nomor_order",controller.DeleteOrder)
	}
}


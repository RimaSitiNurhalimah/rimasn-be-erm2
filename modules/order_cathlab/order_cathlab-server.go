package order_cathlab

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderCathlabServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderCathlabServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderCathlabServer {
	return &OrderCathlabServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderCathlabServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&OrderCathlab{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Order Cathlab: %v", err)
		}
	}
	service2 := NewOrderCathlabService(s.database, s.nc)
	controller := NewOrderCathlabController(service2)
	orderCathlab := s.apiRoutes.Group("/v1.0/order-cathlab")
	{
		orderCathlab.POST("/create-order", controller.CreateOrder)
		orderCathlab.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderCathlab.PUT("/update-order", controller.UpdateOrder)
		orderCathlab.POST("/send-order/:nomor_order", controller.PublishOrder)
		orderCathlab.DELETE("/delete-order/:nomor_order", controller.DeleteOrder)
	}
}

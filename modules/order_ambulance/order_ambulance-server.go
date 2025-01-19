package order_ambulance

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderAmbuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderAmbuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderAmbuServer {
	return &OrderAmbuServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderAmbuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&OrderAmbulance{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Order Ambu: %v", err)
		}
	}
	service2 := NewOrderAmbuService(s.database, s.nc)
	controller := NewOrderAmbuController(service2)
	orderAmbu := s.apiRoutes.Group("/v1.0/order-Ambu")
	{
		orderAmbu.POST("/create-order", controller.CreateOrder)
		orderAmbu.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderAmbu.PUT("/update-order", controller.UpdateOrder)
		orderAmbu.GET("/getlist-tindakan-by-no-order/:no_order", controller.GetListTindakanByNoOrder)
		orderAmbu.POST("/create-tindakan", controller.CreateTindakanAmbu)
		orderAmbu.DELETE("/delete-tindakan/:id_tindakan", controller.DeleteTindakan)
		orderAmbu.POST("/send-order/:nomor_order", controller.PublishOrder)
	}
}

package order_radiologi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderRadiologiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderRadiologiServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderRadiologiServer {
	return &OrderRadiologiServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderRadiologiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err_1 := s.database.AutoMigrate(&OrderRadiologi{})
		err_2 := s.database.AutoMigrate(&TindakanOrderRadiologi{})
		err_3 := s.database.AutoMigrate(&TindakanBersamaRadiologi{})
		if err_1 != nil || err_2 != nil || err_3 != nil {
			log.Printf("Failed to auto migrate Order Radiologi: %v", err)
		}
	}
	service2 := NewOrderRadiologiService(s.database, s.nc)
	controller := NewOrderRadiologiController(service2)
	orderRadiologi := s.apiRoutes.Group("/v1.0/order-radiologi")
	{
		orderRadiologi.POST("/create-order", controller.CreateOrder)
		orderRadiologi.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderRadiologi.PUT("/update-order", controller.UpdateOrder)
		orderRadiologi.GET("/getlist-order-radiologi-items-by-no-order/:no_order", controller.GetListOrderRadiologiItems)
		orderRadiologi.POST("/create-order-radiologi-items", controller.CreateOrderRadiologiItems)
		orderRadiologi.DELETE("/delete-order-radiologi-items/:id", controller.DeleteOrderRadiologiItems)
		orderRadiologi.POST("/send-order/:nomor_order", controller.PublishOrder)
		orderRadiologi.PUT("/buka-status-order/:nomor_order", controller.BukaStatusOrder)
		orderRadiologi.POST("/create-tindakan", controller.CreateTindakanOrderRadiologi)
		orderRadiologi.DELETE("/delete-tindakan/:id", controller.DeleteTindakanOrderRadiologi)
		orderRadiologi.GET("/get-list-tindakan/:nomor_order", controller.GetListTindakanOrderRadiologi)
		orderRadiologi.POST("/send-billing-radiologi/:nomor_order", controller.SendBillingRadiologi)
		orderRadiologi.DELETE("/delete-order/:nomor_order", controller.DeleteOrderRadiologi)
		orderRadiologi.POST("/create-tindakan-bersama", controller.CreateTindakanBersamaRadiologi)
		orderRadiologi.GET("/get-list-tindakan-bersama/:id_tindakan", controller.GetListTindakanBersamaRadiologi)
		orderRadiologi.DELETE("/delete-tindakan-bersama/:id", controller.DeleteTindakanBersamaRadiologi)
	}
}

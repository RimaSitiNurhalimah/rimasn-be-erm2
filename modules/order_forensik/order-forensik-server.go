package order_forensik_v01

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderForensikServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderForensikServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderForensikServer {
	return &OrderForensikServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderForensikServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	am := configEnv.AutoMigrate

	if am == "on" {
		err_1 := s.database.AutoMigrate(&OrderForensik{})
		err_2 := s.database.AutoMigrate(&OrderForensikItems{})
		err_3 := s.database.AutoMigrate(&TindakanOrderForensik{})
		if err_1 != nil || err_2 != nil || err_3 != nil {
			log.Printf("Failed to auto migrate Order Forensik: %v", err)
		}
	}

	service := NewOrderForensikService(s.database, s.nc)
	controller := NewOrderForensikController(service)

	orderForensik := s.apiRoutes.Group("/v1.0/erm/order-forensik")
	{
		orderForensik.POST("/create-order", controller.Create)
		orderForensik.POST("/create-order-forensik-items", controller.CreateOrderForensikItems)
		orderForensik.POST("/create-tindakan-forensik", controller.CreateTindakanForensik)

		orderForensik.GET("/getlist-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderForensik.GET("/getlist-order-items-forensik-by-nomor-order/:nomor_order", controller.GetListOrderForensikItems)
		orderForensik.POST("/send/:nomor_order", controller.Publish)
		orderForensik.DELETE("/delete-order-forensik-items/:id", controller.DeleteOrderForensikItems)
		orderForensik.PUT("/update-order", controller.Update)
		orderForensik.GET("/get-items-by-id/:id", controller.GetOrderForensikItemByID)
		orderForensik.DELETE("/delete-tindakan-forensik/:id", controller.DeleteTindakanForensik)
		orderForensik.GET("/get-list-tindakan-forensik/:nomor_order", controller.GetListTindakanForensik)
		orderForensik.POST("/send-billing-forensik/:nomor_order", controller.SendToForensik)
		orderForensik.DELETE("/delete-order/:nomor_order", controller.DeleteOrderForensik)
	}
}

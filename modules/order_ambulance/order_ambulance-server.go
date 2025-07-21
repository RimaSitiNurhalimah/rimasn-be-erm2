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

		// Auto migrate untuk OrderAmbulanceItem
		err_2 := s.database.AutoMigrate(&OrderAmbulanceItems{})
		if err_2 != nil {
			log.Printf("Failed to auto migrate Order Ambulance Item: %v", err)
		}

		// Auto migrate untuk PetugasMedisAmbulance
		err_3 := s.database.AutoMigrate(&PetugasMedisAmbulance{})
		if err_3 != nil {
			log.Printf("Failed to auto migrate Petugas Medis Ambulance: %v", err)
		}
	}
	service2 := NewOrderAmbulanceService(s.database, s.nc)
	controller := NewOrderAmbulanceController(service2)
	orderAmbunce := s.apiRoutes.Group("/v1.0/order-ambulance")
	{
		orderAmbunce.POST("/create-order", controller.CreateOrder)
		orderAmbunce.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderAmbunce.GET("/get-order-by-nomor-order/:nomor_order", controller.GetOrderByNomorOrder)
		orderAmbunce.PUT("/update-order", controller.UpdateOrder)
		orderAmbunce.POST("/send-order/:nomor_order", controller.PublishOrderWithItems)
		orderAmbunce.DELETE("delete-order/:nomor_order", controller.DeleteOrder)

		// Item routes
		orderAmbunce.POST("/create-item", controller.CreateOrderItem)
		orderAmbunce.GET("/getlist-item-by-nomor-order/:nomor_order", controller.GetListOrderItem)
		orderAmbunce.GET("/get-item-by-id/:id", controller.GetOrderItemByID)
		orderAmbunce.PUT("/update-item", controller.UpdateOrderItem)
		orderAmbunce.DELETE("/delete-item/:id", controller.DeleteOrderItem)

		// petugas ambulance
		orderAmbunce.POST("/create-petugas-medis-ambulance", controller.CreatePetugasAmbulance)
		orderAmbunce.GET("/getlist-petugas-medis-ambulance-by-nomor-order/:nomor_order", controller.GetListPetugasAmbulance)
		orderAmbunce.GET("/get-petugas-medis-ambulance-by-id/:id", controller.GetPetugasAmbulanceByID)
		orderAmbunce.PUT("/update-petugas-medis-ambulance", controller.UpdatePetugasAmbulance)
		orderAmbunce.DELETE("/delete-petugas-medis-ambulance/:id", controller.DeletePetugasAmbulance)
	}
}

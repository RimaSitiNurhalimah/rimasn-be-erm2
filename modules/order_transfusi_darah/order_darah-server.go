package billingdarah

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderTransfusiDarahServer interface {
	Init()
}

type orderTransfusiDarahServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderTransfusiDarahServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *orderTransfusiDarahServer {
	return &orderTransfusiDarahServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *orderTransfusiDarahServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err_1 := s.database.AutoMigrate(&OrderTransfusiDarah{})
		err_2 := s.database.AutoMigrate(&OrderJasaTransfusiDarah{})
		if err_1 != nil || err_2 != nil {
			log.Printf("Failed to auto migrate Order Transfusi Darah: %v", err)
		}
	}

	service := NewOrderTransfusiDarahService(s.database, s.nc)
	controller := NewOrderTransfusiDarahController(service)

	orderTransfusiDarah := s.apiRoutes.Group("/v1.0/erm/order-transfusi-darah")
	{
		orderTransfusiDarah.POST("/create-order-transfusi-darah", controller.CreateOrderTransfusiDarah)
		orderTransfusiDarah.POST("/create-order-transfusi-darah-billing", controller.CreateOrderTransfusiDarahBilling)
		orderTransfusiDarah.POST("/create-order-jasa-transfusi-darah-billing", controller.CreateOrderTransfusiDarahBillingJasa)
		orderTransfusiDarah.POST("/send-billing-transfusi-darah/:nomor_order", controller.SendBillingTransfusiDarah)
		orderTransfusiDarah.POST("/create-order-jasa-transfusi-darah", controller.CreateOrderJasaTransfusiDarah)
		orderTransfusiDarah.GET("/getlist-order-transfusi-darah-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderTransfusiDarah.GET("/getlist-order-jasa-transfusi-darah-by-nomor-order/:nomor_order", controller.GetListByNomorOrder)
		orderTransfusiDarah.DELETE("/delete-order-transfusi-darah-by-id/:id", controller.DeleteOrderTransfusiDarahById)
		orderTransfusiDarah.DELETE("/delete-order-transfusi-darah/:nomor_order", controller.DeleteOrderTransfusiDarah)
		orderTransfusiDarah.POST("/send-order-transfusi-darah/:nomor_order", controller.SendOrderTransfusiDarah)
		orderTransfusiDarah.GET("/getlist-order-transfusi-darah-jasa/:no_registrasi", controller.GetListOrderTransfusiDarahJasaStatus)
		orderTransfusiDarah.PUT("/update-order-jasa-transfusi-darah", controller.UpdateOrderJasaTransfusiDarah)
		orderTransfusiDarah.POST("/create-order-items-transfusi-darah", controller.CreateOrderItemsTransfusiDarah)
		orderTransfusiDarah.PUT("/update-order-items-transfusi-darah", controller.UpdateOrderItemsTransfusiDarah)
		orderTransfusiDarah.DELETE("/delete-order-items-transfusi-darah/:id", controller.DeleteOrderItemsTransfusiDarah)
		orderTransfusiDarah.GET("/get-order-items-transfusi-darah-by-nomor-order/:nomor_order", controller.GetOrderItemsTransfusiDarahByNomorOrder)
	}
}

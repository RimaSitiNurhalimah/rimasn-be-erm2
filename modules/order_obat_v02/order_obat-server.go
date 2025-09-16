package order_obat_v02

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatiServer interface {
	Init()
}

type orderObatServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderObatServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *orderObatServer {
	return &orderObatServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *orderObatServer) Init() {

	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&OrderObat{})
		err_2 := s.database.AutoMigrate(&OrderObatNonList{})
		err_3 := s.database.AutoMigrate(&OrderObatNonRacikan{})
		err_4 := s.database.AutoMigrate(&OrderObatRacikan{})
		err_5 := s.database.AutoMigrate(&TindakanLabRacikan{})
		if err_1 != nil || err_2 != nil || err_3 != nil || err_4 != nil || err_5 != nil {
			log.Printf("Failed to auto migrate Order Radiologi: %v", err)
		}
	}
	service2 := NewOrderObatService(s.database, s.nc)
	controller := NewOrderObatController(service2)
	orderRadiologi := s.apiRoutes.Group("/v1.0/order-obat")
	{
		orderRadiologi.POST("/create", controller.CreateOrderObat)
		orderRadiologi.POST("/create-order-obat-racikan", controller.CreateOrderObatRacikan)
		orderRadiologi.POST("/create-order-obat-non-racikan", controller.CreateOrderObatNonRacikan)
		orderRadiologi.POST("/create-order-obat-non-list", controller.CreateOrderObatNonList)
		orderRadiologi.POST("/create-tindakan-lab-racikan", controller.CreateTindakanLabRacikan)
		orderRadiologi.GET("/getlist-order-obat-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderRadiologi.GET("/getlist-non-racikan-by-nomor-resep/:nomor_resep", controller.GetListOrderObatNonRacikanByNoResep)
		orderRadiologi.GET("/getlist-non-list-by-nomor-resep/:nomor_resep", controller.GetListOrderObatNonListByNoResep)
		orderRadiologi.GET("/getlist-racikan-by-nomor-resep/:nomor_resep", controller.GetListOrderObatRacikanByNoResep)
		orderRadiologi.GET("/getlist-tindakan-lab-racikan-by-id-racikan/:id_racikan", controller.GetListOrderObatLabRacikanByIdTindakan)
		orderRadiologi.GET("/getlist-detail/:no_registrasi", controller.GetListDetail)
		orderRadiologi.GET("/getlist-by-booking/:kode_booking", controller.GetListByKodeBooking)
		orderRadiologi.GET("/getlist-resep-racikan-favorite/:kd_petugas_medis", controller.GetListResepRacikanFavorite)
		orderRadiologi.DELETE("/delete-tindakan-lab-racikan-by-id-lab-racikan/:id_lab_racikan", controller.DeleteTindakan)
		orderRadiologi.DELETE("/delete-order-racikan-by-id-racikan/:id_racikan", controller.DeleteRacikan)
		orderRadiologi.DELETE("/delete-order-obat/:nomor_resep", controller.DeleteOrderObat)
		orderRadiologi.DELETE("/delete-order-non-list-by-id-non-list/:id_non_list", controller.DeleteNonList)
		orderRadiologi.DELETE("/delete-order-non-racikan-by-id-non-racikan/:id_non_racikan", controller.DeleteNonRacikan)
		orderRadiologi.PUT("/update-racikan-by-id-racikan", controller.UpdateRacikan)
		orderRadiologi.PUT("/update-non-racikan-by-id-non-racikan", controller.UpdateNonRacikan)
		orderRadiologi.PUT("/update-non-list-by-id-non-list", controller.UpdateNonList)
		orderRadiologi.POST("/send-order-obat-by-nomor-resep/:nomor_resep", controller.PublishOrderObat)
		orderRadiologi.POST("/send-order-obat-billing-by-nomor-resep/:nomor_resep", controller.PublishOrderObatBilling)
	}
}

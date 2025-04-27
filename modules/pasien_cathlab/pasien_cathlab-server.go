package pasien_cathlab

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienCathlabServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewPasienCathlabServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *PasienCathlabServer {
	return &PasienCathlabServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *PasienCathlabServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&PasienCathlab{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Pasien Cathlab: %v", err)
		}
	}
	service2 := NewPasienCathlabService(s.database, s.nc)
	controller := NewPasienCathlabController(service2)
	orderRadiologi := s.apiRoutes.Group("/v1.0/pasien-cathlab")
	{
		orderRadiologi.GET("/get-by-no-registrasi/:no_peserta_bpjs", controller.GetByNoRegistrasi)
		orderRadiologi.GET("/getlist-pasien-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderRadiologi.DELETE("/delete-order/:nomor_order", controller.DeleteOrder)
		orderRadiologi.GET("/getlist", controller.GetList)
		orderRadiologi.PUT("/update-cathlab", controller.UpdateCathlab)
		orderRadiologi.PUT("/update-dokter-operator", controller.UpdateDokterOperator)
		orderRadiologi.PUT("/update-anestesi", controller.UpdateAnestesi)
		orderRadiologi.PUT("/update-selesai/:nomor_order", controller.UpdateSelesai)
		orderRadiologi.POST("/get-range", controller.GetRange)
		orderRadiologi.GET("/get-cathlab-by-tahun-bulan/:tahun/:bulan", controller.GetOperasiByTahunBulan)
		orderRadiologi.GET("/get-cathlab-by-tanggal/:tanggal", controller.GetOperasiByTanggal)
		orderRadiologi.GET("/get-by-nomor-order/:nomor_order", controller.GetByNomorOrder)
	}
}

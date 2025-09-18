package pasien_operasi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienOperasiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewPasienOperasiServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *PasienOperasiServer {
	return &PasienOperasiServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *PasienOperasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&PasienOperasi{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Pasien Operasi: %v", err)
		}
	}
	service2 := NewPasienOperasiService(s.database, s.nc)
	controller := NewPasienOperasiController(service2)
	orderRadiologi := s.apiRoutes.Group("/v1.0/pasien-operasi")
	{
		orderRadiologi.GET("/get-by-no-registrasi/:no_peserta_bpjs", controller.GetByNoRegistrasi)
		orderRadiologi.GET("/getlist-pasien-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderRadiologi.DELETE("/delete-order/:nomor_order", controller.DeleteOrder)
		orderRadiologi.GET("/getlist", controller.GetList)
		orderRadiologi.PUT("/update-operasi", controller.UpdateOperasi)
		orderRadiologi.PUT("/update-dokter-operator", controller.UpdateDokterOperatorByNumber)
		orderRadiologi.PUT("/update-anestesi", controller.UpdateAnestesi)
		orderRadiologi.PUT("/update-selesai/:nomor_order", controller.UpdateSelesai)
		orderRadiologi.POST("/get-range", controller.GetRange)
		orderRadiologi.GET("/get-operasi-by-tahun-bulan/:tahun/:bulan", controller.GetOperasiByTahunBulan)
		orderRadiologi.GET("/get-operasi-by-tanggal/:tanggal", controller.GetOperasiByTanggal)
		orderRadiologi.GET("/get-by-nomor-order/:nomor_order", controller.GetByNomorOrder)
		orderRadiologi.POST("/send-instruksi-post-operasi", controller.SendIntruksiPostOperasi)
		orderRadiologi.PUT("/update-dokter-operator-dua", controller.UpdateDokterOperatorDua)
		orderRadiologi.PUT("/update-dokter-operator-tiga", controller.UpdateDokterOperatorTiga)
		orderRadiologi.PUT("/update-dokter-operator-empat", controller.UpdateDokterOperatorEmpat)
		orderRadiologi.PUT("/update-dokter-operator-lima", controller.UpdateDokterOperatorLima)
		orderRadiologi.PUT("/update-dokter-operator-by-number", controller.UpdateDokterOperatorByNumber)
		orderRadiologi.GET("/laporan-tahunan/:tahun", controller.GenerateLaporanTahunan)
		orderRadiologi.GET("/laporan", controller.GenerateLaporanRL36)
	}
}

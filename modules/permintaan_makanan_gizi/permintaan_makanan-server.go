package permintaan_makanan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PermintaanMakananServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPermintaanMakananServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PermintaanMakananServer {
	return &PermintaanMakananServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PermintaanMakananServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PermintaanMakanan{}, &PasienPermintaanGizi{})
		if err != nil {
			log.Printf("Failed to auto migrate PermintaanMakanan and PasienPermintaanGizi: %v", err)
		}
	}

	permintaanMakananService := NewPermintaanMakananService(s.db, s.nc)
	permintaanMakananController := NewPermintaanMakananController(permintaanMakananService)

	permintaanMakananRouter := s.router.Group(s.version + "/erm/permintaan-makanan-gizi")
	{
		permintaanMakananRouter.POST("/create", permintaanMakananController.Create)
		permintaanMakananRouter.PUT("/update", permintaanMakananController.Update)
		permintaanMakananRouter.DELETE("/delete/:nomor_order", permintaanMakananController.Delete)
		permintaanMakananRouter.GET("/getlist", permintaanMakananController.GetList)
		permintaanMakananRouter.POST("/send-permintaan-makanan/:nomor_order", permintaanMakananController.PublishPermintaanMakanan)
		permintaanMakananRouter.PUT("/update-diterima-adm", permintaanMakananController.UpdateDiterimaAdm)
		permintaanMakananRouter.PUT("/update-selesai-adm", permintaanMakananController.UpdateSelesaiAdm)
		permintaanMakananRouter.PUT("/update-status-pengembalian", permintaanMakananController.UpdateStatusPengembalian)
		permintaanMakananRouter.GET("/get-by-nomor-order/:nomor_order", permintaanMakananController.GetByNomorOrder)
		permintaanMakananRouter.GET("/get-by-ruang-rawat/:ruang_rawat", permintaanMakananController.GetByRuangRawat)
	}

	pasienPermintaanGiziRouter := s.router.Group(s.version + "/erm/pasien-permintaan-gizi")
	{
		pasienPermintaanGiziRouter.POST("/create", permintaanMakananController.CreatePasien)
		pasienPermintaanGiziRouter.PUT("/update", permintaanMakananController.UpdatePasien)
		pasienPermintaanGiziRouter.DELETE("/delete/:id", permintaanMakananController.DeletePasien)
		pasienPermintaanGiziRouter.GET("/getlist", permintaanMakananController.GetListPasien)
		pasienPermintaanGiziRouter.GET("/get-by-id/:id", permintaanMakananController.GetPasienByID)
		pasienPermintaanGiziRouter.PUT("/update-ceklis-adm", permintaanMakananController.UpdateCeklisAdm)
		pasienPermintaanGiziRouter.PUT("/update-ceklis-alat-makan-gizi", permintaanMakananController.UpdateCeklisAlatMakanGizi)
		pasienPermintaanGiziRouter.GET("/get-by-nomor-order/:nomor_order", permintaanMakananController.GetPasienByNomorOrder)
		pasienPermintaanGiziRouter.GET("/get-by-no-rm/:no_rm", permintaanMakananController.GetPasienByNoRM)
		pasienPermintaanGiziRouter.GET("/get-by-no-registrasi/:no_registrasi", permintaanMakananController.GetPasienByNoRegistrasi)
	}
}

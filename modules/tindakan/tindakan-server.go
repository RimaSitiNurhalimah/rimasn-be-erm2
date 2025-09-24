package tindakan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewTindakanServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *TindakanServer {
	return &TindakanServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *TindakanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Tindakan{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	tindakanService := NewTindakanService(s.db, s.nc)
	tindakanController := NewTindakanController(tindakanService)

	tindakanRouter := s.router.Group(s.version + "/tindakan")
	{
		tindakanRouter.GET("/get-list-all", tindakanController.GetAllTindakan)
		tindakanRouter.GET("/get-list-by", tindakanController.GetTindakanBy)
		tindakanRouter.GET("/get-list-by-tipe-petugas", tindakanController.GetTindakanByParameters)
		tindakanRouter.GET("/laporan", tindakanController.GetLaporanTindakan)
		tindakanRouter.POST("/create", tindakanController.CreateTindakan)
		tindakanRouter.POST("/create-asuhan-keperawatan", tindakanController.CreateTindakanAsuhanKeperawatan)
		tindakanRouter.POST("/create-tindakan-bersama", tindakanController.CreateTindakanBersama)
		tindakanRouter.DELETE("/delete-tindakan-bersama/:id", tindakanController.HapusTindakanBersama)
		tindakanRouter.GET("/get-list-by-id-tindakan-bersama/:id_tindakan", tindakanController.GetlistByIdTindakanBersama)
		tindakanRouter.PUT("/update", tindakanController.UpdateTindakan)
		tindakanRouter.DELETE("/deletebyid/:id_tindakan", tindakanController.DeleteTindakan)
		tindakanRouter.POST("/send-to-kasir/:no_registrasi", tindakanController.SendToKasir)
		tindakanRouter.POST("/send-to-adm", tindakanController.SendByNoReg)
		tindakanRouter.GET("/cek-tindakan-double/:no_registrasi", tindakanController.CekTindakanDouble)
		tindakanRouter.GET("/duplikat", tindakanController.GetTindakanDuplikat)
		tindakanRouter.DELETE("/duplikat", tindakanController.HapusTindakanDuplikat)
		tindakanRouter.GET("/cek-hari-ini/:no_registrasi/:kd_tindakan", tindakanController.CekTindakanHariIni)
	}
}

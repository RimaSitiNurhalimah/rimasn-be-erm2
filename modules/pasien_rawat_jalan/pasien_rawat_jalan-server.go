package pasien_rawat_jalan

import (
	"be-erm/helper"
	"be-erm/modules/tindakan"
	"log"

	"be-erm/modules/simrs_client"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatJalanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienRawatJalanServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRawatJalanServer {
	return &PasienRawatJalanServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienRawatJalanServer) Init() {
	envConfig, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config from file:", err)
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := helper.LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	simrsClient := simrs_client.NewClient(configEnv.SimrsBaseUrl, configEnv.Apig, configEnv.Token)

	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienRawatJalan{})
		if err != nil {
			log.Printf("Failed to auto migrate pasien rawat jalan: %v", err)
		}
	}

	pasienRawatJalanService := NewPasienRawatJalanService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienRawatJalanController := NewPasienRawatJalanController(pasienRawatJalanService, tindakanService)

	pasienRawatJalanRouter := s.router.Group(s.version + "/pasien-rawat-jalan")
	{
		pasienRawatJalanRouter.GET("/getlist", pasienRawatJalanController.GetList)
		pasienRawatJalanRouter.GET("/count", pasienRawatJalanController.GetCount)
		pasienRawatJalanRouter.GET("/getlist-all", pasienRawatJalanController.GetListKhususCasemix)
		pasienRawatJalanRouter.PUT("/update/status/:no_registrasi", pasienRawatJalanController.UpdateStatus)
		pasienRawatJalanRouter.PUT("/batch-update-selesai-layanan", pasienRawatJalanController.BatchUpdateStatus)
		pasienRawatJalanRouter.GET("/getlist/selesai-layanan", pasienRawatJalanController.GetListSelesaiLayanan)
		pasienRawatJalanRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRawatJalanController.GetByNoRegistrasi)
		pasienRawatJalanRouter.GET("/get-pasien-rawat-jalan", pasienRawatJalanController.GetByKodeBooking)
		pasienRawatJalanRouter.PUT("/update-status-spri/:no_sep", pasienRawatJalanController.UpdateStatusSpri)
		pasienRawatJalanRouter.PUT("/buka-layanan/:no_registrasi", pasienRawatJalanController.BukaLayanan)
		pasienRawatJalanRouter.PUT("/batal-layanan/:no_registrasi", pasienRawatJalanController.BatalLayanan)
		pasienRawatJalanRouter.PUT("/selesai-layanan/:no_registrasi", pasienRawatJalanController.SelesaiLayanan)
		pasienRawatJalanRouter.GET("/get-by-no-registrasi-all/:no_registrasi", pasienRawatJalanController.GetByNoRegistrasiALL)
		pasienRawatJalanRouter.GET("/get-by-no-referensi-all/:no_referensi", pasienRawatJalanController.GetByNoReferensiALL)
		pasienRawatJalanRouter.GET("/getlist/belum-selesai-layanan", pasienRawatJalanController.GetListBelumLengkap)
		pasienRawatJalanRouter.GET("/get-pasien-per-dpjp", pasienRawatJalanController.GetPasienPerDPJP)
	}

	pasienRawatJalan2Router := s.router.Group(s.version + "/pasien")
	{
		pasienRawatJalan2Router.PUT("/update-kirim-casemix/:no_registrasi", pasienRawatJalanController.UpdateKirimCasemix)
		pasienRawatJalan2Router.GET("/get-by-no-registrasi-all/:no_registrasi", pasienRawatJalanController.GetByNoRegistrasiALL)
		pasienRawatJalan2Router.GET("/get-by-no-referensi-all/:no_referensi", pasienRawatJalanController.GetByNoReferensiALL)
		pasienRawatJalan2Router.GET("/get-status/:no_registrasi", pasienRawatJalanController.GetStatusByNoReg)
		pasienRawatJalan2Router.PUT("/batal-kirim-casemix/:no_registrasi", pasienRawatJalanController.BatalKirimCasemix)
	}

	pasienRawatJalanAntrianRouter := s.router.Group(s.version + "/pasien-antrian")
	{
		pasienRawatJalanAntrianRouter.GET("/count-all", pasienRawatJalanController.GetAllPatientsCount)
	}

	pasienRawatJalan3Router := s.router.Group(s.version + "/pasien-all")
	{
		pasienRawatJalan3Router.GET("/get-by-no-registrasi/:no_registrasi", pasienRawatJalanController.GetByNoRegistrasiALL)
		pasienRawatJalan3Router.GET("/get-by-no-referensi/:no_referensi", pasienRawatJalanController.GetByNoReferensiALL)
	}

}

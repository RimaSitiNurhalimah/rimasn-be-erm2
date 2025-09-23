package pasienrehabilitasimedis

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienRehabilitasiMedisServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRehabilitasiMedisServer {
	return &PasienRehabilitasiMedisServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienRehabilitasiMedisServer) Init() {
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

	// Initialize SIMRS client
	simrsClient := simrs_client.NewClient(configEnv.SimrsBaseUrl, configEnv.Apig, configEnv.Token)

	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienRehabilitasiMedis{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienRehabilitasiMedis: %v", err)
		}
	}

	pasienRehabilitasiMedisService := NewPasienRehabilitasiMedisService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienRehabilitasiMedisController := NewPasienRehabilitasiMedisController(pasienRehabilitasiMedisService, tindakanService)

	pasienRehabilitasiMedisRouter := s.router.Group(s.version + "/pasien-rehabilitasi-medis")
	{
		pasienRehabilitasiMedisRouter.GET("/getlist", pasienRehabilitasiMedisController.GetList)
		pasienRehabilitasiMedisRouter.GET("/count", pasienRehabilitasiMedisController.GetCount)
		pasienRehabilitasiMedisRouter.PUT("/update/status/:no_registrasi", pasienRehabilitasiMedisController.UpdateStatus)
		pasienRehabilitasiMedisRouter.GET("/getlist/selesai-layanan", pasienRehabilitasiMedisController.GetListSelesaiLayanan)
		pasienRehabilitasiMedisRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRehabilitasiMedisController.GetByNoRegistrasi)
		pasienRehabilitasiMedisRouter.GET("/getlist-all", pasienRehabilitasiMedisController.GetListKhususCasemix)
		pasienRehabilitasiMedisRouter.PUT("/buka-layanan/:no_registrasi", pasienRehabilitasiMedisController.BukaLayanan)
		pasienRehabilitasiMedisRouter.PUT("/batal-layanan/:no_registrasi", pasienRehabilitasiMedisController.BatalLayanan)
		pasienRehabilitasiMedisRouter.PUT("/selesai-layanan/:no_registrasi", pasienRehabilitasiMedisController.SelesaiLayanan)
	}
}

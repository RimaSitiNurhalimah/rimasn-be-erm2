package pasienkemoterapi

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"log"

	"be-erm/modules/tindakan"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKemoterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienKemoterapiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienKemoterapiServer {
	return &PasienKemoterapiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienKemoterapiServer) Init() {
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
		err := s.db.AutoMigrate(&PasienKemoterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienKemoterapi: %v", err)
		}
	}

	pasienKemoterapiService := NewPasienKemoterapiService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienKemoterapiController := NewPasienKemoterapiController(pasienKemoterapiService, tindakanService)

	pasienKemoterapiRouter := s.router.Group(s.version + "/pasien-kemoterapi")
	{
		pasienKemoterapiRouter.GET("/getlist", pasienKemoterapiController.GetListKemoterapi)
		pasienKemoterapiRouter.GET("/count", pasienKemoterapiController.GetCount)
		pasienKemoterapiRouter.PUT("/update/status/:no_registrasi", pasienKemoterapiController.UpdateStatusKemoterapi)
		pasienKemoterapiRouter.GET("/getlist/selesai-layanan", pasienKemoterapiController.GetListSelesaiKemoterapi)
		pasienKemoterapiRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienKemoterapiController.GetByNoRegistrasiKemoterapi)
		pasienKemoterapiRouter.GET("/getlist-all", pasienKemoterapiController.GetListKhususCasemix)
		pasienKemoterapiRouter.PUT("/buka-layanan/:no_registrasi", pasienKemoterapiController.BukaLayanan)
		pasienKemoterapiRouter.PUT("/batal-layanan/:no_registrasi", pasienKemoterapiController.BatalLayanan)
		pasienKemoterapiRouter.PUT("/selesai-layanan/:no_registrasi", pasienKemoterapiController.SelesaiLayanan)
	}
}

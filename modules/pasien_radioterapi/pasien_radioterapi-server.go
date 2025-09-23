package pasienradioterapi

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadioterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienRadioterapiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRadioterapiServer {
	return &PasienRadioterapiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienRadioterapiServer) Init() {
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
		err := s.db.AutoMigrate(&PasienRadioterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienRadioterapi: %v", err)
		}
	}

	pasienRadioterapiService := NewPasienRadioterapiService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienRadioterapiController := NewPasienRadioterapiController(pasienRadioterapiService, tindakanService)

	pasienRadioterapiRouter := s.router.Group(s.version + "/pasien-radioterapi")
	{
		pasienRadioterapiRouter.GET("/getlist", pasienRadioterapiController.GetList)
		pasienRadioterapiRouter.GET("/count", pasienRadioterapiController.GetCount)
		pasienRadioterapiRouter.PUT("/update/status/:no_registrasi", pasienRadioterapiController.UpdateStatus)
		pasienRadioterapiRouter.GET("/getlist/selesai-layanan", pasienRadioterapiController.GetListSelesaiLayanan)
		pasienRadioterapiRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRadioterapiController.GetByNoRegistrasi)
		pasienRadioterapiRouter.GET("/getlist-all", pasienRadioterapiController.GetListKhususCasemix)
		pasienRadioterapiRouter.PUT("/buka-layanan/:no_registrasi", pasienRadioterapiController.BukaLayanan)
		pasienRadioterapiRouter.PUT("/batal-layanan/:no_registrasi", pasienRadioterapiController.BatalLayanan)
		pasienRadioterapiRouter.PUT("/selesai-layanan/:no_registrasi", pasienRadioterapiController.SelesaiLayanan)
	}
}

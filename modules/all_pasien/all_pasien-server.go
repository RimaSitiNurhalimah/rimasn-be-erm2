package allpasien

import (
	"be-erm/helper"
	"log"

	"be-erm/modules/simrs_client"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type AllPasienServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewAllPasienServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *AllPasienServer {
	return &AllPasienServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *AllPasienServer) Init() {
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
		err := s.db.AutoMigrate(&AllPasien{})
		if err != nil {
			log.Printf("Failed to auto migrate all pasien: %v", err)
		}
	}

	allPasienService := NewAllPasienService(s.db, s.nc, simrsClient)
	allPasienController := NewAllPasienController(allPasienService)

	allPasienRouter := s.router.Group(s.version + "/all-pasien")
	{
		allPasienRouter.GET("/getlist", allPasienController.GetList)
		allPasienRouter.GET("/getlist-selesai-layanan", allPasienController.GetListSelesaiLayanan)
		allPasienRouter.GET("/count", allPasienController.GetCount)
	}
}

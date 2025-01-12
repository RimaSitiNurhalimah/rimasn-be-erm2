package main

import (
	"be-erm/helper"
	"be-erm/modules"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

var nc *nats.Conn

func main() {
	os.Setenv("TZ", "Asia/Jakarta")

	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	db := helper.OpenDBResolverWithReplica(configEnv.DB, strings.Split(configEnv.DbCluster, ","), "erm")

	defer helper.CloseDB(db)

	servers := strings.Split(configEnv.NatsServers, ",")

	if configEnv.LogFile == "on" {
		helper.SetupLogOutput()
	}

	if configEnv.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	nc, err = nats.Connect(strings.Join(servers, ","),
		nats.Timeout(1000*time.Second),
		nats.ReconnectWait(100*time.Second),
		nats.MaxReconnects(100),
		nats.DisconnectHandler(func(nc *nats.Conn) {
			log.Println("Disconnected from NATS")
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Println("Reconnected to NATS")
		}),
	)
	if err != nil {
		log.Fatalf("Error connecting to NATS: %v", err)
	}
	defer nc.Close()

	// js, err := nc.JetStream()
	// if err != nil {
	// 	log.Fatalf("Error initializing JetStream: %v", err)
	// }

	// streams := []struct {
	// 	Name     string
	// 	Subjects []string
	// }{
	// 	{"admlayanan-rajal", []string{"adm-rawat-jalan"}},
	// 	{"admlayanan-rawatinap", []string{"adm-layanan-rawatinap"}},
	// 	{"pendaftaran-igd-triase", []string{"pendaftaran-igd-triase"}},
	// 	{"pendaftaran-igd-registrasi", []string{"pendaftaran-igd-registrasi"}},
	// 	{"pendaftaran-igd-pasien", []string{"pendaftaran-igd-pasien"}},
	// 	{"erm-radiologi", []string{"pendaftaran-radiologi"}},
	// 	{"erm-radioterapi", []string{"pendaftaran-radioterapi"}},
	// 	{"erm-kemoterapi", []string{"pendaftaran-kemoterapi"}},
	// 	{"erm-hemodialisa", []string{"pendaftaran-hemodialisa"}},
	// 	{"erm-rehabilitasi-medis", []string{"pendaftaran-rehabilitasi-medis"}},
	// 	{"erm-mcu", []string{"pendaftaran-mcu"}},
	// 	{"terima-order-obat-non-list", []string{"terima-order-obat-non-list"}},
	// 	{"erm-terima-order-obat-nonracikan", []string{"terima-order-obat-nonracikan"}},
	// 	{"erm-terima-order-obat-racikan", []string{"terima-order-obat-racikan"}},
	// 	{"erm-terima-order-lab", []string{"terima-order-lab"}},
	// 	{"erm-terima-order-radiologi", []string{"terima-order-radiologi"}},
	// 	{"erm-update-status-order-obat-nonracikan", []string{"update-status-order-obat-nonracikan"}},
	// 	{"erm-update-status-order-lab", []string{"update-status-order-lab"}},
	// 	{"erm-update-status-order-radiologi", []string{"update-status-order-radiologi"}},
	// 	{"erm-update-status-order-obat-non-list", []string{"update-status-order-obat-non-list"}},
	// 	{"erm-update-status-order-obat-racikan", []string{"update-status-order-racikan"}},
	// 	{"erm-perintah-publish", []string{"perintah-publish"}},
	// 	{"erm-kirim-tindakan", []string{"kirim-tindakan"}},
	// }

	// for _, stream := range streams {
	// 	_, err := js.AddStream(&nats.StreamConfig{
	// 		Name:      stream.Name,
	// 		Subjects:  stream.Subjects,
	// 		Storage:   nats.FileStorage,
	// 		Retention: nats.LimitsPolicy,
	// 		MaxMsgs:   -1,
	// 		MaxBytes:  -1,
	// 	})
	// 	if err != nil {
	// 		log.Printf("Error creating stream '%s': %v", stream.Name, err)
	// 	} else {
	// 		log.Printf("Stream '%s' created successfully", stream.Name)
	// 	}
	// }

	log.Println("Subscriber started, listening for messages...")

	mainServer := gin.New()
	mainServer.Use(gin.Recovery())

	config := cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "Accept", "Cache-Control", "X-Requested-With", "api_key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	mainServer.Use(cors.New(config))

	mainServer.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "APM API Service is running",
		})
	})

	// var wg sync.WaitGroup

	// m_nats := modules.NewModulesNats(configEnv)
	// wg.Add(1)
	// go func() {
	// 	defer wg.Done()
	// 	m_nats.Run(nc, db)
	// }()

	m := modules.NewModules(mainServer, db, nc, "v1.0")
	m.Init()
	// go func() {
	port := configEnv.Port
	log.Printf("Starting server on port %s", port)
	if err := mainServer.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	// }()

	// wg.Wait()

	log.Printf("Server is ready and listening.")
}

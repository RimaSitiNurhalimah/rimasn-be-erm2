package main

import (
	"be-erm/helper"
	"be-erm/modules"
	"log"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

var nc *nats.Conn

func main() {
	envConfig, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config from file:", err)
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := helper.LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl, envConfig.Apig, envConfig.Token)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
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

	m := modules.NewVersion(&configEnv, mainServer, nc)
	m.Run()
	port := configEnv.Port
	log.Printf("Starting server on port %s", port)
	if err := mainServer.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}

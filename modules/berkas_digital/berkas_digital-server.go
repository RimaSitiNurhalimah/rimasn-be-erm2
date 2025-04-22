package berkasdigital

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BerkasDigitalServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewBerkasDigitalServer(router *gin.RouterGroup, db *gorm.DB) *BerkasDigitalServer {
	return &BerkasDigitalServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *BerkasDigitalServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&BerkasDigital{})
		if err != nil {
			log.Printf("Failed to auto migrate BerkasDigital: %v", err)
		}
	}

	berkasDigitalController := NewBerkasDigitalController(s.db)

	berkasDigitalRouter := s.router.Group(s.version + "/berkas-digital")
	{
		berkasDigitalRouter.POST("/create", func(ctx *gin.Context) {
			result, err := berkasDigitalController.Create(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		berkasDigitalRouter.GET("/getlist", func(ctx *gin.Context) {
			result, err := berkasDigitalController.GetList(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		berkasDigitalRouter.GET("/get-by-no-rm/:no_rm", func(ctx *gin.Context) {
			result, err := berkasDigitalController.GetByNoRM(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		berkasDigitalRouter.GET("/get-by-no-registrasi/:no_registrasi", func(ctx *gin.Context) {
			result, err := berkasDigitalController.GetByNoRegistrasi(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		berkasDigitalRouter.PUT("/update", func(ctx *gin.Context) {
			result, err := berkasDigitalController.Update(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		berkasDigitalRouter.DELETE("/delete/:id", func(ctx *gin.Context) {
			err := berkasDigitalController.Delete(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, gin.H{"message": "Data berhasil dihapus"})
		})
	}
}

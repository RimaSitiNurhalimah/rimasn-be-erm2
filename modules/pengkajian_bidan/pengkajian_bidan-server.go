package pengkajianbidan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianBidanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianBidanServer(router *gin.RouterGroup, db *gorm.DB, version string) *PengkajianBidanServer {
	return &PengkajianBidanServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianBidanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianBidan{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pengkajianBidanController := NewPengkajianBidanController(s.db)

	pengkajianBidanRouter := s.router.Group(s.version + "/pengkajianbidan")
	{
		pengkajianBidanRouter.POST("/create", func(ctx *gin.Context) {
			result, err := pengkajianBidanController.Create(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})
	}
	pengkajianBidanRouter.GET("/getlist", func(ctx *gin.Context) {
		result, err := pengkajianBidanController.GetList(ctx)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, result)
	})

	pengkajianBidanRouter.GET("/get-by-id/:id", func(ctx *gin.Context) {
		result, err := pengkajianBidanController.GetById(ctx)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, result)
	})

	pengkajianBidanRouter.DELETE("/delete/:id", func(ctx *gin.Context) {
		err := pengkajianBidanController.Delete(ctx)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, gin.H{"message": "Data berhasil dihapus"})
	})
	pengkajianBidanRouter.PUT("/update", func(ctx *gin.Context) {
		result, err := pengkajianBidanController.Update(ctx)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, result)
	})

	pengkajianBidanRouter.PUT("/update-foto/:id", func(ctx *gin.Context) {
		result, err := pengkajianBidanController.UpdateFotoAnatomiTubuh(ctx)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, result)
	})
}

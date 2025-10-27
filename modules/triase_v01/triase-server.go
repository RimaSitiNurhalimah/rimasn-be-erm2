package triase_v01

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
	"be-erm/helper"
)

type TriaseServer interface {
	Init()
}

type triaseServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
	config    *helper.Config
}

func NewTriaseServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string, config *helper.Config) *triaseServer {

	return &triaseServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
		config:    config,
	}
}

func (s *triaseServer) Init() {

	triaseControl := NewTriaseController(s.database, s.nc, s.config)

	s.apiRoutes.GET("/"+s.version+"/triase/getall", func(ctx *gin.Context) {
		result := triaseControl.GetAll(ctx)
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.GET("/"+s.version+"/triase/getlist", func(ctx *gin.Context) {
		result := triaseControl.GetList(ctx)
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.GET("/"+s.version+"/triase/getbynomortriase/:nomor_triase", func(ctx *gin.Context) {
		result, err := triaseControl.GetByNomorTriase(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if result.NomorTriase == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data triase tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.POST("/"+s.version+"/triase/create", func(ctx *gin.Context) {
		result, err := triaseControl.Create(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.PUT("/"+s.version+"/triase/update/:nomor_triase", func(ctx *gin.Context) {
		result, err := triaseControl.Update(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.DELETE("/"+s.version+"/triase/deletebynomortriase/:nomor_triase", func(ctx *gin.Context) {
		err := triaseControl.Delete(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
	})

	s.apiRoutes.GET("/"+s.version+"/triase/getbynoregistrasi/:no_registrasi", func(ctx *gin.Context) {
		result, err := triaseControl.GetByNoRegistrasi(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if result.NomorTriase == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data triase tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

}

package tindakan_perawat_v01

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanPerawatServer interface {
	Init()
}

type tindakanPerawatServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewTindakanPerawatServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *tindakanPerawatServer {

	return &tindakanPerawatServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *tindakanPerawatServer) Init() {

	tindakanPerawatControl := NewTindakanPerawatController(s.database, s.nc)

	s.apiRoutes.GET("/"+s.version+"/tindakan-perawat/get-list", func(ctx *gin.Context) {
		result := tindakanPerawatControl.GetList(ctx)
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.GET("/"+s.version+"/tindakan-perawat/get-by-id/:id", func(ctx *gin.Context) {
		result, err := tindakanPerawatControl.GetByID(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if result.ID == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tindakan perawat tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.POST("/"+s.version+"/tindakan-perawat/create", func(ctx *gin.Context) {
		result, err := tindakanPerawatControl.Create(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.PUT("/"+s.version+"/tindakan-perawat/update/:id", func(ctx *gin.Context) {
		result, err := tindakanPerawatControl.Update(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.DELETE("/"+s.version+"/tindakan-perawat/delete/:id", func(ctx *gin.Context) {
		err := tindakanPerawatControl.Delete(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
	})

	s.apiRoutes.GET("/"+s.version+"/tindakan-perawat/get-by-no-registrasi/:no_registrasi", func(ctx *gin.Context) {
		result, err := tindakanPerawatControl.GetByNoRegistrasi(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

}

package gettotalbilling

import (
	"log"
	"net/http"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

type controller struct {
	service Service
}

type Controller interface {
	GetTotalBilling(c *gin.Context)
}

func NewController(db *gorm.DB) Controller {
	service := NewService(db)
	return &controller{service: service}
}

func (ctrl *controller) GetTotalBilling(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	if noRegistrasi == "" {
		log.Print("[ERROR] GetTotalBilling: no_registrasi tidak boleh kosong")
		c.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	filter := FilterBilling{
		NoRegistrasi: noRegistrasi,
	}

	result, err := ctrl.service.GetTotalBilling(filter)
	if err != nil {
		log.Printf("[ERROR] GetTotalBilling: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

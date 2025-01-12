package pasienkemoterapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienKemoterapiController interface {
	GetList(c *gin.Context)
	UpdateStatus(c *gin.Context)
}

type pasienKemoterapiController struct {
	service PasienKemoterapiService
}

func NewPasienKemoterapiController(service PasienKemoterapiService) PasienKemoterapiController {
	return &pasienKemoterapiController{
		service: service,
	}
}

func (controller *pasienKemoterapiController) GetList(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))

	pasienKemoterapi, totalRow, err := controller.service.GetList(limit, offset, page)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  pasienKemoterapi,
		"total_row": totalRow,
	})
}

func (controller *pasienKemoterapiController) UpdateStatus(c *gin.Context) {
	no_registrasi := c.Param("no_registrasi")

	if no_registrasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := controller.service.UpdateStatus(no_registrasi, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status berhasil diperbarui"})
}

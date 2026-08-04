package controllers

import (
	"RestfulAPIBarang/models"
	"RestfulAPIBarang/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BarangController struct {
	service services.BarangService
}

func NewBarangController(service services.BarangService) *BarangController {
	return &BarangController{service: service}
}

func (ctrl *BarangController) GetAllBarang(c *gin.Context) {
	data, err := ctrl.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (ctrl *BarangController) GetBarangByID(c *gin.Context) {
	id := c.Param("id")
	data, err := ctrl.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (ctrl *BarangController) CreateBarang(c *gin.Context) {
	var b models.Barang
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ctrl.service.Create(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Barang berhasil ditambah"})
}

func (ctrl *BarangController) UpdateBarang(c *gin.Context) {
	id := c.Param("id")
	var b models.Barang
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := ctrl.service.Update(id, b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil diupdate"})
}

func (ctrl *BarangController) DeleteBarang(c *gin.Context) {
	id := c.Param("id")
	if err := ctrl.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil dihapus"})
}

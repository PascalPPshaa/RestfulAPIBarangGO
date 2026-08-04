package controllers

import (
	"RestfulAPIBarang/models"
	"RestfulAPIBarang/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UploadController struct {
	uploadService services.UploadService
	barangService services.BarangService
}

func NewUploadController(uploadService services.UploadService, barangService services.BarangService) *UploadController {
	return &UploadController{uploadService: uploadService, barangService: barangService}
}

func (ctrl *UploadController) UploadGambar(c *gin.Context) {
	id := c.Param("id")

	_, err := ctrl.barangService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	file, err := c.FormFile("gambar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File gambar diperlukan"})
		return
	}

	data, mime, err := ctrl.uploadService.SaveFile(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	barang := models.Barang{
		Gambar:     data,
		GambarMime: mime,
	}
	if err := ctrl.barangService.Update(id, barang); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Gambar berhasil diupload dan disimpan ke database",
	})
}

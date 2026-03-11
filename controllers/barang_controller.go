// package controllers

// import (
// 	"RestfulAPIBarang/models"
// 	"encoding/json"
// 	"net/http"
// 	"strconv"
// )

// func GetAllBarang(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	barangs, err := models.GetAll()
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(barangs)
// }

// func GetBarangByID(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	id, err := strconv.Atoi(r.URL.Query().Get("id"))
// 	if err != nil {
// 		http.Error(w, "ID tidak valid", http.StatusBadRequest)
// 		return
// 	}
// 	barang, err := models.GetByID(id)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(barang)
// }

// func CreateBarang(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	var b models.Barang
// 	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
// 		http.Error(w, "Invalid input", http.StatusBadRequest)
// 		return
// 	}
// 	if err := models.Create(b); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	w.WriteHeader(http.StatusCreated)
// 	w.Write([]byte(`{"message": "Barang berhasil ditambahkan"}`))
// }

// func UpdateBarang(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPut {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	id, err := strconv.Atoi(r.URL.Query().Get("id"))
// 	if err != nil {
// 		http.Error(w, "ID tidak valid", http.StatusBadRequest)
// 		return
// 	}
// 	var b models.Barang
// 	json.NewDecoder(r.Body).Decode(&b)
// 	if err := models.Update(id, b); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	w.Write([]byte(`{"message": "Barang berhasil diperbarui"}`))
// }

// func DeleteBarang(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodDelete {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	id, err := strconv.Atoi(r.URL.Query().Get("id"))
// 	if err != nil {
// 		http.Error(w, "ID tidak valid", http.StatusBadRequest)
// 		return
// 	}
// 	if err := models.Delete(id); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	w.Write([]byte(`{"message": "Barang berhasil dihapus"}`))
// }

package controllers

import (
	"RestfulAPIBarang/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllBarang(c *gin.Context) {
	data, _ := models.GetAll()
	c.JSON(http.StatusOK, data)
}

func CreateBarang(c *gin.Context) {
	var b models.Barang
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	models.Create(b)
	c.JSON(http.StatusCreated, gin.H{"message": "Barang berhasil ditambah"})
}

func UpdateBarang(c *gin.Context) {
	id := c.Param("id")
	var b models.Barang
	c.ShouldBindJSON(&b)
	models.Update(id, b)
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil diupdate"})
}

func DeleteBarang(c *gin.Context) {
	id := c.Param("id")
	models.Delete(id)
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil dihapus"})
}

// package main

// import (
// 	"fmt"
// 	"RestfulAPIBarang/controllers"
// 	"net/http"
// )

// func main() {
// 	http.HandleFunc("/barang", controllers.GetAllBarang)
// 	http.HandleFunc("/barang/create", controllers.CreateBarang)
// 	http.HandleFunc("/barang/update", controllers.UpdateBarang)
// 	http.HandleFunc("/barang/delete", controllers.DeleteBarang)

// 	port := ":8080"
// 	fmt.Printf("Server berjalan di http://localhost%s\n", port)

// 	if err := http.ListenAndServe(port, nil); err != nil {
// 		fmt.Printf("Gagal memulai server: %s\n", err)
// 	}
// }

package main

import (
	"RestfulAPIBarang/config"
	"RestfulAPIBarang/controllers"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	r := gin.Default()

	v1 := r.Group("/barang")
	{
		v1.GET("/", controllers.GetAllBarang)
		v1.POST("/", controllers.CreateBarang)
		v1.PUT("/:id", controllers.UpdateBarang)
		v1.DELETE("/:id", controllers.DeleteBarang)
	}

	r.Run(":8080")
}

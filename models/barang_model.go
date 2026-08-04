package models

type Barang struct {
	ID        int     `json:"id"`
	Nama      string  `json:"nama" binding:"required"`
	Stok      int     `json:"stok" binding:"required,gt=0"`
	Harga     float64 `json:"harga" binding:"required,gt=0"`
	Gambar    []byte  `json:"-"`
	GambarMime string `json:"-"`
}

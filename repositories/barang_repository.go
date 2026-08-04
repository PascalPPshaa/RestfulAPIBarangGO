package repositories

import (
	"RestfulAPIBarang/models"
	"database/sql"
)

type BarangRepository interface {
	GetAll() ([]models.Barang, error)
	GetByID(id string) (*models.Barang, error)
	Create(barang models.Barang) error
	Update(id string, barang models.Barang) error
	Delete(id string) error
}

type barangRepository struct {
	db *sql.DB
}

func NewBarangRepository(db *sql.DB) BarangRepository {
	return &barangRepository{db: db}
}

func (r *barangRepository) GetAll() ([]models.Barang, error) {
	rows, err := r.db.Query("SELECT id, nama, stok, harga FROM barang")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var barangs []models.Barang
	for rows.Next() {
		var b models.Barang
		rows.Scan(&b.ID, &b.Nama, &b.Stok, &b.Harga)
		barangs = append(barangs, b)
	}
	return barangs, nil
}

func (r *barangRepository) GetByID(id string) (*models.Barang, error) {
	var b models.Barang
	err := r.db.QueryRow("SELECT id, nama, stok, harga, gambar, gambar_mime FROM barang WHERE id=?", id).
		Scan(&b.ID, &b.Nama, &b.Stok, &b.Harga, &b.Gambar, &b.GambarMime)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *barangRepository) Create(barang models.Barang) error {
	_, err := r.db.Exec("INSERT INTO barang (nama, stok, harga, gambar, gambar_mime) VALUES (?, ?, ?, ?, ?)", 
		barang.Nama, barang.Stok, barang.Harga, barang.Gambar, barang.GambarMime)
	return err
}

func (r *barangRepository) Update(id string, barang models.Barang) error {
	_, err := r.db.Exec("UPDATE barang SET nama=?, stok=?, harga=?, gambar=?, gambar_mime=? WHERE id=?", 
		barang.Nama, barang.Stok, barang.Harga, barang.Gambar, barang.GambarMime, id)
	return err
}

func (r *barangRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM barang WHERE id=?", id)
	return err
}

package validators

import (
	"RestfulAPIBarang/models"
	"errors"
)

func ValidateBarang(b models.Barang) error {
	if b.Nama == "" {
		return errors.New("nama tidak boleh kosong")
	}
	if b.Stok <= 0 {
		return errors.New("stok harus angka dan lebih dari 0")
	}
	if b.Harga <= 0 {
		return errors.New("harga harus angka dan lebih dari 0")
	}
	return nil
}
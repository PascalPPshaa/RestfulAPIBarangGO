// package models

// import (
// 	"RestfulAPIBarang/config"
// )

// type Barang struct {
// 	ID    int     `json:"id"`
// 	Nama  string  `json:"nama"`
// 	Stok  int     `json:"stok"`
// 	Harga float64 `json:"harga"`
// }

// func GetAll() ([]Barang, error) {
// 	db, err := config.DBConn()
// 	if err != nil { return nil, err }
// 	defer db.Close()

// 	rows, err := db.Query("SELECT id, nama, stok, harga FROM barang")
// 	if err != nil { return nil, err }
// 	defer rows.Close()

// 	var barangs []Barang
// 	for rows.Next() {
// 		var b Barang
// 		if err := rows.Scan(&b.ID, &b.Nama, &b.Stok, &b.Harga); err != nil {
// 			return nil, err
// 		}
// 		barangs = append(barangs, b)
// 	}
// 	return barangs, nil
// }

// func GetByID(id int) (Barang, error) {
// 	db, err := config.DBConn()
// 	if err != nil { return Barang{}, err }
// 	defer db.Close()

// 	var b Barang
// 	query := "SELECT id, nama, stok, harga FROM barang WHERE id = ?"
// 	err = db.QueryRow(query, id).Scan(&b.ID, &b.Nama, &b.Stok, &b.Harga)
	
// 	if err != nil {
// 		return Barang{}, err
// 	}
// 	return b, nil
// }

// func Create(b Barang) error {
// 	db, err := config.DBConn()
// 	if err != nil { return err }
// 	defer db.Close()

// 	query := "INSERT INTO barang (nama, stok, harga) VALUES (?, ?, ?)"
// 	_, err = db.Exec(query, b.Nama, b.Stok, b.Harga)
// 	return err
// }


// func Update(id int, b Barang) error {
// 	db, err := config.DBConn()
// 	if err != nil { return err }
// 	defer db.Close()

// 	query := "UPDATE barang SET nama=?, stok=?, harga=? WHERE id=?"
// 	_, err = db.Exec(query, b.Nama, b.Stok, b.Harga, id)
// 	return err
// }

// func Delete(id int) error {
// 	db, err := config.DBConn()
// 	if err != nil { return err }
// 	defer db.Close()

// 	query := "DELETE FROM barang WHERE id=?"
// 	_, err = db.Exec(query, id)
// 	return err
// }

package models

import "RestfulAPIBarang/config"

type Barang struct {
	ID    int     `json:"id"`
	Nama  string  `json:"nama"`
	Stok  int     `json:"stok"`
	Harga float64 `json:"harga"`
}

func GetAll() ([]Barang, error) {
	rows, err := config.DB.Query("SELECT id, nama, stok, harga FROM barang")
	if err != nil { return nil, err }
	defer rows.Close()

	var barangs []Barang
	for rows.Next() {
		var b Barang
		rows.Scan(&b.ID, &b.Nama, &b.Stok, &b.Harga)
		barangs = append(barangs, b)
	}
	return barangs, nil
}

func Create(b Barang) error {
	_, err := config.DB.Exec("INSERT INTO barang (nama, stok, harga) VALUES (?, ?, ?)", b.Nama, b.Stok, b.Harga)
	return err
}

func Update(id string, b Barang) error {
	_, err := config.DB.Exec("UPDATE barang SET nama=?, stok=?, harga=? WHERE id=?", b.Nama, b.Stok, b.Harga, id)
	return err
}

func Delete(id string) error {
	_, err := config.DB.Exec("DELETE FROM barang WHERE id=?", id)
	return err
}
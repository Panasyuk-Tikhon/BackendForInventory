package getmyadata

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type Product struct {
	Id            int     `json:"id"`
	Name          string  `json:"Name"`
	Description   string  `json:"Description"`
	Price         float64 `json:"Price"`
	StockQuantity int     `json:"StockQuantity"`
}

func GetData(conn string) []Product {
	db, err := sql.Open("mysql", conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT * FROM sys.ProductTable")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	var dict []Product
	for rows.Next() {
		var newProduct Product
		rows.Scan(&newProduct.Id, &newProduct.Name, &newProduct.Description, &newProduct.Price, &newProduct.StockQuantity)
		fmt.Print(newProduct.Id, " ", newProduct.Name, "\n")
		dict = append(dict, newProduct)
	}
	fmt.Print(dict[1])
	return dict
}

func GetDataForOneObject(conn string, id string) Product {
	var product Product
	db, err := sql.Open("mysql", conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	row, err := db.Query("SELECT * FROM sys.ProductTable WHERE id=" + id)
	if err != nil {
		panic(err)
	}
	defer row.Close()
	for row.Next() {
		row.Scan(&product.Id, &product.Name, &product.Description, &product.Price, &product.StockQuantity)
	}
	return product
}

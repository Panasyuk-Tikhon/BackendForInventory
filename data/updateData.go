package getmyadata

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func UpdateData(item Product, conn string) {
	db, err := sql.Open("mysql", conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	query := "UPDATE sys.ProductTable SET Name = ?, Description = ?, Price = ?, StockQuantity = ? WHERE Id = ?"

	result, err := db.Exec(query, item.Name, item.Description, item.Price, item.StockQuantity, item.Id)
	if err != nil {
		panic(err)
	}
	fmt.Print(result)
	fmt.Print("hello")
}

func AddNewData(item Product, conn string) {
	db, err := sql.Open("mysql", conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	query := "INSERT INTO sys.ProductTable (Name, Description, Price, StockQuantity) VALUES(?, ?, ?, ?);"
	result, err := db.Exec(query, item.Name, item.Description, item.Price, item.StockQuantity)
	if err != nil {
		panic(err)
	}
	fmt.Print(result)
	fmt.Print("hello")
}

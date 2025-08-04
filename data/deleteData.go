package getmyadata

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func DeleteData(conn string, id int) {
	db, err := sql.Open("mysql", conn)
	if err != nil {
		fmt.Print("err")
		panic(err)
	}
	defer db.Close()
	querry := "DELETE FROM sys.ProductTable WHERE id=?;"
	result, err := db.Exec(querry, id)
	if err != nil {
		panic(err)
	}
	fmt.Print(result)
}

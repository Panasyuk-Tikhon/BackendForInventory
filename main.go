package main

import (
	"fmt"
	getmyadata "gin/data"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	router := gin.Default()
	router.Use(cors.Default())
	connection := "*"

	router.GET("ping", func(c *gin.Context) {
		data := getmyadata.GetData(connection)
		c.JSON(http.StatusOK, data)
	})

	router.POST("products/:id", func(c *gin.Context) {
		var ProductId int
		if err := c.ShouldBind(&ProductId); err != nil {
			panic(err)
		}
		getmyadata.DeleteData(connection, ProductId)
		fmt.Print()
		fmt.Print("\n", ProductId, "dasdasdasdas\n")
	})

	router.GET("product/:id", func(c *gin.Context) {
		currentProductId := c.Param("id")
		data := getmyadata.GetDataForOneObject(connection, currentProductId)
		c.JSON(http.StatusOK, data)
	})

	router.PUT("pUpdate/:id", func(c *gin.Context) {
		var data getmyadata.Product
		if err := c.ShouldBind(&data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, data)
		getmyadata.UpdateData(data, connection)
		fmt.Print(data.Id)
	})

	router.POST("productAdd", func(c *gin.Context) {
		var data getmyadata.Product
		if err := c.ShouldBind(&data); err != nil {
			panic(err)
		}
		c.JSON(http.StatusOK, data)
		getmyadata.AddNewData(data, connection)
		fmt.Print("\n", data.Name, "\n")
	})
	http.ListenAndServe(":3000", router)
}

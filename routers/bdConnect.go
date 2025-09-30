package routers

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var dsn string = "host=localhost user=postgres password=273233 dbname=postgres port=5432"
var db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

func DbConnect() {

	if err != nil {
		fmt.Printf("A error ocurred: %v \n", err)
	}

}

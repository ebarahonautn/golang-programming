package data

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

type Employee struct {
	Id   int
	Name string
	City string
	Dept string
}

var db *sql.DB

func InitDB(dataSourceName string) error {
	var err error
	db, err = sql.Open("mysql", dataSourceName)
	if err != nil {
		return err
	}
	return db.Ping()
}

func GetEmployees() (emp []Employee, err error) {
	rows, err := db.Query("SELECT * FROM `employees`")
	if err != nil {
		return emp, err
	}
	defer rows.Close()

	var empl Employee
	for rows.Next() {
		if err = rows.Scan(&empl.Id, &empl.Name, &empl.City, &empl.Dept); err != nil {
			return emp, err
		}
		emp = append(emp, empl)
	}
	return emp, nil
}

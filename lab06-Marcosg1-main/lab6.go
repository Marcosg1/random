package main

import (
	"fmt"
	"os"
)

func main() {
	// opens csv file
	file, err := os.Open("Fall 2024 Class Schedule 08082024.csv")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	// makes DB and imports the file
	db := MakeDB(false, "fall2024_courses")
	// db.Import(file)
	ans := db.Query("Who is the professor for Software Development?")
	fmt.Println(ans)
}

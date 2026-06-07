package main

import (
	"fmt"
	"os"
)

func main() {
	db, err := NewDB()
	if err != nil {
		fmt.Printf("Error initializing DB: %v\n", err)
		os.Exit(1)
	}

	// Check if collections exist and load them
	if !db.chromaDB.CollectionsExist() {
		fmt.Println("Collections do not exist. Initializing...")
		err = db.chromaDB.InitializeCollections()
		if err != nil {
			fmt.Printf("Error initializing collections: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Println("Using existing collections.")
		// Load existing collections
		err = db.chromaDB.LoadCollections()
		if err != nil {
			fmt.Printf("Error loading collections: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println("finished")

	ServeMCP(db)
}

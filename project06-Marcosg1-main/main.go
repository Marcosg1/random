package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <csv_file>")
		return
	}

	csvFile := os.Args[1]
	fmt.Println("Reading CSV file...")
	courses, courseMaps, err := ReadCSV(csvFile)
	if err != nil {
		fmt.Printf("Error reading CSV: %v\n", err)
		return
	}
	fmt.Printf("Successfully read %d courses\n", len(courses))

	// Extract unique values
	instructors, locations, departments, titles := courseMaps.GetUniqueValues()

	// Count unique SubCourseNum
	uniqueSubCourseNums := make(map[string]struct{})
	for _, course := range courses {
		uniqueSubCourseNums[course.SubCourseNum] = struct{}{}
	}

	fmt.Printf("Found %d unique instructors\n", len(instructors))
	fmt.Printf("Found %d unique locations\n", len(locations))
	fmt.Printf("Found %d unique departments\n", len(departments))
	fmt.Printf("Found %d unique titles\n", len(titles))
	fmt.Printf("Found %d unique SubCourseNum\n", len(uniqueSubCourseNums))

	fmt.Println("\nInitializing DB...")
	fmt.Println("Initializing collections...")
	db, err := NewDB()
	if err != nil {
		fmt.Printf("Error initializing DB: %v\n", err)
		return
	}
	db.chromaDB.InitializeCollections()
	fmt.Println("Importing data...")
	if err := db.chromaDB.ImportData(courses, courseMaps); err != nil {
		fmt.Printf("Error importing data: %v\n", err)
		return
	}

	// Create a new conversation context
	context := NewConversationContext()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("What? > ")
	for scanner.Scan() {
		question := scanner.Text()

		// Get contextual query based on conversation history
		contextualQuery := context.GetContextualQuery(question)

		// Get response from LLM
		response := llmPrompt(contextualQuery, db)

		// Update conversation context with the response
		context.UpdateContext(question, response)

		// Print the response
		fmt.Println(response)
		fmt.Print("What? > ")
	}
}

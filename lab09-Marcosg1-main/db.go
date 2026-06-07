package main

import (
	"log"
	"strings"
)

// DB wraps our ChromaDB functionality
type DB struct {
	chromaDB *ChromaDB
}

// NewDB creates a new DB instance
func NewDB() (*DB, error) {
	chromaDB, err := NewChromaDB()
	if err != nil {
		return nil, err
	}
	return &DB{chromaDB: chromaDB}, nil
}

// QueryInstructors queries the instructors collection
func (db *DB) QueryInstructors(q string) string {
	result, err := db.chromaDB.QueryInstructors(q, 5)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	return result
}

// QueryLocations queries the locations collection
func (db *DB) QueryLocations(q string) string {
	result, err := db.chromaDB.QueryLocations(q, 5)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	return result
}

// QueryDepartments queries the departments collection
func (db *DB) QueryDepartments(q string) string {
	result, err := db.chromaDB.QueryDepartments(q, 5)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	return result
}

// QueryTitles queries the titles collection
func (db *DB) QueryTitles(q string) string {
	result, err := db.chromaDB.QueryTitles(q, 5)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	return result
}

// QueryMeta queries the course collection with metadata filters
func (db *DB) QueryMeta(meta map[string]interface{}, q string) string {
	results, err := db.chromaDB.QueryByMetadata(db.chromaDB.courseCollection, q, meta, 100)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	if len(results) == 0 {
		return "No results found"
	}

	// Format the results into a readable string
	var formattedResults []string
	seen := make(map[string]bool) // Track unique results by CRN

	for _, result := range results {
		doc := result["document"].(string)
		// Skip if we've already seen this document
		if seen[doc] {
			continue
		}
		seen[doc] = true
		formattedResults = append(formattedResults, doc)
	}

	return strings.Join(formattedResults, "\n\n")
}

// QuerySubCourseNum queries for SubCourseNums
func (db *DB) QuerySubCourseNum(q string) string {
	result, err := db.chromaDB.QuerySubCourseNum(q, 5)
	if err != nil {
		log.Println("Query failed: ", err)
		return ""
	}
	return result
}

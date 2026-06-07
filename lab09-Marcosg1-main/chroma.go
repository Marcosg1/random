package main

import (
	"context"
	"fmt"
	"log"
	"os"

	chroma "github.com/amikos-tech/chroma-go"
	"github.com/amikos-tech/chroma-go/openai"
	"github.com/amikos-tech/chroma-go/types"
)

// ChromaDB represents our database connection and collections
type ChromaDB struct {
	client                 *chroma.Client
	courseCollection       *chroma.Collection
	instructorCollection   *chroma.Collection
	locationCollection     *chroma.Collection
	departmentCollection   *chroma.Collection
	titleCollection        *chroma.Collection
	embeddingFunction      *openai.OpenAIEmbeddingFunction
	subCourseNumCollection *chroma.Collection
}

// NewChromaDB creates a new ChromaDB instance
func NewChromaDB() (*ChromaDB, error) {
	client, err := chroma.NewClient("http://localhost:8000")
	if err != nil {
		return nil, fmt.Errorf("failed to create ChromaDB client: %v", err)
	}

	// Get OpenAI API key from environment
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable not set")
	}

	// Initialize OpenAI embedding function
	embeddingFunction, err := openai.NewOpenAIEmbeddingFunction(apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenAI embedding function: %v", err)
	}

	return &ChromaDB{
		client:            client,
		embeddingFunction: embeddingFunction,
	}, nil
}

// ResetCollections deletes and recreates all collections
func (c *ChromaDB) ResetCollections() error {
	ctx := context.Background()

	// Delete existing collections if they exist
	collections := []string{"courses", "instructors", "locations", "departments", "titles", "subCourseNums"}
	for _, name := range collections {
		_, err := c.client.DeleteCollection(ctx, name)
		if err != nil {
			log.Printf("Warning: Failed to delete collection %s: %v", name, err)
		}
	}

	// Create new collections with proper parameters
	courseColl, err := c.client.CreateCollection(
		ctx,
		"courses",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create courses collection: %v", err)
	}
	c.courseCollection = courseColl

	instructorColl, err := c.client.CreateCollection(
		ctx,
		"instructors",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create instructors collection: %v", err)
	}
	c.instructorCollection = instructorColl

	locationColl, err := c.client.CreateCollection(
		ctx,
		"locations",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create locations collection: %v", err)
	}
	c.locationCollection = locationColl

	departmentColl, err := c.client.CreateCollection(
		ctx,
		"departments",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create departments collection: %v", err)
	}
	c.departmentCollection = departmentColl

	titleColl, err := c.client.CreateCollection(
		ctx,
		"titles",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create titles collection: %v", err)
	}
	c.titleCollection = titleColl

	subCourseNumColl, err := c.client.CreateCollection(
		ctx,
		"subCourseNums",
		nil,
		false,
		c.embeddingFunction,
		types.COSINE,
	)
	if err != nil {
		return fmt.Errorf("failed to create subCourseNums collection: %v", err)
	}
	c.subCourseNumCollection = subCourseNumColl

	return nil
}

// CollectionsExist checks if all required collections exist
func (c *ChromaDB) CollectionsExist() bool {
	ctx := context.Background()
	collections := []string{"courses", "instructors", "locations", "departments", "titles", "subCourseNums"}

	for _, name := range collections {
		_, err := c.client.GetCollection(ctx, name, c.embeddingFunction)
		if err != nil {
			return false
		}
	}
	return true
}

// InitializeCollections initializes collections if they don't exist
func (c *ChromaDB) InitializeCollections() error {
	// Always reset collections to ensure we have the latest schema
	return c.ResetCollections()
}

// ImportData imports data into ChromaDB collections
func (c *ChromaDB) ImportData(courses []Course, courseMaps *CourseMaps) error {
	ctx := context.Background()
	log.Printf("Starting data import...")

	// Show sample SubCourseNum for verification
	if len(courses) > 0 {
		log.Printf("Sample SubCourseNum: %s", courses[0].SubCourseNum)
	}

	// Process courses in chunks of 1000
	log.Printf("Importing %d courses in chunks of 1000...", len(courses))
	for i := 0; i < len(courses); i += 1000 {
		end := i + 1000
		if end > len(courses) {
			end = len(courses)
		}
		chunk := courses[i:end]
		log.Printf("Processing courses %d to %d...", i+1, end)

		// Prepare batch data
		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d courses for embedding...", len(chunk))
		for _, course := range chunk {
			metadata := map[string]interface{}{
				"department":   course.Subject,
				"instructor":   course.InstructorFirstName + " " + course.InstructorLastName,
				"location":     course.Building + " " + course.Room,
				"title":        course.Title,
				"crn":          course.CRN,
				"email":        course.InstructorEmail,
				"days":         course.Days,
				"time":         course.BeginTime + " - " + course.EndTime,
				"dates":        course.StartDate + " to " + course.EndDate,
				"mode":         course.InstructionMode,
				"section":      course.Section,
				"subCourseNum": course.SubCourseNum,
			}

			// Create document text with more details
			doc := fmt.Sprintf("%s %s - %s (CRN: %s)\nSection: %s\nInstructor: %s %s\nEmail: %s\nLocation: %s %s\nSchedule: %s %s\nDates: %s to %s\nMode: %s",
				course.Subject, course.CourseNum, course.Title, course.CRN,
				course.Section,
				course.InstructorFirstName, course.InstructorLastName,
				course.InstructorEmail,
				course.Building, course.Room,
				course.Days, course.BeginTime+"-"+course.EndTime,
				course.StartDate, course.EndDate,
				course.InstructionMode)

			ids = append(ids, course.CRN)
			metadatas = append(metadatas, metadata)
			documents = append(documents, doc)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d courses...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for courses: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d courses to collection...", len(chunk))
		_, err = c.courseCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add course batch: %v", err)
		}
		log.Printf("Successfully imported courses %d to %d", i+1, end)
	}

	// Process SubCourseNums in chunks
	uniqueSubCourseNums := make(map[string]struct{})
	for _, course := range courses {
		uniqueSubCourseNums[course.SubCourseNum] = struct{}{}
	}

	var subCourseNumList []string
	for subCourseNum := range uniqueSubCourseNums {
		subCourseNumList = append(subCourseNumList, subCourseNum)
	}

	log.Printf("Importing %d SubCourseNums in chunks of 1000...", len(subCourseNumList))
	for i := 0; i < len(subCourseNumList); i += 1000 {
		end := i + 1000
		if end > len(subCourseNumList) {
			end = len(subCourseNumList)
		}
		chunk := subCourseNumList[i:end]
		log.Printf("Processing SubCourseNums %d to %d...", i+1, end)

		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d SubCourseNums for embedding...", len(chunk))
		for _, subCourseNum := range chunk {
			metadata := map[string]interface{}{
				"subCourseNum": subCourseNum,
			}

			ids = append(ids, subCourseNum)
			metadatas = append(metadatas, metadata)
			documents = append(documents, subCourseNum)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d SubCourseNums...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for SubCourseNums: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d SubCourseNums to collection...", len(chunk))
		_, err = c.subCourseNumCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add SubCourseNum batch: %v", err)
		}
		log.Printf("Successfully imported SubCourseNums %d to %d", i+1, end)
	}

	// Process instructors in chunks
	instructors, _, _, _ := courseMaps.GetUniqueValues()
	log.Printf("Importing %d instructors in chunks of 1000...", len(instructors))
	for i := 0; i < len(instructors); i += 1000 {
		end := i + 1000
		if end > len(instructors) {
			end = len(instructors)
		}
		chunk := instructors[i:end]
		log.Printf("Processing instructors %d to %d...", i+1, end)

		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d instructors for embedding...", len(chunk))
		for _, instructor := range chunk {
			metadata := map[string]interface{}{
				"name":  instructor,
				"title": instructor,
			}

			ids = append(ids, instructor)
			metadatas = append(metadatas, metadata)
			documents = append(documents, instructor)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d instructors...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for instructors: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d instructors to collection...", len(chunk))
		_, err = c.instructorCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add instructor batch: %v", err)
		}
		log.Printf("Successfully imported instructors %d to %d", i+1, end)
	}

	// Process locations in chunks
	_, locations, _, _ := courseMaps.GetUniqueValues()
	log.Printf("Importing %d locations in chunks of 1000...", len(locations))
	for i := 0; i < len(locations); i += 1000 {
		end := i + 1000
		if end > len(locations) {
			end = len(locations)
		}
		chunk := locations[i:end]
		log.Printf("Processing locations %d to %d...", i+1, end)

		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d locations for embedding...", len(chunk))
		for _, location := range chunk {
			metadata := map[string]interface{}{
				"name":  location,
				"title": location,
			}

			ids = append(ids, location)
			metadatas = append(metadatas, metadata)
			documents = append(documents, location)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d locations...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for locations: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d locations to collection...", len(chunk))
		_, err = c.locationCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add location batch: %v", err)
		}
		log.Printf("Successfully imported locations %d to %d", i+1, end)
	}

	// Process departments in chunks
	_, _, departments, _ := courseMaps.GetUniqueValues()
	log.Printf("Importing %d departments in chunks of 1000...", len(departments))
	for i := 0; i < len(departments); i += 1000 {
		end := i + 1000
		if end > len(departments) {
			end = len(departments)
		}
		chunk := departments[i:end]
		log.Printf("Processing departments %d to %d...", i+1, end)

		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d departments for embedding...", len(chunk))
		for _, department := range chunk {
			metadata := map[string]interface{}{
				"name":  department,
				"title": department,
			}

			ids = append(ids, department)
			metadatas = append(metadatas, metadata)
			documents = append(documents, department)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d departments...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for departments: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d departments to collection...", len(chunk))
		_, err = c.departmentCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add department batch: %v", err)
		}
		log.Printf("Successfully imported departments %d to %d", i+1, end)
	}

	// Process titles in chunks
	_, _, _, titles := courseMaps.GetUniqueValues()
	log.Printf("Importing %d titles in chunks of 1000...", len(titles))
	for i := 0; i < len(titles); i += 1000 {
		end := i + 1000
		if end > len(titles) {
			end = len(titles)
		}
		chunk := titles[i:end]
		log.Printf("Processing titles %d to %d...", i+1, end)

		var ids []string
		var metadatas []map[string]interface{}
		var documents []string

		log.Printf("Preparing %d titles for embedding...", len(chunk))
		for _, title := range chunk {
			metadata := map[string]interface{}{
				"name":  title,
				"title": title,
			}

			ids = append(ids, title)
			metadatas = append(metadatas, metadata)
			documents = append(documents, title)
		}

		// Create embeddings for the entire batch
		log.Printf("Creating embeddings for %d titles...", len(documents))
		embeddings, err := c.embeddingFunction.EmbedDocuments(ctx, documents)
		if err != nil {
			return fmt.Errorf("failed to create embeddings for titles: %v", err)
		}

		// Add batch to collection
		log.Printf("Adding %d titles to collection...", len(chunk))
		_, err = c.titleCollection.Add(ctx, embeddings, metadatas, documents, ids)
		if err != nil {
			return fmt.Errorf("failed to add title batch: %v", err)
		}
		log.Printf("Successfully imported titles %d to %d", i+1, end)
	}

	log.Printf("Data import completed successfully!")
	return nil
}

// QueryByMetadata queries a collection with metadata filters
func (c *ChromaDB) QueryByMetadata(collection *chroma.Collection, query string, metadata map[string]interface{}, nResults int) ([]map[string]interface{}, error) {
	ctx := context.Background()

	// Query the collection
	results, err := collection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		metadata,
		nil,
		[]types.QueryEnum{"documents", "metadatas"},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query collection: %v", err)
	}

	// Check if we have any results
	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return nil, nil
	}

	// Create a slice to hold all results
	var allResults []map[string]interface{}

	// Process each result
	for i := 0; i < len(results.Documents[0]); i++ {
		doc := map[string]interface{}{
			"document": results.Documents[0][i],
		}
		if i < len(results.Metadatas) {
			doc["metadata"] = results.Metadatas[i]
		}
		allResults = append(allResults, doc)
	}

	return allResults, nil
}

// QueryCourses queries the courses collection
func (c *ChromaDB) QueryCourses(query string, nResults int) ([]map[string]interface{}, error) {
	return c.QueryByMetadata(c.courseCollection, query, nil, nResults)
}

// QueryInstructors queries the instructors collection
func (c *ChromaDB) QueryInstructors(query string, nResults int) (string, error) {
	ctx := context.Background()

	results, err := c.instructorCollection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		nil,
		nil,
		[]types.QueryEnum{"documents"},
	)
	if err != nil {
		return "", fmt.Errorf("failed to query collection: %v", err)
	}

	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return "", nil
	}

	return results.Documents[0][0], nil
}

// QueryLocations queries the locations collection
func (c *ChromaDB) QueryLocations(query string, nResults int) (string, error) {
	ctx := context.Background()

	results, err := c.locationCollection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		nil,
		nil,
		[]types.QueryEnum{"documents"},
	)
	if err != nil {
		return "", fmt.Errorf("failed to query collection: %v", err)
	}

	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return "", nil
	}

	return results.Documents[0][0], nil
}

// QueryDepartments queries the departments collection
func (c *ChromaDB) QueryDepartments(query string, nResults int) (string, error) {
	ctx := context.Background()

	results, err := c.departmentCollection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		nil,
		nil,
		[]types.QueryEnum{"documents"},
	)
	if err != nil {
		return "", fmt.Errorf("failed to query collection: %v", err)
	}

	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return "", nil
	}

	return results.Documents[0][0], nil
}

// QueryTitles queries the titles collection
func (c *ChromaDB) QueryTitles(query string, nResults int) (string, error) {
	ctx := context.Background()

	results, err := c.titleCollection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		nil,
		nil,
		[]types.QueryEnum{"documents"},
	)
	if err != nil {
		return "", fmt.Errorf("failed to query collection: %v", err)
	}

	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return "", nil
	}

	return results.Documents[0][0], nil
}

// QuerySubCourseNum queries the SubCourseNum collection
func (c *ChromaDB) QuerySubCourseNum(query string, nResults int) (string, error) {
	ctx := context.Background()

	results, err := c.subCourseNumCollection.Query(
		ctx,
		[]string{query},
		int32(nResults),
		nil,
		nil,
		[]types.QueryEnum{"documents"},
	)
	if err != nil {
		return "", fmt.Errorf("failed to query collection: %v", err)
	}

	if len(results.Documents) == 0 || len(results.Documents[0]) == 0 {
		return "", nil
	}

	return results.Documents[0][0], nil
}

// LoadCollections loads existing collections from the ChromaDB client
func (c *ChromaDB) LoadCollections() error {
	ctx := context.Background()
	collections := []string{"courses", "instructors", "locations", "departments", "titles", "subCourseNums"}

	for _, name := range collections {
		collection, err := c.client.GetCollection(ctx, name, c.embeddingFunction)
		if err != nil {
			return fmt.Errorf("failed to load collection %s: %v", name, err)
		}
		switch name {
		case "courses":
			c.courseCollection = collection
		case "instructors":
			c.instructorCollection = collection
		case "locations":
			c.locationCollection = collection
		case "departments":
			c.departmentCollection = collection
		case "titles":
			c.titleCollection = collection
		case "subCourseNums":
			c.subCourseNumCollection = collection
		}
	}
	return nil
}

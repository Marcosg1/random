package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"os"

	chroma "github.com/amikos-tech/chroma-go"
	collection "github.com/amikos-tech/chroma-go/collection"
	"github.com/amikos-tech/chroma-go/openai"
	"github.com/amikos-tech/chroma-go/types"
)

type DB struct {
	Client   *chroma.Client
	Coll     *chroma.Collection
	CollName string
	efunc    *openai.OpenAIEmbeddingFunction
}

func MakeDB(reset bool, collectionName string) *DB {
	var err error
	db := DB{CollName: collectionName}

	// Create Chroma client
	if db.Client, err = chroma.NewClient("http://localhost:8000"); err != nil {
		log.Fatalf("Error creating client: %s\n", err)
	}

	// Set up the embedding function (OpenAI-based)
	openaiKey := os.Getenv("OPENAI_API_KEY") // Make sure this is set in your environment
	db.efunc, err = openai.NewOpenAIEmbeddingFunction(openaiKey)
	if err != nil {
		log.Fatalf("Error creating OpenAI embedding function: %s\n", err)
	}

	if reset {
		db.Reset()
	}

	// Create or get the collection
	db.Coll, err = db.Client.NewCollection(
		context.TODO(),
		collection.WithName(db.CollName),
		collection.WithCreateIfNotExist(true),
		collection.WithEmbeddingFunction(db.efunc),
	)
	if err != nil {
		log.Fatalf("Error creating or retrieving collection: %s\n", err)
	}

	return &db
}

func (db *DB) Reset() {
	colls, err := db.Client.ListCollections(context.TODO())
	if err != nil {
		log.Fatalln("ListCollection failed: ", err)
	}

	for _, coll := range colls {
		if coll.Name == db.CollName {
			if _, err := db.Client.DeleteCollection(context.TODO(), db.CollName); err != nil {
				log.Fatalln("DeleteCollection failed: ", err)
			}
			break // deleted collection
		}
	}
}

func (db *DB) UploadCourse(course *Course) {
	var err error
	var rs *types.RecordSet
	var j []byte

	if rs, err = types.NewRecordSet(
		types.WithEmbeddingFunction(db.efunc),
		types.WithIDGenerator(types.NewULIDGenerator()),
	); err != nil {
		log.Fatalln("NewRecordSet failed: ", err)
	}

	if j, err = json.Marshal(course); err != nil {
		log.Fatalln("json.Marshal failed: ", err)
	}

	rs.WithRecord(types.WithDocument(string(j)))

	if _, err = rs.BuildAndValidate(context.TODO()); err != nil {
		log.Println("BuildAndValidate failed: ", err)
		return
	}

	if _, err = db.Coll.AddRecords(context.TODO(), rs); err != nil {
		log.Fatalln("AddRecords failed: ", err)
	}

	if count, err := db.Coll.Count(context.TODO()); err == nil {
		log.Println("Collection count: ", count)
	}

}

func (db *DB) Import(reader io.Reader) {
	var err error
	if db.Coll, err = db.Client.NewCollection(
		context.TODO(),
		collection.WithName(db.CollName),
		collection.WithCreateIfNotExist(true),
		collection.WithEmbeddingFunction(db.efunc),
	); err != nil {
		log.Println("New Collection failed: ", err)
	}

	courses := ReadCSV(reader)

	// process data in 3 chunks of 1000
	chunkSize := 1000
	totalSize := len(courses)
	max := 3000
	if totalSize < max {
		max = totalSize
	}

	for i := 0; i < max; i += chunkSize {
		end := i + chunkSize
		if end > max {
			end = max
		}

		docsInfo := []string{}

		for _, course := range courses[i:end] {
			doc, err := json.Marshal(course)
			if err != nil {
				log.Fatalln("json.Marshal failed: ", err)
			}
			docsInfo = append(docsInfo, string(doc))
		}
		db.Insert(docsInfo)
	}
}

// add the respected metadata to the respected collections
func (db *DB) Insert(docs []string) {
	rs, err := types.NewRecordSet(
		types.WithEmbeddingFunction(db.efunc),
		types.WithIDGenerator(types.NewULIDGenerator()),
	)
	if err != nil {
		log.Fatalln("NewRecordSet failed: ", err)
	}

	// adds documents and metadata to the record set
	for i := range docs {

		// creates an empty slice of types.Option, used to hold things like WithDoc, withMeta
		var withs []types.Option

		// adds the document to the options
		withs = append(withs, types.WithDocument(docs[i]))
		// fmt.Println("--------------------")

		// adds the metadata to the options
		// creates record with metadata and document
		rs.WithRecord(withs...)
	}

	if _, err := rs.BuildAndValidate(context.TODO()); err != nil {
		log.Fatalln("BuildAndValidate failed: ", err)
	}

	if _, err := db.Coll.AddRecords(context.TODO(), rs); err != nil {
		log.Fatalln("AddRecords failed: ", err)
	}

	if count, err := db.Coll.Count(context.TODO()); err == nil {
		log.Println("Collection count is at: ", count)
	}
}

// func (db *DB) Import(reader io.Reader) {
// 	var err error
// 	if db.Coll, err = db.Client.NewCollection(
// 		context.TODO(),
// 		collection.WithName(db.CollName),
// 		collection.WithCreateIfNotExist(true),
// 		collection.WithEmbeddingFunction(db.efunc),
// 	); err != nil {
// 		log.Println("New Collection failed: ", err)
// 	}

// 	courses := ReadCSV(reader)
// 	// // do this in loop of 1000 each with a counter of i
// 	// for _, course := range courses {
// 	// 	db.UploadCourse(course)
// 	// }

// 	// processes data in 3 chunks of 1000
// 	chunkSize := 1000
// 	totalSize := len(courses)
// 	max := 3000
// 	if totalSize < max {
// 		max = totalSize
// 	}

// 	for i := 0; i < max; i += chunkSize {
// 		end := i + chunkSize
// 		if end > max {
// 			end = max
// 		}
// 		for _, course := range courses[i:end] {
// 			db.UploadCourse(course)
// 		}
// 	}
// }

func (db *DB) Query(q string) []string {
	queryTexts := []string{q}
	maxHits := int32(5)

	results, err := db.Coll.Query(context.TODO(), queryTexts, maxHits, nil, nil, nil)
	if err != nil {
		log.Println("Coll query failed: ", err)
	}

	var answers []string
	answers = append(answers, results.Documents[0]...)

	return answers
}

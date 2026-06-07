package main

import (
	"fmt"
	"os"

	"github.com/gocarina/gocsv"
)

// Course represents a single course entry
type Course struct {
	CRN                 string `csv:"CRN"`
	Subject             string `csv:"SUBJ"`
	CourseNum           string `csv:"CRSE NUM"`
	SubCourseNum        string // Combined subject and course number
	Section             string `csv:"SEC"`
	Title               string `csv:"Title Short Desc"`
	InstructorFirstName string `csv:"Primary Instructor First Name"`
	InstructorLastName  string `csv:"Primary Instructor Last Name"`
	InstructorEmail     string `csv:"Primary Instructor Email"`
	Building            string `csv:"BLDG"`
	Room                string `csv:"RM"`
	Days                string `csv:"Meet Days"`
	BeginTime           string `csv:"Begin Time"`
	EndTime             string `csv:"End Time"`
	StartDate           string `csv:"Meet Start"`
	EndDate             string `csv:"Meet End"`
	InstructionMode     string `csv:"Instruction Mode Desc"`
}

// CourseMaps holds maps of unique values from courses
type CourseMaps struct {
	Instructors map[string]struct{}
	Locations   map[string]struct{}
	Departments map[string]struct{}
	Titles      map[string]struct{}
}

// NewCourseMaps creates a new CourseMaps instance
func NewCourseMaps() *CourseMaps {
	return &CourseMaps{
		Instructors: make(map[string]struct{}),
		Locations:   make(map[string]struct{}),
		Departments: make(map[string]struct{}),
		Titles:      make(map[string]struct{}),
	}
}

// GetUniqueValues returns slices of unique values
func (cm *CourseMaps) GetUniqueValues() ([]string, []string, []string, []string) {
	instructors := make([]string, 0, len(cm.Instructors))
	for k := range cm.Instructors {
		instructors = append(instructors, k)
	}

	locations := make([]string, 0, len(cm.Locations))
	for k := range cm.Locations {
		locations = append(locations, k)
	}

	departments := make([]string, 0, len(cm.Departments))
	for k := range cm.Departments {
		departments = append(departments, k)
	}

	titles := make([]string, 0, len(cm.Titles))
	for k := range cm.Titles {
		titles = append(titles, k)
	}

	return instructors, locations, departments, titles
}

// ReadCSV reads the CSV file and returns a slice of Course structs
func ReadCSV(filename string) ([]Course, *CourseMaps, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	var courses []Course
	if err := gocsv.UnmarshalFile(file, &courses); err != nil {
		return nil, nil, fmt.Errorf("error unmarshaling CSV: %v", err)
	}
	// Create maps to store unique values
	courseMaps := NewCourseMaps()

	// Process each course to build unique value maps and set SubCourseNum
	for i := range courses {
		// Set the combined SubCourseNum
		courses[i].SubCourseNum = courses[i].Subject + " " + courses[i].CourseNum

		// Combine first and last name for instructor
		instructor := courses[i].InstructorFirstName + " " + courses[i].InstructorLastName
		if instructor != "" && instructor != " " && courses[i].InstructorFirstName != "" && courses[i].InstructorLastName != "" {
			courseMaps.Instructors[instructor] = struct{}{}
		}

		// Combine building and room for location
		location := courses[i].Building + " " + courses[i].Room
		if location != "" && location != " " && courses[i].Building != "" && courses[i].Room != "" {
			courseMaps.Locations[location] = struct{}{}
		}

		if courses[i].Subject != "" && courses[i].Subject != " " {
			courseMaps.Departments[courses[i].Subject] = struct{}{}
		}

		if courses[i].Title != "" && courses[i].Title != " " {
			courseMaps.Titles[courses[i].Title] = struct{}{}
		}
	}

	return courses, courseMaps, nil
}

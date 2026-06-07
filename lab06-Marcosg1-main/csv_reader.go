package main

import (
	"io"

	"github.com/gocarina/gocsv"
)

type NotUsed struct {
	Name string
}

type Course struct {
	Subject             string `csv:"SUBJ"`
	CourseNumber        string `csv:"CRSE NUM"`
	Section             string `csv:"SEC"`
	CRN                 string `csv:"CRN"`
	ScheduleTypeCode    string `csv:"Schedule Type Code"`
	CampusCode          string `csv:"Campus Code"`
	Title               string `csv:"Title Short Desc"`
	InstructionMode     string `csv:"Instruction Mode Desc"`
	MeetingTypeCodes    string `csv:"Meeting Type Codes"`
	MeetingDays         string `csv:"Meet Days"`
	BeginTime           string `csv:"Begin Time"`
	EndTime             string `csv:"End Time"`
	MeetingStart        string `csv:"Meet Start"`
	MeetingEnd          string `csv:"Meet End"`
	Building            string `csv:"BLDG"`
	Room                string `csv:"RM"`
	ActualEnrollment    string `csv:"Actual Enrollment"`
	InstructorFirstName string `csv:"Primary Instructor First Name"`
	InstructorLastName  string `csv:"Primary Instructor Last Name"`
	InstructorEmail     string `csv:"Primary Instructor Email"`
	College             string `csv:"College"`
}

func ReadCSV(reader io.Reader) []*Course {
	courses := []*Course{}
	if err := gocsv.Unmarshal(reader, &courses); err != nil {
		panic(err)
	}
	return courses
}

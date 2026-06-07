package main

import (
	"os"
	"testing"
)

func TestVectorQuery(t *testing.T) {
	tests := []struct {
		resetDB bool
		q       string
		want    string
	}{
		{
			resetDB: false,
			q:    "Who is the professor for Media Interviewing",
			want: "{\"Subject\":\"COMS\",\"CourseNumber\":\"398\",\"Section\":\"13\",\"CRN\":\"42760\",\"ScheduleTypeCode\":\"I\",\"CampusCode\":\"M\",\"Title\":\"Media Interviewing\",\"InstructionMode\":\"In-Person\",\"MeetingTypeCodes\":\"IP\",\"MeetingDays\":\"\",\"BeginTime\":\"\",\"EndTime\":\"\",\"MeetingStart\":\"8/20/24\",\"MeetingEnd\":\"11/28/24\",\"Building\":\"TBA\",\"Room\":\"TBA\",\"ActualEnrollment\":\"1\",\"InstructorFirstName\":\"Allison\",\"InstructorLastName\":\"Thorson\",\"InstructorEmail\":\"athorson@usfca.edu\",\"College\":\"LA\"}",
		},
	}

	file, err := os.Open("Fall 2024 Class Schedule 08082024.csv")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	db := MakeDB(true, "fall2024_courses")
	db.Import(file)


	for _, test := range tests {
		got := db.Query(test.q)

		if got[0] != test.want {
			t.Errorf("query %q:\ngot  %q\nwant %q", test.q, got[0], test.want)
		}
	}
}

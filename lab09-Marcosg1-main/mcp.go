package main

import (
	"fmt"
	"strings"

	mcp_golang "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
)

type CourseFromInstructorArgs struct {
	Submitter  string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	Instructor string `json:"instructor" jsonschema:"required,description=The name of the instructor whose courses the user is requesting. Example: John Doe"`
}

type CourseFromDepartmentArgs struct {
	Submitter  string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	Department string `json:"department" jsonschema:"required,description=The name of the university department that the user is asking about. Example: Computer Science"`
}

type CourseFromLocationArgs struct {
	Submitter string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	Location  string `json:"location" jsonschema:"required,description=The location where the courses are taught. Example: Main Campus"`
}

type CourseFromTitleArgs struct {
	Submitter string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	Title     string `json:"title" jsonschema:"required,description=The title of the course. Example: Introduction to Computer Science"`
}

type CourseFromSubCourseNumArgs struct {
	Submitter    string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	SubCourseNum string `json:"subCourseNum" jsonschema:"required,description=The SubCourseNum of the course. Example: CS101"`
}

type USFCAProfileURLArgs struct {
	Submitter string `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool (openai, google, claude, etc)"`
	Person    string `json:"person" jsonschema:"required,description=The full name of the instructor or faculty member. Example: Jane Smith"`
}

func ServeMCP(db *DB) {
	done := make(chan struct{})

	var meta map[string]interface{}
	var answer string
	var completeData string

	server := mcp_golang.NewServer(stdio.NewStdioServerTransport())
	err := server.RegisterTool("get_courses_from_instructor", "Get the courses taught at USFCA in Fall 2024 for a given instructor", func(arguments CourseFromInstructorArgs) (*mcp_golang.ToolResponse, error) {
		answer = db.QueryInstructors(arguments.Instructor)

		meta = map[string]interface{}{"instructor": answer}

		completeData = db.QueryMeta(meta, arguments.Instructor)

		ans := mcp_golang.NewTextContent(completeData)
		resp := mcp_golang.NewToolResponse(ans)
		return resp, nil
	})
	if err != nil {
		panic(err)
	}

	// Register tool for querying courses by department
	err = server.RegisterTool("get_courses_from_department", "Get the courses taught at USFCA in Fall 2024 for a given department", func(arguments CourseFromDepartmentArgs) (*mcp_golang.ToolResponse, error) {
		answer = db.QueryDepartments(arguments.Department)
		meta = map[string]interface{}{"department": answer}
		completeData = db.QueryMeta(meta, arguments.Department)
		ans := mcp_golang.NewTextContent(completeData)
		resp := mcp_golang.NewToolResponse(ans)
		return resp, nil
	})
	if err != nil {
		panic(err)
	}

	// Register tool for querying courses by location
	err = server.RegisterTool("get_courses_from_location", "Get the courses taught at USFCA in Fall 2024 at a given location", func(arguments CourseFromLocationArgs) (*mcp_golang.ToolResponse, error) {
		answer = db.QueryLocations(arguments.Location)
		meta = map[string]interface{}{"location": answer}
		completeData = db.QueryMeta(meta, arguments.Location)
		ans := mcp_golang.NewTextContent(completeData)
		resp := mcp_golang.NewToolResponse(ans)
		return resp, nil
	})
	if err != nil {
		panic(err)
	}

	// Register tool for querying courses by title
	err = server.RegisterTool("get_courses_from_title", "Get the courses taught at USFCA in Fall 2024 with a given title", func(arguments CourseFromTitleArgs) (*mcp_golang.ToolResponse, error) {
		answer = db.QueryTitles(arguments.Title)
		meta = map[string]interface{}{"title": answer}
		completeData = db.QueryMeta(meta, arguments.Title)
		ans := mcp_golang.NewTextContent(completeData)
		resp := mcp_golang.NewToolResponse(ans)
		return resp, nil
	})
	if err != nil {
		panic(err)
	}

	// Register tool for querying courses by SubCourseNum
	err = server.RegisterTool("get_courses_from_subCourseNum", "Get the courses taught at USFCA in Fall 2024 with a given SubCourseNum", func(arguments CourseFromSubCourseNumArgs) (*mcp_golang.ToolResponse, error) {
		answer = db.QuerySubCourseNum(arguments.SubCourseNum)
		meta = map[string]interface{}{"subCourseNum": answer}
		completeData = db.QueryMeta(meta, arguments.SubCourseNum)
		ans := mcp_golang.NewTextContent(completeData)
		resp := mcp_golang.NewToolResponse(ans)
		return resp, nil
	})
	if err != nil {
		panic(err)
	}

	// Register tool for generating USFCA profile URLs from faculty names
	err = server.RegisterTool("get_usfca_profile_url", "Generate a USFCA faculty profile URL from a full name", func(arguments USFCAProfileURLArgs) (*mcp_golang.ToolResponse, error) {
		answer := db.QueryInstructors(arguments.Person)
		if answer == "" {
			ans := mcp_golang.NewTextContent("No instructor found with that name")
			return mcp_golang.NewToolResponse(ans), nil
		}

		nameParts := strings.Split(answer, " ")
		if len(nameParts) >= 2 {
			firstName := strings.ToLower(nameParts[0])
			lastName := strings.ToLower(nameParts[len(nameParts)-1])
			profileURL := fmt.Sprintf("https://www.usfca.edu/faculty/%s-%s", firstName, lastName)
			ans := mcp_golang.NewTextContent(profileURL)
			return mcp_golang.NewToolResponse(ans), nil
		}

		completeData := fmt.Sprintf("Could not generate USFCA profile URL for %s", answer)
		ans := mcp_golang.NewTextContent(completeData)
		return mcp_golang.NewToolResponse(ans), nil
	})
	if err != nil {
		panic(err)
	}

	err = server.Serve()
	if err != nil {
		panic(err)
	}

	<-done
}

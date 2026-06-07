// package main

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"os"

// 	"github.com/sashabaranov/go-openai"
// 	"github.com/sashabaranov/go-openai/jsonschema"
// )

// func llmPrompt(userPrompt string, db *DB) string {
// 	ctx := context.Background()
// 	client := openai.NewClient(os.Getenv("OPENAI_API_KEY"))

// 	// location to title
// 	locationTitleParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"location": {
// 				Type:        jsonschema.String,
// 				Description: "The building and room number, e.g. CO 412",
// 			},
// 			"title": {
// 				Type:        jsonschema.String,
// 				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
// 			},
// 		},
// 		Required: []string{"title"},
// 	}

// 	// department to title
// 	departmentTitleParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"department": {
// 				Type:        jsonschema.String,
// 				Description: "The name of the department, either abbreviated (e.g. CS, RHET, BIO) or full (e.g. Computer Science, Rhetoric, Biology)",
// 			},
// 			"title": {
// 				Type:        jsonschema.String,
// 				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
// 			},
// 		},
// 		Required: []string{"title"},
// 	}

// 	// title to location
// 	titleLocationParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"title": {
// 				Type:        jsonschema.String,
// 				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
// 			},
// 			"location": {
// 				Type:        jsonschema.String,
// 				Description: "The building and room number, e.g. CO 412",
// 			},
// 		},
// 		Required: []string{"location"},
// 	}

// 	// title to department
// 	titleDepartmentParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"title": {
// 				Type:        jsonschema.String,
// 				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
// 			},
// 			"department": {
// 				Type:        jsonschema.String,
// 				Description: "The name of the department, either abbreviated (e.g. CS, RHET, BIO) or full (e.g. Computer Science, Rhetoric, Biology)",
// 			},
// 		},
// 		Required: []string{"department"},
// 	}

// 	// person to department (for getting courses)
// 	personDepartmentParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"person": {
// 				Type:        jsonschema.String,
// 				Description: "A person's first and last name, e.g. Philip Peterson",
// 			},
// 		},
// 		Required: []string{"person"},
// 	}

// 	keywordTitleParams := jsonschema.Definition{
// 		Type: jsonschema.Object,
// 		Properties: map[string]jsonschema.Definition{
// 			"keyword": {
// 				Type:        jsonschema.String,
// 				Description: "A keyword or phrase describing a course topic, e.g., 'guitar', 'photography', 'biology'",
// 			},
// 			"title": {
// 				Type:        jsonschema.String,
// 				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
// 			},
// 		},
// 		Required: []string{"title"},
// 	}

// 	// location to title
// 	locationTitleFunc := openai.FunctionDefinition{
// 		Name:        "get_title_from_location",
// 		Description: "Get the course title being taught at a specific location.",
// 		Parameters:  locationTitleParams,
// 	}

// 	// department to title
// 	departmentTitleFunc := openai.FunctionDefinition{
// 		Name:        "get_title_from_department",
// 		Description: "Get the course title offered by a specific department.",
// 		Parameters:  departmentTitleParams,
// 	}

// 	// title to location
// 	titleLocationFunc := openai.FunctionDefinition{
// 		Name:        "get_location_from_title",
// 		Description: "Get the room or building where a specific course is taught.",
// 		Parameters:  titleLocationParams,
// 	}

// 	// title to department
// 	titleDepartmentFunc := openai.FunctionDefinition{
// 		Name:        "get_department_from_title",
// 		Description: "Get the department offering a specific course.",
// 		Parameters:  titleDepartmentParams,
// 	}

// 	// person to department
// 	personDepartmentFunc := openai.FunctionDefinition{
// 		Name:        "get_courses_from_instructor",
// 		Description: "Get all courses taught by an instructor. This is the PRIMARY function to use when asking 'what does [instructor] teach?' or 'what courses does [instructor] teach?'. It gets the instructor's canonical name and uses it to find all their courses.",
// 		Parameters:  personDepartmentParams,
// 	}

// 	keywordTitleFunc := openai.FunctionDefinition{
// 		Name:        "get_title_from_keyword",
// 		Description: "Get the course title based on a keyword or topic.",
// 		Parameters:  keywordTitleParams,
// 	}

// 	// set up the tool using the function from above
// 	tools := []openai.Tool{
// 		{Type: openai.ToolTypeFunction, Function: &locationTitleFunc},
// 		{Type: openai.ToolTypeFunction, Function: &departmentTitleFunc},
// 		{Type: openai.ToolTypeFunction, Function: &titleLocationFunc},
// 		{Type: openai.ToolTypeFunction, Function: &titleDepartmentFunc},
// 		{Type: openai.ToolTypeFunction, Function: &personDepartmentFunc},
// 		{Type: openai.ToolTypeFunction, Function: &keywordTitleFunc},
// 	}

// 	// use a slice of ChatCompletionMessage to hold the
// 	// back-and-forth dialogue with the LLM
// 	dialogue := []openai.ChatCompletionMessage{
// 		{Role: openai.ChatMessageRoleUser, Content: userPrompt},
// 	}

// 	req := openai.ChatCompletionRequest{
// 		Model:    openai.GPT4oMini,
// 		Messages: dialogue,
// 		Tools:    tools,
// 	}

// 	resp, err := client.CreateChatCompletion(ctx, req)
// 	if err != nil {
// 		return fmt.Sprintf("Error getting response from LLM: %v", err)
// 	}

// 	if len(resp.Choices) == 0 {
// 		return "No response from LLM"
// 	}

// 	msg := resp.Choices[0].Message
// 	dialogue = append(dialogue, msg)

// 	var toolResponses []openai.ChatCompletionMessage

// 	if len(msg.ToolCalls) > 0 {
// 		for _, tc := range msg.ToolCalls {
// 			fmt.Println(tc.Function.Name)
// 			params := map[string]string{}
// 			err = json.Unmarshal([]byte(tc.Function.Arguments), &params)
// 			if err != nil {
// 				fmt.Printf("Failed to unmarshal params for %s: %v\n", tc.Function.Name, err)
// 				continue
// 			}

// 			var meta map[string]interface{}
// 			var answer string
// 			var resultStr string

// 			switch tc.Function.Name {
// 			case "get_title_from_keyword":
// 				answer = db.QueryTitles(params["keyword"])
// 				meta = map[string]interface{}{"title": answer}

// 			case "get_location_from_title":
// 				answer = db.QueryLocations(params["title"])
// 				meta = map[string]interface{}{"location": answer}

// 			case "get_courses_from_instructor":
// 				// Get the canonical name from instructors collection
// 				answer = db.QueryInstructors(params["person"])
// 				if answer == "" {
// 					resultStr = "No instructor found with that name"
// 					continue
// 				}
// 				// Use the canonical name as metadata to find all courses
// 				meta = map[string]interface{}{"instructor": answer}

// 			case "get_title_from_department":
// 				if params["department"] == "PHIL" {
// 					answer = db.QueryDepartments("philosophy")
// 				} else {
// 					answer = db.QueryDepartments(params["department"])
// 				}
// 				meta = map[string]interface{}{"department": answer}

// 			case "get_department_from_title":
// 				answer = db.QueryTitles(params["title"])
// 				meta = map[string]interface{}{"title": answer}

// 			default:
// 				fmt.Printf("Unknown tool: %s\n", tc.Function.Name)
// 				continue
// 			}

// 			// Convert the raw results to a string for the tool response
// 			if result := db.QueryMeta(meta, userPrompt); result != "" {
// 				resultStr = result
// 			} else {
// 				resultStr = "No results found"
// 			}

// 			toolResponses = append(toolResponses, openai.ChatCompletionMessage{
// 				Role:       openai.ChatMessageRoleTool,
// 				Content:    resultStr,
// 				ToolCallID: tc.ID,
// 			})
// 		}

// 		// Add tool responses to dialogue
// 		dialogue = append(dialogue, toolResponses...)

// 		// Get final response from LLM
// 		req = openai.ChatCompletionRequest{
// 			Model:    openai.GPT4oMini,
// 			Messages: dialogue,
// 			Tools:    tools,
// 		}

// 		resp, err = client.CreateChatCompletion(ctx, req)
// 		if err != nil {
// 			return fmt.Sprintf("Error getting final response from LLM: %v", err)
// 		}

// 		if len(resp.Choices) == 0 {
// 			return "No final response from LLM"
// 		}

// 		return resp.Choices[0].Message.Content
// 	}

// 	// If no tool calls were made, return the initial response
// 	return ""
// }

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

func llmPrompt(userPrompt string, db *DB) string {
	ctx := context.Background()
	client := openai.NewClient(os.Getenv("OPENAI_API_KEY"))

	// set up params for function using jsonschema

	// location to instructor tool
	locationPersonParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"location": {
				Type:        jsonschema.String,
				Description: "The building and room number, e.g. CO 412",
			},
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// location to title
	locationTitleParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"location": {
				Type:        jsonschema.String,
				Description: "The building and room number, e.g. CO 412",
			},
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
		},
		Required: []string{"title"},
	}

	// department to person
	departmentPersonParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"department": {
				Type:        jsonschema.String,
				Description: "The name of the department, either abbreviated (e.g. CS, RHET, BIO) or full (e.g. Computer Science, Rhetoric, Biology)",
			},
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// department to title
	departmentTitleParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"department": {
				Type:        jsonschema.String,
				Description: "The name of the department, either abbreviated (e.g. CS, RHET, BIO) or full (e.g. Computer Science, Rhetoric, Biology)",
			},
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
		},
		Required: []string{"title"},
	}

	// title to person
	titlePersonParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// title to location
	titleLocationParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
			"location": {
				Type:        jsonschema.String,
				Description: "The building and room number, e.g. CO 412",
			},
		},
		Required: []string{"location"},
	}

	// title to department
	titleDepartmentParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
			"department": {
				Type:        jsonschema.String,
				Description: "The name of the department, either abbreviated (e.g. CS, RHET, BIO) or full (e.g. Computer Science, Rhetoric, Biology)",
			},
		},
		Required: []string{"department"},
	}

	// person to title
	personTitleParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
		},
		Required: []string{"title"},
	}

	// person to location
	personLocationParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
			"location": {
				Type:        jsonschema.String,
				Description: "The building and room number, e.g. CO 412",
			},
		},
		Required: []string{"location"},
	}

	// person to department
	personDepartmentParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// courses from instructor
	coursesFromInstructorParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	keywordTitleParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"keyword": {
				Type:        jsonschema.String,
				Description: "A keyword or phrase describing a course topic, e.g., 'guitar', 'photography', 'biology'",
			},
			"title": {
				Type:        jsonschema.String,
				Description: "The full or partial name of the course, e.g. Introduction to Computer Science or Bioinformatics",
			},
		},
		Required: []string{"title"},
	}

	// email from person
	emailFromPersonParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// subject and course number to title
	subjectCourseParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"subject": {
				Type:        jsonschema.String,
				Description: "The subject code, e.g. CS, MATH, ENG",
			},
			"courseNum": {
				Type:        jsonschema.String,
				Description: "The course number, e.g. 272, 101, 201",
			},
		},
		Required: []string{"subject", "courseNum"},
	}

	// subject and course number function
	subjectCourseFunc := openai.FunctionDefinition{
		Name:        "get_course_by_subject_and_number",
		Description: "Get information about a specific course by its subject code and course number. This is the PRIMARY function to use when asking about specific courses like 'CS 272' or 'What is CS 272?' or 'Who teaches CS 272?'. It takes a subject code (e.g. CS) and course number (e.g. 272) as input.",
		Parameters:  subjectCourseParams,
	}

	// location to instructor
	locationPersonFunc := openai.FunctionDefinition{
		Name:        "get_instructor_from_location",
		Description: "Get the instructor teaching in a specific room or building.",
		Parameters:  locationPersonParams,
	}

	// location to title
	locationTitleFunc := openai.FunctionDefinition{
		Name:        "get_title_from_location",
		Description: "Get the course title being taught at a specific location.",
		Parameters:  locationTitleParams,
	}

	// department to person
	departmentPersonFunc := openai.FunctionDefinition{
		Name:        "get_person_from_department",
		Description: "Get the instructor associated with a given department.",
		Parameters:  departmentPersonParams,
	}

	// department to title
	departmentTitleFunc := openai.FunctionDefinition{
		Name:        "get_title_from_department",
		Description: "Get the course title offered by a specific department.",
		Parameters:  departmentTitleParams,
	}

	// title to person
	titlePersonFunc := openai.FunctionDefinition{
		Name:        "get_person_from_title",
		Description: "Get the instructor teaching a specific course.",
		Parameters:  titlePersonParams,
	}

	// title to location
	titleLocationFunc := openai.FunctionDefinition{
		Name:        "get_location_from_title",
		Description: "Get the room or building where a specific course is taught.",
		Parameters:  titleLocationParams,
	}

	// title to department
	titleDepartmentFunc := openai.FunctionDefinition{
		Name:        "get_department_from_title",
		Description: "Get the department offering a specific course.",
		Parameters:  titleDepartmentParams,
	}

	// person to title
	personTitleFunc := openai.FunctionDefinition{
		Name:        "get_title_from_person",
		Description: "Get the courses taught by a specific instructor.",
		Parameters:  personTitleParams,
	}

	// person to location
	personLocationFunc := openai.FunctionDefinition{
		Name:        "get_location_from_person",
		Description: "Get the location where a specific instructor is teaching.",
		Parameters:  personLocationParams,
	}

	// person to department
	personDepartmentFunc := openai.FunctionDefinition{
		Name:        "get_department_from_person",
		Description: "Get the department a specific instructor is associated with.",
		Parameters:  personDepartmentParams,
	}

	// courses from instructor
	coursesFromInstructorFunc := openai.FunctionDefinition{
		Name:        "get_courses_from_instructor",
		Description: "Get all courses taught by an instructor. This is the PRIMARY function to use when asking 'what does [instructor] teach?' or 'what courses does [instructor] teach?'. It gets the instructor's canonical name and uses it to find all their courses.",
		Parameters:  coursesFromInstructorParams,
	}

	// email from person function
	emailFromPersonFunc := openai.FunctionDefinition{
		Name:        "get_email_from_person",
		Description: "Get the email address of a specific instructor.",
		Parameters:  emailFromPersonParams,
	}

	keywordTitleFunc := openai.FunctionDefinition{
		Name:        "get_title_from_keyword",
		Description: "Get the course title based on a keyword or topic.",
		Parameters:  keywordTitleParams,
	}

	// USFCA profile URL parameters
	usfcaProfileParams := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"person": {
				Type:        jsonschema.String,
				Description: "A person's first and last name, e.g. Philip Peterson",
			},
		},
		Required: []string{"person"},
	}

	// USFCA profile URL function
	usfcaProfileFunc := openai.FunctionDefinition{
		Name:        "get_usfca_profile_url",
		Description: "Get the URL to a professor's USFCA profile page. This is useful when asking 'where can I find [professor]'s website?' or 'show me [professor]'s USFCA page'.",
		Parameters:  usfcaProfileParams,
	}

	// set up the tool using the function from above
	tools := []openai.Tool{
		{Type: openai.ToolTypeFunction, Function: &locationPersonFunc},
		{Type: openai.ToolTypeFunction, Function: &locationTitleFunc},
		{Type: openai.ToolTypeFunction, Function: &departmentPersonFunc},
		{Type: openai.ToolTypeFunction, Function: &departmentTitleFunc},
		{Type: openai.ToolTypeFunction, Function: &titlePersonFunc},
		{Type: openai.ToolTypeFunction, Function: &titleLocationFunc},
		{Type: openai.ToolTypeFunction, Function: &titleDepartmentFunc},
		{Type: openai.ToolTypeFunction, Function: &personTitleFunc},
		{Type: openai.ToolTypeFunction, Function: &personLocationFunc},
		{Type: openai.ToolTypeFunction, Function: &personDepartmentFunc},
		{Type: openai.ToolTypeFunction, Function: &coursesFromInstructorFunc},
		{Type: openai.ToolTypeFunction, Function: &keywordTitleFunc},
		{Type: openai.ToolTypeFunction, Function: &emailFromPersonFunc},
		{Type: openai.ToolTypeFunction, Function: &subjectCourseFunc},
		{Type: openai.ToolTypeFunction, Function: &usfcaProfileFunc},
	}

	// use a slice of ChatCompletionMessage to hold the
	// back-and-forth dialogue with the LLM
	dialogue := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleUser, Content: userPrompt},
	}

	req := openai.ChatCompletionRequest{
		Model:    openai.GPT4oMini,
		Messages: dialogue,
		Tools:    tools,
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		fmt.Println("CCC returned ", err)
	}

	msg := resp.Choices[0].Message
	dialogue = append(dialogue, msg)

	var toolResponses []openai.ChatCompletionMessage

	if len(msg.ToolCalls) > 0 {
		for _, tc := range msg.ToolCalls {
			//fmt.Println(tc.Function.Name)
			params := map[string]string{}
			err = json.Unmarshal([]byte(tc.Function.Arguments), &params)
			if err != nil {
				fmt.Println("Failed to unmarshal params for", tc.Function.Name)
				continue
			}

			var meta map[string]interface{}
			var answer string
			var completeData string

			switch tc.Function.Name {
			case "get_course_by_subject_and_number":
				subCourseNum := params["subject"] + " " + params["courseNum"]
				// First try to get the course from SubCourseNum collection
				answer := db.QuerySubCourseNum(subCourseNum)
				if answer != "" {
					// If found, use it to query metadata
					meta = map[string]interface{}{
						"subCourseNum": subCourseNum,
					}
					completeData = db.QueryMeta(meta, userPrompt)
					if completeData != "No results found" {
						completeData = fmt.Sprintf("Course %s:\n%s", subCourseNum, completeData)
					} else {
						completeData = fmt.Sprintf("Course %s:\n%s", subCourseNum, answer)
					}
				} else {
					completeData = "No results found"
				}

			case "get_email_from_person":
				answer = db.QueryInstructors(params["person"])
				if answer == "" {
					completeData = "No instructor found with that name"
					continue
				}
				// Clear any previous context by creating a new meta query
				meta = map[string]interface{}{"instructor": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					// Extract email from the course document
					if strings.Contains(completeData, "Email:") {
						emailParts := strings.Split(completeData, "Email:")
						if len(emailParts) > 1 {
							email := strings.Split(emailParts[1], "\n")[0]
							completeData = fmt.Sprintf("%s: %s", answer, strings.TrimSpace(email))
							// Return immediately to avoid context mixing
							return completeData
						}
					}
				}
				completeData = fmt.Sprintf("No email found for %s", answer)

			case "get_courses_from_instructor":
				// Get the canonical name from instructors collection
				answer = db.QueryInstructors(params["person"])
				if answer == "" {
					completeData = "No instructor found with that name"
					continue
				}
				// Use the canonical name as metadata to find all courses
				meta = map[string]interface{}{"instructor": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = answer + " is teaching " + completeData
				}

			case "get_title_from_keyword":
				answer = db.QueryTitles(params["keyword"])
				meta = map[string]interface{}{"title": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "Found course: " + completeData
				}

			case "get_location_from_title":
				answer = db.QueryLocations(params["title"])
				meta = map[string]interface{}{"location": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "The course is taught in " + completeData
				}

			case "get_title_from_person":
				answer = db.QueryInstructors(params["person"])
				meta = map[string]interface{}{"instructor": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = answer + " is teaching " + completeData
				}

			case "get_instructor_from_location":
				answer = db.QueryLocations(params["location"])
				meta = map[string]interface{}{"location": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "The instructor at " + answer + " is " + completeData
				}

			case "get_title_from_department":
				if params["department"] == "PHIL" {
					answer = db.QueryDepartments("philosophy")
				} else {
					answer = db.QueryDepartments(params["department"])
				}
				meta = map[string]interface{}{"department": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "The " + answer + " department offers: " + completeData
				}

			case "get_person_from_department":
				answer = db.QueryDepartments(params["department"])
				meta = map[string]interface{}{"department": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "The instructor in the " + answer + " department is " + completeData
				}

			case "get_person_from_title":
				answer = db.QueryTitles(params["title"])
				meta = map[string]interface{}{"title": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = "The instructor for " + answer + " is " + completeData
				}

			case "get_location_from_person":
				answer = db.QueryInstructors(params["person"])
				meta = map[string]interface{}{"instructor": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = answer + " teaches in " + completeData
				}

			case "get_department_from_person":
				answer = db.QueryInstructors(params["person"])
				meta = map[string]interface{}{"instructor": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = answer + " teaches in the " + completeData + " department"
				}

			case "get_department_from_title":
				answer = db.QueryTitles(params["title"])
				meta = map[string]interface{}{"title": answer}
				completeData = db.QueryMeta(meta, userPrompt)
				if completeData != "No results found" {
					completeData = answer + " is offered by the " + completeData + " department"
				}

			case "get_usfca_profile_url":
				answer = db.QueryInstructors(params["person"])
				if answer == "" {
					completeData = "No instructor found with that name"
					continue
				}
				// Convert name to URL format (lowercase, replace spaces with hyphens)
				nameParts := strings.Split(answer, " ")
				if len(nameParts) >= 2 {
					firstName := strings.ToLower(nameParts[0])
					lastName := strings.ToLower(nameParts[len(nameParts)-1])
					completeData = fmt.Sprintf("https://www.usfca.edu/faculty/%s-%s", firstName, lastName)
					// Return immediately to avoid duplicate responses
					//return completeData
				} else {
					completeData = fmt.Sprintf("Could not generate USFCA profile URL for %s", answer)
				}

			default:
				fmt.Println("Unknown tool:", tc.Function.Name)
				continue
			}

			if completeData == "" {
				completeData = "No results found"
			}

			toolResponses = append(toolResponses, openai.ChatCompletionMessage{
				Role:       openai.ChatMessageRoleTool,
				Content:    completeData,
				Name:       tc.Function.Name,
				ToolCallID: tc.ID,
			})
		}

		dialogue = append(dialogue, toolResponses...)

		// Get final response from LLM
		resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model:    openai.GPT4oMini,
			Messages: dialogue,
			Tools:    tools,
		})
		if err != nil {
			fmt.Println("Completion error:", err)
			return ""
		}

		msg = resp.Choices[0].Message
		// Return only the LLM's formatted response
		return msg.Content
	}
	return ""
}

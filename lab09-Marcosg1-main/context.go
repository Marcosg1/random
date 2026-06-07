package main

import (
	"fmt"
	"strings"
)

// ConversationContext holds the state of the current conversation
type ConversationContext struct {
	LastInstructor string
	LastCourse     string
	LastLocation   string
	LastDepartment string
	LastEmail      string
	LastSubject    string
	LastCourseNum  string
}

// NewConversationContext creates a new conversation context
func NewConversationContext() *ConversationContext {
	return &ConversationContext{}
}

// UpdateContext updates the conversation context based on the query and response
func (c *ConversationContext) UpdateContext(query string, response string) {
	// Extract information from the response
	if strings.Contains(response, "is teaching") {
		parts := strings.Split(response, " is teaching")
		if len(parts) > 0 {
			c.LastInstructor = strings.TrimSpace(parts[0])
		}
	}

	if strings.Contains(response, "email address is") {
		parts := strings.Split(response, "email address is")
		if len(parts) > 1 {
			c.LastEmail = strings.TrimSpace(parts[1])
		}
	}

	if strings.Contains(response, "CRN:") {
		parts := strings.Split(response, "CRN:")
		if len(parts) > 1 {
			courseInfo := strings.Split(parts[0], " - ")
			if len(courseInfo) > 0 {
				c.LastCourse = strings.TrimSpace(courseInfo[0])
				// Extract subject and course number
				courseParts := strings.Split(c.LastCourse, " ")
				if len(courseParts) >= 2 {
					c.LastSubject = courseParts[0]
					c.LastCourseNum = courseParts[1]
				}
			}
		}
	}

	if strings.Contains(response, "Location:") {
		parts := strings.Split(response, "Location:")
		if len(parts) > 1 {
			location := strings.Split(parts[1], "\n")[0]
			c.LastLocation = strings.TrimSpace(location)
		}
	}

	// If we have an email in the response but no instructor, try to extract it
	if c.LastEmail != "" && c.LastInstructor == "" {
		if strings.Contains(response, "Email:") {
			emailParts := strings.Split(response, "Email:")
			if len(emailParts) > 1 {
				email := strings.TrimSpace(strings.Split(emailParts[1], "\n")[0])
				if email == c.LastEmail {
					// Try to find the instructor name before the email
					instructorParts := strings.Split(response, "Instructor:")
					if len(instructorParts) > 1 {
						instructor := strings.TrimSpace(strings.Split(instructorParts[1], "\n")[0])
						c.LastInstructor = instructor
					}
				}
			}
		}
	}
}

// GetContextualQuery modifies the query based on the conversation context
func (c *ConversationContext) GetContextualQuery(query string) string {
	// Only use context for pronouns if no specific name is mentioned
	lowerQuery := strings.ToLower(query)
	if (strings.Contains(lowerQuery, "his") || strings.Contains(lowerQuery, "her")) &&
		!strings.Contains(lowerQuery, "what is") &&
		!strings.Contains(lowerQuery, "who is") &&
		!strings.Contains(lowerQuery, "show me") {
		if c.LastInstructor != "" {
			query = strings.Replace(query, "his", c.LastInstructor+"'s", -1)
			query = strings.Replace(query, "her", c.LastInstructor+"'s", -1)
		}
	}

	// Handle follow-up questions about the last course
	if strings.Contains(lowerQuery, "it") && c.LastCourse != "" {
		query = strings.Replace(query, "it", c.LastCourse, -1)
	}

	// Handle email queries with pronouns only
	if strings.Contains(lowerQuery, "email") &&
		(strings.Contains(lowerQuery, "his") || strings.Contains(lowerQuery, "her")) &&
		c.LastInstructor != "" {
		query = "What is " + c.LastInstructor + "'s email address?"
	}

	// Handle course number queries
	if strings.Contains(lowerQuery, "this course") && c.LastSubject != "" && c.LastCourseNum != "" {
		query = fmt.Sprintf("What is %s %s?", c.LastSubject, c.LastCourseNum)
	}

	return query
}

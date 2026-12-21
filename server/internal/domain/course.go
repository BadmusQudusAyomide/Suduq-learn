package domain

import (
	"fmt"
	"regexp"
	"strings"
)

type Course struct { ID, OwnerUserID, Code, Title, Status string }
var courseCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9 ._-]{1,19}$`)

func AssertCourseOwner(course *Course, userID string) error { if course == nil || course.OwnerUserID != userID { return fmt.Errorf("COURSE_FORBIDDEN") }; return nil }
func CanAccessPersonalData(ownerID, requesterID string) bool { return ownerID == requesterID }
func NormalizeCourseCode(code string) (string, error) { value := strings.ToUpper(strings.TrimSpace(code)); if !courseCodePattern.MatchString(value) { return "", fmt.Errorf("COURSE_CODE_INVALID") }; return value, nil }
func ValidateCourse(code, title string, creditUnits *int) error { if strings.TrimSpace(code) == "" { return fmt.Errorf("COURSE_CODE_REQUIRED") }; if len(strings.TrimSpace(title)) < 2 { return fmt.Errorf("COURSE_TITLE_REQUIRED") }; if creditUnits != nil && (*creditUnits < 1 || *creditUnits > 30) { return fmt.Errorf("CREDIT_UNITS_INVALID") }; return nil }

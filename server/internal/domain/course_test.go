package domain

import "testing"

func TestCourseOwnership(t *testing.T) { owner := &Course{ID: "course-1", OwnerUserID: "alice", Code: "CSC 301", Title: "Operating Systems", Status: "active"}; if err := AssertCourseOwner(owner, "alice"); err != nil { t.Fatal(err) }; if err := AssertCourseOwner(owner, "bob"); err == nil || err.Error() != "COURSE_FORBIDDEN" { t.Fatalf("expected owner denial, got %v", err) }; if err := AssertCourseOwner(nil, "bob"); err == nil { t.Fatal("missing course must be denied") } }
func TestDuplicateCodesAreIndependent(t *testing.T) { courses := []*Course{{ID: "a", OwnerUserID: "alice", Code: "CSC 301"}, {ID: "b", OwnerUserID: "bob", Code: "CSC 301"}}; if err := AssertCourseOwner(courses[0], "bob"); err == nil { t.Fatal("cross-owner access must fail") }; if err := AssertCourseOwner(courses[1], "bob"); err != nil { t.Fatal(err) } }
func TestCourseCodeNormalization(t *testing.T) { value, err := NormalizeCourseCode(" csc 301 "); if err != nil || value != "CSC 301" { t.Fatalf("unexpected code: %q %v", value, err) } }

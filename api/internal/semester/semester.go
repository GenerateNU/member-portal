package semester

import "github.com/danielgtaylor/huma/v2"

type Semester string

const (
	Spring Semester = "spring"
	Fall   Semester = "fall"
)

// InYearOrder runs from the first semester of a calendar year to the last.
var InYearOrder = []Semester{Spring, Fall}

func (Semester) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, sem := range InYearOrder {
		s.Enum = append(s.Enum, string(sem))
	}
	return s
}

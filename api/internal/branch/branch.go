package branch

import "github.com/danielgtaylor/huma/v2"

type Branch string

const (
	Hardware   Branch = "hardware"
	Software   Branch = "software"
	Data       Branch = "data"
	Games      Branch = "games"
	Management Branch = "management"
)

var List = []Branch{Hardware, Software, Data, Games, Management}

func (Branch) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, b := range List {
		s.Enum = append(s.Enum, string(b))
	}
	return s
}

package catalog

// Definition describes either a primary skill or an addon skill.
type Definition struct {
	Name               string
	EinoSkill          string
	Description        string
	Prompt             string
	ToolStrategy       []string
	OutputRequirements []string
	Keywords           []string
	Priority           int
	Addon              bool
}

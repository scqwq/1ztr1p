package catalog

type ReferenceDefinition struct {
	Name        string
	Title       string
	Description string
	File        string
	Keywords    []string
}

type Definition struct {
	Name               string
	EinoSkill          string
	Description        string
	Prompt             string
	ToolStrategy       []string
	OutputRequirements []string
	Keywords           []string
	Priority           int
	References         []ReferenceDefinition
}

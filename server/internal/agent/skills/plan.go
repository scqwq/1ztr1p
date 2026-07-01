package skill

// PlannedSkill is the Eino-facing skill reference derived from one business skill definition.
type PlannedSkill struct {
	BusinessName string
	EinoName     string
	Role         string
	Description  string
}

// ExecutionPlan is the business-to-Eino mapping result used by the executor.
type ExecutionPlan struct {
	LeadPrimary PlannedSkill
	Skills      []PlannedSkill
}

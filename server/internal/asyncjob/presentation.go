package asyncjob

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

const PresentationSchemaVersion = "async_plan_v1"

type AsyncPlanPresentation struct {
	SchemaVersion    string                        `json:"presentation_schema_version"`
	PlanType         string                        `json:"plan_type"`
	Title            string                        `json:"title"`
	Summary          string                        `json:"summary"`
	Notices          []PresentationNotice          `json:"notices"`
	TicketOptions    []PresentationTicketOption    `json:"ticket_options"`
	TimelineSections []PresentationTimelineSection `json:"timeline_sections"`
	SourceStatus     *PresentationSourceStatus     `json:"source_status,omitempty"`
}

type PresentationNotice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tone  string `json:"tone,omitempty"`
}

type PresentationSourceStatus struct {
	LiveDataAvailable bool   `json:"live_data_available"`
	Description       string `json:"description"`
	UpdatedAt         string `json:"updated_at,omitempty"`
}

type PresentationTicketOption struct {
	ID                  string                  `json:"id"`
	Label               string                  `json:"label"`
	RecommendationLevel string                  `json:"recommendation_level,omitempty"`
	RouteSummary        string                  `json:"route_summary"`
	EstimatedPrice      string                  `json:"estimated_price,omitempty"`
	EstimatedDuration   string                  `json:"estimated_duration,omitempty"`
	TransferCount       int                     `json:"transfer_count"`
	Reliability         string                  `json:"reliability,omitempty"`
	Risks               []string                `json:"risks,omitempty"`
	Legs                []PresentationTicketLeg `json:"legs,omitempty"`
}

type PresentationTicketLeg struct {
	From        string `json:"from"`
	To          string `json:"to"`
	TrainNumber string `json:"train_number,omitempty"`
	DepartAt    string `json:"depart_at,omitempty"`
	ArriveAt    string `json:"arrive_at,omitempty"`
	Seat        string `json:"seat,omitempty"`
	Price       string `json:"price,omitempty"`
}

type PresentationTimelineSection struct {
	Title    string                     `json:"title"`
	Subtitle string                     `json:"subtitle,omitempty"`
	Items    []PresentationTimelineItem `json:"items"`
}

type PresentationTimelineItem struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Icon     string `json:"icon,omitempty"`
}

var (
	planPresentationFencePattern = regexp.MustCompile("(?is)```(?:json\\s+)?plan_presentation\\s*(\\{.*?\\})\\s*```")
	toolStatusPattern            = regexp.MustCompile(`(?i)(mcp|tool|validate_ticket_plan|write_plan|search_direct_tickets|find_split_ticket_plans|工具|调用|状态|数据不可用|不可用声明|无法访问|实时票源|source_status)`)
)

func BuildAsyncPresentation(result string) *AsyncPlanPresentation {
	raw, ok := extractPlanPresentationJSON(result)
	if !ok {
		return nil
	}
	presentation, err := parsePlanPresentation(raw)
	if err != nil {
		return invalidPresentation()
	}
	return presentation
}

func StripPlanPresentationBlocks(result string) string {
	return strings.TrimSpace(planPresentationFencePattern.ReplaceAllString(result, ""))
}

func extractPlanPresentationJSON(result string) ([]byte, bool) {
	match := planPresentationFencePattern.FindStringSubmatch(result)
	if len(match) < 2 {
		return nil, false
	}
	return []byte(strings.TrimSpace(match[1])), true
}

func parsePlanPresentation(raw []byte) (*AsyncPlanPresentation, error) {
	var presentation AsyncPlanPresentation
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&presentation); err != nil {
		return nil, err
	}
	if err := validatePresentation(presentation); err != nil {
		return nil, err
	}
	return &presentation, nil
}

func validatePresentation(p AsyncPlanPresentation) error {
	if p.SchemaVersion != PresentationSchemaVersion {
		return errors.New("invalid presentation schema version")
	}
	if strings.TrimSpace(p.PlanType) == "" {
		return errors.New("presentation plan_type is required")
	}
	if strings.TrimSpace(p.Title) == "" {
		return errors.New("presentation title is required")
	}
	for _, notice := range p.Notices {
		if strings.TrimSpace(notice.Title) == "" || strings.TrimSpace(notice.Body) == "" {
			return errors.New("presentation notice title and body are required")
		}
	}
	for _, option := range p.TicketOptions {
		if err := validateTicketOption(option); err != nil {
			return err
		}
	}
	for _, section := range p.TimelineSections {
		if strings.TrimSpace(section.Title) == "" {
			return errors.New("timeline section title is required")
		}
	}
	return nil
}

func validateTicketOption(option PresentationTicketOption) error {
	if strings.TrimSpace(option.ID) == "" {
		return errors.New("ticket option id is required")
	}
	if strings.TrimSpace(option.Label) == "" {
		return errors.New("ticket option label is required")
	}
	if strings.TrimSpace(option.RouteSummary) == "" {
		return errors.New("ticket option route_summary is required")
	}
	values := []string{
		option.ID,
		option.Label,
		option.RecommendationLevel,
		option.RouteSummary,
		option.EstimatedPrice,
		option.EstimatedDuration,
		option.Reliability,
	}
	values = append(values, option.Risks...)
	for _, leg := range option.Legs {
		values = append(values, leg.From, leg.To, leg.TrainNumber, leg.DepartAt, leg.ArriveAt, leg.Seat, leg.Price)
	}
	for _, value := range values {
		if toolStatusPattern.MatchString(value) {
			return errors.New("ticket option contains tool/status text")
		}
	}
	return nil
}

func invalidPresentation() *AsyncPlanPresentation {
	return &AsyncPlanPresentation{
		SchemaVersion: PresentationSchemaVersion,
		PlanType:      "unknown",
		Title:         "规划结果",
		Summary:       "结果已生成，但结构化数据未通过校验。",
		Notices: []PresentationNotice{
			{
				Title: "结果结构化失败",
				Body:  "本次结果没有生成合法的计划数据结构，请重新生成或稍后再试。",
				Tone:  "warning",
			},
		},
		TicketOptions:    []PresentationTicketOption{},
		TimelineSections: []PresentationTimelineSection{},
		SourceStatus: &PresentationSourceStatus{
			LiveDataAvailable: false,
			Description:       "结构化计划数据不可用。",
		},
	}
}

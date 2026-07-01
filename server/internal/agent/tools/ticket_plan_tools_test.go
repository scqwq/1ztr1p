package tools

import (
	"context"
	"testing"
)

func TestFindSplitTicketPlansReturnsParetoPlan(t *testing.T) {
	result, err := FindSplitTicketPlans(context.Background(), FindSplitTicketPlansParams{
		Origin:      "北京",
		Destination: "上海",
		TravelDate:  "2026-07-01",
		Constraints: TicketPlanConstraints{
			Origin:             "北京",
			Destination:        "上海",
			TravelDate:         "2026-07-01",
			MaxTransfers:       1,
			MaxBudgetCNY:       600,
			MinTransferMinutes: 20,
			MaxTransferMinutes: 180,
		},
		CandidateTickets: []TicketOption{
			{TrainNo: "G1", From: "北京", To: "上海", DepartAt: "08:00", ArriveAt: "13:00", SeatType: "二等座", PriceCNY: 650, Available: true},
			{TrainNo: "G2", From: "北京", To: "南京", DepartAt: "08:30", ArriveAt: "12:00", SeatType: "二等座", PriceCNY: 360, Available: true},
			{TrainNo: "G3", From: "南京", To: "上海", DepartAt: "12:40", ArriveAt: "14:00", SeatType: "二等座", PriceCNY: 120, Available: true},
		},
		Limit: 3,
	})
	if err != nil {
		t.Fatalf("FindSplitTicketPlans() error = %v", err)
	}
	if ok, _ := result["ok"].(bool); !ok {
		t.Fatalf("FindSplitTicketPlans() ok = %v, want true", result["ok"])
	}
	plans, ok := result["plans"].([]TicketPlan)
	if !ok {
		t.Fatalf("plans type = %T, want []TicketPlan", result["plans"])
	}
	if len(plans) != 1 {
		t.Fatalf("len(plans) = %d, want 1", len(plans))
	}
	if plans[0].TransferCount != 1 {
		t.Fatalf("TransferCount = %d, want 1", plans[0].TransferCount)
	}
	if plans[0].TotalPriceCNY != 480 {
		t.Fatalf("TotalPriceCNY = %v, want 480", plans[0].TotalPriceCNY)
	}
}

func TestValidateTicketPlanRejectsUnsafeTransfer(t *testing.T) {
	result, err := ValidateTicketPlan(context.Background(), ValidateTicketPlanParams{
		Constraints: TicketPlanConstraints{
			Origin:             "北京",
			Destination:        "上海",
			TravelDate:         "2026-07-01",
			MaxTransfers:       1,
			MinTransferMinutes: 20,
		},
		Plan: TicketPlan{Legs: []TicketOption{
			{TrainNo: "G2", From: "北京", To: "南京", DepartAt: "08:30", ArriveAt: "12:00", SeatType: "二等座", PriceCNY: 360, Available: true},
			{TrainNo: "G3", From: "南京", To: "上海", DepartAt: "12:05", ArriveAt: "14:00", SeatType: "二等座", PriceCNY: 120, Available: true},
		}},
	})
	if err != nil {
		t.Fatalf("ValidateTicketPlan() error = %v", err)
	}
	if valid, _ := result["valid"].(bool); valid {
		t.Fatal("ValidateTicketPlan() valid = true, want false")
	}
	issues, ok := result["issues"].([]ticketPlanIssue)
	if !ok {
		t.Fatalf("issues type = %T, want []ticketPlanIssue", result["issues"])
	}
	if len(issues) == 0 || issues[0].Code != "unsafe_transfer_window" {
		t.Fatalf("issues = %#v, want unsafe_transfer_window", issues)
	}
}

func TestSearchDirectTicketsRequestsSourceWhenCandidatesMissing(t *testing.T) {
	result, err := SearchDirectTickets(context.Background(), SearchDirectTicketsParams{
		Origin:      "北京",
		Destination: "上海",
		TravelDate:  "2026-07-01",
	})
	if err != nil {
		t.Fatalf("SearchDirectTickets() error = %v", err)
	}
	if ok, _ := result["ok"].(bool); ok {
		t.Fatal("SearchDirectTickets() ok = true, want false")
	}
	if code, _ := result["code"].(string); code != "ticket_source_required" {
		t.Fatalf("code = %q, want ticket_source_required", code)
	}
}

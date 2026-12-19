package apidoc

import (
	"github.com/aimmetal-tech/1ztrip/server/internal/api/handler"
	"github.com/aimmetal-tech/1ztrip/server/internal/constants"
	"github.com/aimmetal-tech/1ztrip/server/internal/journey"
)

var _ = handler.AssistInput{}

type WorkspaceView struct {
	Record   journey.Record    `json:"record"`
	Proposal *journey.Proposal `json:"proposal,omitempty"`
}
type WorkspaceRecordResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    journey.Record    `json:"data"`
}
type WorkspaceCityConflictResponse struct {
	ErrCode constants.ErrCode   `json:"errcode"`
	ErrMsg  string              `json:"errmsg"`
	Data    journey.VisitReview `json:"data"`
}
type WorkspaceViewResponse struct {
	ErrCode constants.ErrCode `json:"errcode"`
	ErrMsg  string            `json:"errmsg"`
	Data    WorkspaceView     `json:"data"`
}
type WorkspaceMessageResponse struct {
	ErrCode constants.ErrCode     `json:"errcode"`
	ErrMsg  string                `json:"errmsg"`
	Data    handler.PlanningReply `json:"data"`
}

// @Summary Load the selected itinerary and pending proposal
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Success 200 {object} apidoc.WorkspaceViewResponse
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id} [get]
func WorkspaceRead() {}

// @Summary Save a manual revision of an itinerary
// @Description Activity stops may include a known address and short notes for the city timeline.
// @Description Set city_save.visit_id to run the same visit checks as city assistance before saving. A 422 response includes conflicts. The user can explicitly acknowledge them with city_save.allow_conflicts to keep a draft at the same revision.
// @Description A visit may contain dated lodgings and per-date baggage plans. Null lodgings preserves the legacy single-location representation. An empty array clears it.
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Param request body handler.WorkspaceInput true "Request"
// @Success 200 {object} apidoc.WorkspaceRecordResponse
// @Failure 422 {object} apidoc.WorkspaceCityConflictResponse
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id} [put]
func WorkspaceSave() {}

// @Summary Discuss an itinerary, plan one visit, search a segment with AI or aggregate all segments
// @Description City reviews can report station and baggage pickup deadlines and lodging-transfer estimates. Route assistance receives relevant access points only when door is enabled.
// @Description Use chat for an itinerary proposal, city with visit_id and optional message for a scoped review, route with segment_id and preferences for pre-search refinement, or all to query saved segments without a model. Set respect_form to lock visit.explicit_fields or preferences.explicit_fields. City responses report city_applied and city_locked. Route responses report search.applied. Only confirm applies a proposal.
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Param request body handler.AssistInput true "Request"
// @Success 200 {object} apidoc.WorkspaceMessageResponse
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id}/assist [post]
func WorkspaceAssist() {}

// @Summary Apply the reviewed revision, up to five writes per account per two minutes
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Param request body handler.ConfirmInput true "Request"
// @Success 200 {object} apidoc.WorkspaceRecordResponse
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id}/confirm [post]
func WorkspaceConfirm() {}

// @Summary Discard a pending revision
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Param request body handler.ConfirmInput true "Request"
// @Success 200 {object} object
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id}/cancel [post]
func WorkspaceCancel() {}

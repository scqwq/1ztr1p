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
// @Tags journeys
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Owned itinerary UUID or new"
// @Param request body handler.WorkspaceInput true "Request"
// @Success 200 {object} apidoc.WorkspaceRecordResponse
// @Failure 400,401,404,409,429 {object} apidoc.ErrorResponse
// @Router /agent/workspaces/{id} [put]
func WorkspaceSave() {}

// @Summary Discuss an itinerary, plan one visit, search a segment with AI or aggregate all segments
// @Description Use chat for an itinerary proposal, city with visit_id for a scoped review, route with segment_id and preferences for pre-search refinement, or all to query saved segments without a model. For route searches, respect_form locks preferences.explicit_fields. The search.applied request reports the effective constraints, including ordered leg_windows and extended_stay when relevant. Only confirm applies a proposal.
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

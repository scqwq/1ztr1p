package apidoc

import "github.com/aimmetal-tech/1ztrip/server/internal/journey"

var _ = journey.Request{}

// JourneyCities documents the public planning city catalog.
// @Summary List journey cities
// @Tags journeys
// @Produce json
// @Success 200 {object} apidoc.JourneyCitiesResponse
// @Router /app/journey-cities [get]
func JourneyCities() {}

// JourneySearch documents the provider-backed planner.
// @Summary Compare direct, transfer, or multi-city journeys
// @Description Queries available rail and flight MCP sources. Returns ranked offers, query time and partial-source warnings. The transfer polygon filters connection cities by their centers.
// @Tags journeys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body journey.Request true "Route and travel dates"
// @Success 200 {object} apidoc.JourneySearchResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 502 {object} apidoc.ErrorResponse
// @Router /agent/journeys/search [post]
func JourneySearch() {}

// SavedJourneyList documents an account's saved journeys.
// @Summary List saved journeys
// @Tags journeys
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} apidoc.SavedJourneyListResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /agent/journeys [get]
func SavedJourneyList() {}

// SaveJourney documents creation of a saved journey.
// @Summary Save a journey
// @Tags journeys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body journey.Request true "Journey draft"
// @Success 201 {object} apidoc.SavedJourneyResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /agent/journeys [post]
func SaveJourney() {}

// UpdateJourney documents replacement of an owned journey draft.
// @Summary Update a saved journey
// @Tags journeys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Saved journey UUID"
// @Param request body journey.Request true "Journey draft"
// @Success 200 {object} apidoc.SavedJourneyResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Failure 404 {object} apidoc.ErrorResponse
// @Router /agent/journeys/{id} [put]
func UpdateJourney() {}

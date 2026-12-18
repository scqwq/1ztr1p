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
// @Description available_seats groups quoted inventory by rail and flight before seat filtering and cheapest-quote selection. It describes the queried source rows only.
// @Description rail_notices covers rail travel dates outside the regular presale period. References come from recent queried dates, carry no inventory or price, and cannot be selected as quotes.
// @Description Deterministic search with no LLM. Applies seat and fare constraints, up to two connections and a city-center polygon. Returns ranked recommendations, category counts and an owner-bound five-minute snapshot when results exist. Counts cover the searched range only.
// @Description leg_windows specifies one ordered clock window per ride. extended_stay allows up to 24 hours at a required via city. Ordinary connections retain the six-hour cap.
// @Description Flight leg fare_fen includes base_fare_fen, tax_fen and fuel_fee_fen. All amounts are in CNY fen.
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

// JourneyPage reads a previous direct or transfer search without contacting providers.
// @Summary Read ten ranked offers from one category
// @Description Flight price components, when available, are included in the quoted total.
// @Tags journeys
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body journey.PageRequest true "Snapshot, category and one-based page"
// @Success 200 {object} apidoc.JourneyPageResponse
// @Failure 400 {object} apidoc.ErrorResponse
// @Failure 401 {object} apidoc.ErrorResponse
// @Router /agent/journeys/search/page [post]
func JourneyPage() {}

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

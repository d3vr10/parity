package api

import (
	"encoding/json"
	"net/http"

	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
)

func interestsToJSON(in []*profilesv1.UserInterest) []map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(in))
	for _, it := range in {
		if it == nil {
			continue
		}
		tier := "into"
		if it.GetTier() == profilesv1.InterestTier_INTEREST_TIER_LOVE {
			tier = "love"
		}
		out = append(out, map[string]any{"topic_id": it.GetTopicId(), "tier": tier})
	}
	return out
}

func preferencesToJSON(p *profilesv1.UserPreferences) map[string]any {
	if p == nil {
		return nil
	}
	return map[string]any{
		"catalog_version":   p.GetCatalogVersion(),
		"primary_intent":    p.GetPrimaryIntent(),
		"secondary_intents": p.GetSecondaryIntents(),
		"topics":            p.GetTopics(),
		"interests":         interestsToJSON(p.GetInterests()),
		"languages":         p.GetLanguages(),
		"match_with":        p.GetMatchWith(),
		"gender":            p.GetGender(),
		"needs_onboarding":  p.GetNeedsOnboarding(),
	}
}

type userInterestBody struct {
	TopicID string `json:"topic_id"`
	Tier    string `json:"tier"`
}

func (h *Handler) getMePreferences(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Profiles.GetPreferences(r.Context(), &profilesv1.GetPreferencesRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preferences": preferencesToJSON(resp.GetPreferences())})
}

func (h *Handler) putMePreferences(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		CatalogVersion   int32              `json:"catalog_version"`
		PrimaryIntent    string             `json:"primary_intent"`
		SecondaryIntents []string           `json:"secondary_intents"`
		Topics           []string           `json:"topics"`
		Interests        []userInterestBody `json:"interests"`
		Languages        []string           `json:"languages"`
		MatchWith        string             `json:"match_with"`
		Gender           string             `json:"gender"`
		NeedsOnboarding  *bool              `json:"needs_onboarding"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	protoPrefs := &profilesv1.UserPreferences{
		CatalogVersion:   body.CatalogVersion,
		PrimaryIntent:    body.PrimaryIntent,
		SecondaryIntents: body.SecondaryIntents,
		Topics:           body.Topics,
		Languages:        body.Languages,
		MatchWith:        body.MatchWith,
		Gender:           body.Gender,
	}
	if body.NeedsOnboarding != nil {
		protoPrefs.NeedsOnboarding = *body.NeedsOnboarding
	}
	for _, it := range body.Interests {
		if it.TopicID == "" {
			continue
		}
		tier := profilesv1.InterestTier_INTEREST_TIER_INTO
		if it.Tier == "love" {
			tier = profilesv1.InterestTier_INTEREST_TIER_LOVE
		}
		protoPrefs.Interests = append(protoPrefs.Interests, &profilesv1.UserInterest{
			TopicId: it.TopicID,
			Tier:    tier,
		})
	}
	resp, err := h.Profiles.UpdatePreferences(r.Context(), &profilesv1.UpdatePreferencesRequest{
		UserId:      userID,
		Preferences: protoPrefs,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preferences": preferencesToJSON(resp.GetPreferences())})
}

func (h *Handler) getPreferencesCatalog(w http.ResponseWriter, r *http.Request) {
	resp, err := h.Profiles.GetPreferencesCatalog(r.Context(), &profilesv1.GetPreferencesCatalogRequest{})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	c := resp.GetCatalog()
	if c == nil {
		writeJSON(w, http.StatusOK, map[string]any{"catalog": map[string]any{}})
		return
	}
	intents := make([]map[string]any, 0, len(c.GetIntents()))
	for _, it := range c.GetIntents() {
		intents = append(intents, map[string]any{
			"id":          it.GetId(),
			"label":       it.GetLabel(),
			"dating_type": it.GetDatingType(),
		})
	}
	topics := make([]map[string]any, 0, len(c.GetTopics()))
	for _, t := range c.GetTopics() {
		topics = append(topics, map[string]any{
			"id":         t.GetId(),
			"label":      t.GetLabel(),
			"group_name": t.GetGroupName(),
		})
	}
	opt := func(opts []*profilesv1.PreferencesCatalogOption) []map[string]any {
		out := make([]map[string]any, 0, len(opts))
		for _, o := range opts {
			out = append(out, map[string]any{"id": o.GetId(), "label": o.GetLabel()})
		}
		return out
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"catalog": map[string]any{
			"version":    c.GetVersion(),
			"intents":    intents,
			"topics":     topics,
			"genders":    opt(c.GetGenders()),
			"match_with": opt(c.GetMatchWith()),
			"languages":  opt(c.GetLanguages()),
		},
	})
}
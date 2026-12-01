package api

import (
	"bytes"
	"encoding/json"

	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

// EvaluateJSON is the transport-neutral entry point used by the WASM build
// and the HTTP API: JSON household in, JSON response (or {"error"}) out.
func EvaluateJSON(in []byte, set *params.Set) string {
	var h HouseholdInput
	dec := json.NewDecoder(bytes.NewReader(in))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&h); err != nil {
		return errorJSON(err)
	}
	resp, err := Evaluate(h, set)
	if err != nil {
		return errorJSON(err)
	}
	b, err := json.Marshal(resp)
	if err != nil {
		return errorJSON(err)
	}
	return string(b)
}

func errorJSON(err error) string {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return string(b)
}

// MetaInfo describes what the engine knows, for building the UI.
type MetaInfo struct {
	Years             []int    `json:"years"`
	RulesLastVerified string   `json:"rules_last_verified"`
	Municipalities    []string `json:"municipalities"`
	Benefits          []string `json:"benefits"`
}

// Meta returns engine metadata for the latest year.
func Meta(set *params.Set) MetaInfo {
	years := set.Years()
	y, _ := set.ForYear(years[len(years)-1])
	m := MetaInfo{Years: years, RulesLastVerified: y.LastVerified(), Municipalities: y.LookupRows("porta65.rmr")}
	for _, b := range KnownBenefits {
		m.Benefits = append(m.Benefits, string(b))
	}
	return m
}

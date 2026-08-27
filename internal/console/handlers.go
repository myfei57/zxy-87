package console

import (
	"encoding/json"
	"net/http"

	"gasturbine/internal/comp"
)

type unitRequest struct {
	Unit string `json:"unit"`
}

type pressureRequest struct {
	Unit     string `json:"unit"`
	Pressure int    `json:"pressure"`
}

type valveRequest struct {
	Unit     string `json:"unit"`
	Position int    `json:"position"`
}

type sampleRequest struct {
	Unit string `json:"unit"`
	Temp int    `json:"temp"`
}

type persistRequest struct {
	Unit     string `json:"unit"`
	Stage    string `json:"stage"`
	Load     int    `json:"load"`
	RotorRPM int    `json:"rotorRpm"`
}

type recalibrateRequest struct {
	Unit   string            `json:"unit"`
	Points []comp.CurvePoint `json:"points"`
}

type arbiterRequest struct {
	Unit       string `json:"unit"`
	Governor   int    `json:"governor"`
	Protection int    `json:"protection"`
}

type latchRequest struct {
	Unit   string `json:"unit"`
	Reason string `json:"reason"`
}

type tankRequest struct {
	Unit  string `json:"unit"`
	Level int    `json:"level"`
}

type rpmRequest struct {
	Unit string `json:"unit"`
	RPM  int    `json:"rpm"`
}

type loadRequest struct {
	Unit string `json:"unit"`
	Load int    `json:"load"`
}

type restoreRequest struct {
	Data map[string]string `json:"data"`
}

type transactRequest struct {
	Pairs map[string]string `json:"pairs"`
}

type stageRequest struct {
	Unit  string `json:"unit"`
	Stage string `json:"stage"`
}

type countRequest struct {
	Unit  string `json:"unit"`
	Count int    `json:"count"`
}

type labelRequest struct {
	Unit  string `json:"unit"`
	Label string `json:"label"`
}

type flameRequest struct {
	Unit     string `json:"unit"`
	Detected bool   `json:"detected"`
}

type windowRequest struct {
	Unit    string `json:"unit"`
	Seconds int    `json:"seconds"`
}

type voltageRequest struct {
	Unit  string `json:"unit"`
	Volts int    `json:"volts"`
}

type setpointRequest struct {
	Unit  string `json:"unit"`
	Value int    `json:"value"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readJSON(r *http.Request, target any) error {
	return json.NewDecoder(r.Body).Decode(target)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

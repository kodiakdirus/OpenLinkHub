package server

import (
	"OpenLinkHub/src/application/lighting"
	"OpenLinkHub/src/cluster"
	"OpenLinkHub/src/server/contractv1"
	"encoding/json"
	"io"
	"net/http"
)

var apiV1Scene = lighting.SceneService{Driver: cluster.SceneAdapter{}}

func getClusterScene(w http.ResponseWriter, r *http.Request) {
	state, err := apiV1Scene.Driver.Scene()
	if err != nil {
		http.Error(w, "Cluster settings are unavailable; refresh after the current operation.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(contractv1.Wrap("cluster-scene", state.Revision, state))
}
func putClusterScene(w http.ResponseWriter, r *http.Request) {
	if apiV1Runtime.State().Lease != nil {
		http.Error(w, "End identification before changing lighting.", http.StatusConflict)
		return
	}
	var command lighting.SceneCommand
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&command); err != nil {
		http.Error(w, "Invalid Cluster scene command", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "Expected one command", http.StatusBadRequest)
		return
	}
	result := apiV1Scene.Apply(r.Context(), command)
	code := http.StatusOK
	switch result.Status {
	case "invalid":
		code = http.StatusBadRequest
	case "stale-revision", "busy":
		code = http.StatusConflict
	case "unavailable":
		code = http.StatusUnprocessableEntity
	case "timeout":
		code = http.StatusGatewayTimeout
	case "unverified", "saved-unverified", "failed-restored":
		code = http.StatusServiceUnavailable
	}
	revision := uint64(0)
	if result.State != nil {
		revision = result.State.Revision
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(contractv1.Wrap("cluster-scene-result", revision, result))
}

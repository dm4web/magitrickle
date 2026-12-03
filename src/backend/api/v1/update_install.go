package v1

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"magitrickle/api/utils"
	"magitrickle/constant"
)

type installStatus struct {
	Supported bool   `json:"supported"`
	State     string `json:"state"`
	Target    string `json:"target,omitempty"`
	Phase     string `json:"phase,omitempty"`
	Current   string `json:"currentVersion"`
}

var errUpdateRunning = errors.New("an update is already running")

func (h *Handler) UpdateInstallStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	utils.WriteJson(w, http.StatusOK, readInstallStatus())
}

func (h *Handler) InstallUpdate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !installSupported() {
		utils.WriteError(w, http.StatusNotImplemented, "Entware update is unavailable")
		return
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" || r.Header.Get("X-Magitrickle-Update") != "1" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		utils.WriteError(w, http.StatusForbidden, "invalid update request")
		return
	}
	var body struct {
		Version string `json:"version"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || decoder.Decode(new(any)) != io.EOF {
		utils.WriteError(w, http.StatusBadRequest, "invalid update version")
		return
	}
	if _, err := strconv.ParseUint(body.Version, 10, 64); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid update version")
		return
	}
	release, err := h.updates.check(r.Context(), constant.Version)
	if err != nil {
		utils.WriteError(w, http.StatusBadGateway, "failed to check Neo update feed")
		return
	}
	if !release.Available || release.LatestVersion != body.Version {
		utils.WriteError(w, http.StatusConflict, "requested version is no longer the latest update")
		return
	}
	if err := startInstall(body.Version); err != nil {
		if errors.Is(err, errUpdateRunning) {
			utils.WriteError(w, http.StatusConflict, err.Error())
		} else {
			utils.WriteError(w, http.StatusInternalServerError, "could not start Entware update")
		}
		return
	}
	utils.WriteJson(w, http.StatusAccepted, installStatus{Supported: true, State: "running", Target: body.Version, Phase: "refresh", Current: constant.Version})
}

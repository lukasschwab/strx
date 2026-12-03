package main

import (
	"net/http"
	"runtime/debug"
)

const versionAlias = "version"

type versionInfo struct {
	Go       string            `json:"go"`
	Path     string            `json:"path"`
	Settings map[string]string `json:"settings"`
}

func readVersion() (versionInfo, bool) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return versionInfo{}, false
	}
	version := versionInfo{
		Go:       info.GoVersion,
		Path:     info.Path,
		Settings: make(map[string]string, len(info.Settings)),
	}
	for _, setting := range info.Settings {
		version.Settings[setting.Key] = setting.Value
	}
	return version, true
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	info, ok := readVersion()
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "build information unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

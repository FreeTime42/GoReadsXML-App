package appxml

import "net/http"

func (s *Server) registerSteamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/steam/status", s.handleSteamStatus)
	mux.HandleFunc("POST /api/steam/sync", s.handleSteamSync)
}

func (s *Server) handleSteamStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, GetSteamStatus(resolveProjectRoot()))
}

func (s *Server) handleSteamSync(w http.ResponseWriter, r *http.Request) {
	if err := StartSteamCatalogSync(r.Context(), resolveProjectRoot()); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

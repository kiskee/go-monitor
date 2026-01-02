package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func setupAPI() *mux.Router {
	r := mux.NewRouter()

	// Add CORS middleware to all routes
	r.Use(corsMiddleware)

	// WebSocket routes
	r.HandleFunc("/ws", handleWebSocket)
	r.HandleFunc("/public/ws", handlePublicWebSocket)

	// Auth routes (public)
	r.HandleFunc("/auth/register", register).Methods("POST", "OPTIONS")
	r.HandleFunc("/auth/login", login).Methods("POST", "OPTIONS")

	// Public endpoints (no auth required)
	r.HandleFunc("/public/health", getPublicHealthStatus).Methods("GET", "OPTIONS")
	r.HandleFunc("/public/endpoints", getPublicEndpointsHandler).Methods("GET", "OPTIONS")

	// Protected routes
	r.HandleFunc("/health", authMiddleware(getHealthStatus)).Methods("GET", "OPTIONS")
	r.HandleFunc("/health/{id}", authMiddleware(getEndpointHealth)).Methods("GET", "OPTIONS")
	r.HandleFunc("/endpoints", authMiddleware(getEndpoints)).Methods("GET", "OPTIONS")
	r.HandleFunc("/endpoints", authMiddleware(addEndpoint)).Methods("POST", "OPTIONS")
	r.HandleFunc("/endpoints/{id}", authMiddleware(deleteEndpoint)).Methods("DELETE", "OPTIONS")

	// User management (protected)
	r.HandleFunc("/users", authMiddleware(getUsers)).Methods("GET", "OPTIONS")
	r.HandleFunc("/users/{username}", authMiddleware(deleteUser)).Methods("DELETE", "OPTIONS")

	return r
}

func getHealthStatus(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	statuses := make(map[string]HealthCheck)
	for _, endpoint := range GetEndpoints() {
		if endpoint.Active {
			statuses[endpoint.ID] = checkEndpoint(endpoint)
		}
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    statuses,
	})
}

func getEndpointHealth(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id := vars["id"]

	endpoint := GetEndpointByID(id)
	if endpoint == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Endpoint not found",
		})
		return
	}

	health := checkEndpoint(endpoint)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    health,
	})
}

func getEndpoints(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	claims := r.Context().Value("user").(*Claims)
	endpoints, err := GetUserEndpoints(claims.UserID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Error fetching endpoints",
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    endpoints,
	})
}

func addEndpoint(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	claims := r.Context().Value("user").(*Claims)

	var req struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		URL      string `json:"url"`
		Interval string `json:"interval"`
		Active   bool   `json:"active"`
		IsPublic bool   `json:"is_public"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Invalid JSON",
		})
		return
	}

	if req.ID == "" || req.URL == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "ID and URL are required",
		})
		return
	}

	interval := 30 * time.Second
	if req.Interval != "" {
		if d, err := time.ParseDuration(req.Interval); err == nil {
			interval = d
		}
	}

	userID := &claims.UserID
	// Los endpoints públicos también mantienen el user_id del creador

	endpoint := &Endpoint{
		ID:       req.ID,
		Name:     req.Name,
		URL:      req.URL,
		Interval: interval,
		Active:   req.Active,
		IsPublic: req.IsPublic,
		UserID:   userID,
	}

	log.Printf("🔄 Creando endpoint: %s (is_public: %t, user_id: %d)", req.ID, req.IsPublic, claims.UserID)

	if AddEndpoint(endpoint) {
		go BroadcastEndpointUpdate(endpoint, "added")
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Data:    endpoint,
		})
	} else {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Endpoint already exists",
		})
	}
}

func deleteEndpoint(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id := vars["id"]

	if RemoveEndpoint(id) {
		go BroadcastEndpointUpdate(&Endpoint{ID: id}, "removed")
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
		})
	} else {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Endpoint not found",
		})
	}
}

func StartAPI(port string) {
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	router := setupAPI()
	http.ListenAndServe(port, router)
}
func getPublicHealthStatus(w http.ResponseWriter, r *http.Request) {
	EnableCORS(w)
	w.Header().Set("Content-Type", "application/json")

	endpoints, err := GetPublicEndpoints()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Error fetching public endpoints",
		})
		return
	}

	statuses := make(map[string]HealthCheck)
	for _, endpoint := range endpoints {
		if endpoint.Active {
			statuses[endpoint.ID] = checkEndpoint(endpoint)
		}
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    statuses,
	})
}

func getPublicEndpointsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	endpoints, err := GetPublicEndpoints()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "Error fetching public endpoints",
		})
		return
	}

	// Debug: log what endpoints are being returned as public
	log.Printf("🔍 Endpoints públicos encontrados: %d", len(endpoints))
	for _, ep := range endpoints {
		log.Printf("  - %s (is_public: %t, user_id: %v)", ep.ID, ep.IsPublic, ep.UserID)
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    endpoints,
	})
}

func EnableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		EnableCORS(w)

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

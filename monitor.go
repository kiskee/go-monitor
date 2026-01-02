package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type Endpoint struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	URL      string        `json:"url"`
	Interval time.Duration `json:"interval"`
	Active   bool          `json:"active"`
	IsPublic bool          `json:"is_public"`
	UserID   *int          `json:"user_id,omitempty"`
}

type HealthCheck struct {
	EndpointID   string        `json:"endpoint_id"`
	Status       string        `json:"status"`
	ResponseTime time.Duration `json:"response_time"`
	StatusCode   int           `json:"status_code"`
	Error        string        `json:"error,omitempty"`
	CheckedAt    time.Time     `json:"checked_at"`
}

var (
	endpoints = make(map[string]*Endpoint)
	mu        sync.RWMutex
	monitors  = make(map[string]chan bool)
)

func checkEndpoint(endpoint *Endpoint) HealthCheck {
	start := time.Now()
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(endpoint.URL)
	responseTime := time.Since(start)
	
	result := HealthCheck{
		EndpointID:   endpoint.ID,
		ResponseTime: responseTime,
		CheckedAt:    time.Now(),
	}
	
	if err != nil {
		result.Status = "DOWN"
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()
	
	result.StatusCode = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.Status = "UP"
	} else {
		result.Status = "DOWN"
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	
	return result
}

func monitorEndpoint(endpoint *Endpoint) {
	ticker := time.NewTicker(endpoint.Interval)
	defer ticker.Stop()
	
	log.Printf("🔍 Iniciando monitoreo de %s cada %v", endpoint.Name, endpoint.Interval)
	
	for range ticker.C {
		result := checkEndpoint(endpoint)
		
		status := "✅"
		if result.Status == "DOWN" {
			status = "❌"
		}
		
		log.Printf("%s %s | %s | %v | HTTP %d", 
			status, endpoint.Name, result.Status, result.ResponseTime, result.StatusCode)
		
		if result.Error != "" {
			log.Printf("   Error: %s", result.Error)
		}
	}
}

func GetEndpoints() []*Endpoint {
	mu.RLock()
	defer mu.RUnlock()
	
	result := make([]*Endpoint, 0, len(endpoints))
	for _, ep := range endpoints {
		result = append(result, ep)
	}
	return result
}

func GetEndpointByID(id string) *Endpoint {
	mu.RLock()
	defer mu.RUnlock()
	return endpoints[id]
}

func AddEndpoint(endpoint *Endpoint) bool {
	mu.Lock()
	defer mu.Unlock()
	
	if _, exists := endpoints[endpoint.ID]; exists {
		return false
	}
	
	// Guardar en DB
	if err := SaveEndpointToDB(endpoint); err != nil {
		log.Printf("Error saving endpoint to DB: %v", err)
		return false
	}
	
	endpoints[endpoint.ID] = endpoint
	if endpoint.Active {
		stopCh := make(chan bool)
		monitors[endpoint.ID] = stopCh
		go monitorEndpointWithStop(endpoint, stopCh)
	}
	return true
}

func RemoveEndpoint(id string) bool {
	mu.Lock()
	defer mu.Unlock()
	
	if _, exists := endpoints[id]; !exists {
		return false
	}
	
	// Eliminar de DB
	if err := DeleteEndpointFromDB(id); err != nil {
		log.Printf("Error deleting endpoint from DB: %v", err)
		return false
	}
	
	if stopCh, monitoring := monitors[id]; monitoring {
		close(stopCh)
		delete(monitors, id)
	}
	delete(endpoints, id)
	return true
}

func monitorEndpointWithStop(endpoint *Endpoint, stopCh chan bool) {
	ticker := time.NewTicker(endpoint.Interval)
	defer ticker.Stop()
	
	log.Printf("🔍 Iniciando monitoreo de %s cada %v", endpoint.Name, endpoint.Interval)
	
	for {
		select {
		case <-stopCh:
			log.Printf("⏹️ Deteniendo monitoreo de %s", endpoint.Name)
			return
		case <-ticker.C:
			result := checkEndpoint(endpoint)
			
			// Guardar resultado en DB
			go SaveHealthCheck(result)
			
			// Broadcast via WebSocket
			go BroadcastHealthCheck(result)
			
			status := "✅"
			if result.Status == "DOWN" {
				status = "❌"
			}
			
			log.Printf("%s %s | %s | %v | HTTP %d", 
				status, endpoint.Name, result.Status, result.ResponseTime, result.StatusCode)
			
			if result.Error != "" {
				log.Printf("   Error: %s", result.Error)
			}
		}
	}
}

func StartMonitoring() {
	InitDB()
	
	// Iniciar WebSocket Hub
	go wsHub.run()
	
	log.Println("🚀 Iniciando Health Monitor...")
	
	// Cargar endpoints desde DB
	dbEndpoints := LoadEndpointsFromDB()
	for _, endpoint := range dbEndpoints {
		AddEndpoint(endpoint)
	}
	
	go func() {
		log.Println("🌐 API REST iniciada en http://localhost:8080")
		log.Println("🔌 WebSocket disponible en ws://localhost:8080/ws")
		log.Println("🔌 WebSocket público en ws://localhost:8080/public/ws")
		StartAPI("8080")
	}()
	
	select {}
}
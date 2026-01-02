package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func InitDB() {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "monitor")
	password := getEnv("DB_PASSWORD", "monitor123")
	dbname := getEnv("DB_NAME", "healthmonitor")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port, dbname)
	
	var err error
	db, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	
	if err = db.Ping(context.Background()); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	
	log.Println("📊 Conectado a PostgreSQL")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func LoadEndpointsFromDB() []*Endpoint {
	rows, err := db.Query(context.Background(), 
		"SELECT id, name, url, interval_seconds, active, is_public, user_id FROM endpoints WHERE active = true")
	if err != nil {
		log.Printf("Error loading endpoints: %v", err)
		return nil
	}
	defer rows.Close()

	var endpoints []*Endpoint
	for rows.Next() {
		var ep Endpoint
		var intervalSecs int
		err := rows.Scan(&ep.ID, &ep.Name, &ep.URL, &intervalSecs, &ep.Active, &ep.IsPublic, &ep.UserID)
		if err != nil {
			log.Printf("Error scanning endpoint: %v", err)
			continue
		}
		ep.Interval = time.Duration(intervalSecs) * time.Second
		endpoints = append(endpoints, &ep)
	}
	
	return endpoints
}

func SaveEndpointToDB(endpoint *Endpoint) error {
	_, err := db.Exec(context.Background(),
		"INSERT INTO endpoints (id, name, url, interval_seconds, active, is_public, user_id) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (id) DO UPDATE SET name=$2, url=$3, interval_seconds=$4, active=$5, is_public=$6, user_id=$7",
		endpoint.ID, endpoint.Name, endpoint.URL, int(endpoint.Interval.Seconds()), endpoint.Active, endpoint.IsPublic, endpoint.UserID)
	return err
}

func DeleteEndpointFromDB(id string) error {
	_, err := db.Exec(context.Background(), "DELETE FROM endpoints WHERE id = $1", id)
	return err
}

func SaveHealthCheck(check HealthCheck) {
	_, err := db.Exec(context.Background(),
		"INSERT INTO health_checks (endpoint_id, status, response_time_ms, status_code, error_message, checked_at) VALUES ($1, $2, $3, $4, $5, $6)",
		check.EndpointID, check.Status, check.ResponseTime.Milliseconds(), check.StatusCode, check.Error, check.CheckedAt)
	if err != nil {
		log.Printf("Error saving health check: %v", err)
	}
}

func CreateUser(user *User) error {
	err := db.QueryRow(context.Background(),
		"INSERT INTO users (username, email, password, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
		user.Username, user.Email, user.Password, user.Role).Scan(&user.ID, &user.CreatedAt)
	return err
}

func GetUserByUsername(username string) (*User, error) {
	user := &User{}
	err := db.QueryRow(context.Background(),
		"SELECT id, username, email, password, role, created_at FROM users WHERE username = $1",
		username).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role, &user.CreatedAt)
	return user, err
}

func GetAllUsers() ([]*User, error) {
	rows, err := db.Query(context.Background(),
		"SELECT id, username, email, role, created_at FROM users ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt)
		if err != nil {
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

func DeleteUserByUsername(username string) error {
	_, err := db.Exec(context.Background(), "DELETE FROM users WHERE username = $1", username)
	return err
}
func GetUserEndpoints(userID int) ([]*Endpoint, error) {
	rows, err := db.Query(context.Background(),
		"SELECT id, name, url, interval_seconds, active, is_public, user_id FROM endpoints WHERE user_id = $1 AND active = true",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []*Endpoint
	for rows.Next() {
		var ep Endpoint
		var intervalSecs int
		err := rows.Scan(&ep.ID, &ep.Name, &ep.URL, &intervalSecs, &ep.Active, &ep.IsPublic, &ep.UserID)
		if err != nil {
			continue
		}
		ep.Interval = time.Duration(intervalSecs) * time.Second
		endpoints = append(endpoints, &ep)
	}
	return endpoints, nil
}

func GetPublicEndpoints() ([]*Endpoint, error) {
	rows, err := db.Query(context.Background(),
		"SELECT id, name, url, interval_seconds, active, is_public, user_id FROM endpoints WHERE is_public = true AND active = true")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []*Endpoint
	for rows.Next() {
		var ep Endpoint
		var intervalSecs int
		err := rows.Scan(&ep.ID, &ep.Name, &ep.URL, &intervalSecs, &ep.Active, &ep.IsPublic, &ep.UserID)
		if err != nil {
			continue
		}
		ep.Interval = time.Duration(intervalSecs) * time.Second
		endpoints = append(endpoints, &ep)
	}
	return endpoints, nil
}
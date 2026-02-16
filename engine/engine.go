package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

// Engine manages the database connection and ensures thread safety [cite: 26]
type Engine struct {
	db *sql.DB
	mu sync.Mutex
}

// NewEngine creates the database and the 'steps' table [cite: 29]
func NewEngine(dbPath string) (*Engine, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Create table if it doesn't exist
	query := `
	CREATE TABLE IF NOT EXISTS steps (
		workflow_id TEXT,
		step_key TEXT,
		status TEXT,
		output TEXT,
		PRIMARY KEY (workflow_id, step_key)
	);`
	
	if _, err := db.Exec(query); err != nil {
		return nil, err
	}

	return &Engine{db: db}, nil
}

// Step is the generic function that checks the DB before running [cite: 22]
func Step[T any](ctx context.Context, e *Engine, workflowID string, stepID string, fn func() (T, error)) (T, error) {
	// 1. Check if step is already done (Memoization) 
	var outputJSON string
	var status string
	
	row := e.db.QueryRowContext(ctx, "SELECT output, status FROM steps WHERE workflow_id = ? AND step_key = ?", workflowID, stepID)
	err := row.Scan(&outputJSON, &status)
	
	if err == nil && status == "COMPLETED" {
		var result T
		json.Unmarshal([]byte(outputJSON), &result)
		fmt.Printf("⏩ [Skipped] Step '%s' already done. Loaded from DB.\n", stepID)
		return result, nil
	}

	// 2. Run the function if not done
	fmt.Printf("▶️ [Running] Step '%s'...\n", stepID)
	result, fnErr := fn()
	if fnErr != nil {
		return result, fnErr
	}

	// 3. Save result to DB (Persistence) [cite: 33]
	bytes, _ := json.Marshal(result)

	e.mu.Lock()
	defer e.mu.Unlock()
	
	_, err = e.db.ExecContext(ctx, 
		"INSERT OR REPLACE INTO steps (workflow_id, step_key, status, output) VALUES (?, ?, ?, ?)", 
		workflowID, stepID, "COMPLETED", string(bytes))
	
	if err != nil {
		return result, fmt.Errorf("failed to save to DB: %w", err)
	}

	return result, nil
}
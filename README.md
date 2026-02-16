# Durable Execution Engine

## Overview
This project implements a durable execution engine in Go. It ensures that if a workflow crashes, it resumes from the last completed step instead of restarting from scratch.

## Components
* **Engine**: Uses SQLite to persist step results.
* **Concurrency**: Uses `errgroup` to run steps in parallel safely.
* **Step Primitive**: A generic function that checks the DB before executing logic.

## How to Run
1. `go run main.go` (Normal run)
2. `CRASH=1 go run main.go` (Simulate crash)

package main

import (
	"context"
	"durable-engine/engine"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/sync/errgroup"
)

type Employee struct {
	Name string
	Role string
}

func main() {
	// Initialize the engine (creates a file named workflow.db)
	eng, err := engine.NewEngine("./workflow.db")
	if err != nil {
		log.Fatal(err)
	}

	// This ID tracks this specific run. In a real app, this changes per user.
	workflowID := "onboarding-employee-001" 
	ctx := context.Background()

	fmt.Println("--- Starting Employee Onboarding ---")

	// --- Step 1: Create Record (Sequential) [cite: 40] ---
	emp, err := engine.Step(ctx, eng, workflowID, "create-record", func() (Employee, error) {
		time.Sleep(1 * time.Second)
		return Employee{Name: "John Doe", Role: "Engineer"}, nil
	})
	if err != nil { log.Fatal(err) }

	// --- Step 2 & 3: Parallel Execution [cite: 41] ---
	g, _ := errgroup.WithContext(ctx)

	// Task A: Laptop
	g.Go(func() error {
		_, err := engine.Step(ctx, eng, workflowID, "provision-laptop", func() (string, error) {
			time.Sleep(2 * time.Second)
			return "MacBook Pro", nil
		})
		return err
	})

	// Task B: Access (This is where we simulate a crash!)
	g.Go(func() error {
		_, err := engine.Step(ctx, eng, workflowID, "provision-access", func() (string, error) {
			time.Sleep(2 * time.Second)
			
			// CHECK FOR CRASH FLAG
			if os.Getenv("CRASH") == "1" {
				fmt.Println("💥 SYSTEM CRASHED! Power loss... 💥")
				os.Exit(1)
			}
			
			return "VPN Access Granted", nil
		})
		return err
	})

	// Wait for both parallel steps to finish
	if err := g.Wait(); err != nil {
		log.Fatal(err)
	}

	// --- Step 4: Welcome Email [cite: 42] ---
	_, err = engine.Step(ctx, eng, workflowID, "send-email", func() (bool, error) {
		fmt.Printf("📧 Sending welcome email to %s...\n", emp.Name)
		return true, nil
	})

	fmt.Println("✅ Onboarding Complete!")
}
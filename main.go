package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"bufio"

	"github.com/abolfazlalz/bernard-cli-helper/internal/ai/ollama"
	"github.com/abolfazlalz/bernard-cli-helper/internal/policy"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	client := ollama.NewClient("http://localhost:11434", "gpt-oss:120b-cloud")
	planner := ollama.NewPlanner(client)

	var input string
	if len(os.Args) > 1 {
		input = strings.Join(os.Args[1:], " ")
	} else {
		fmt.Print("Enter your request: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			input = scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			log.Fatalf("failed to read input: %v", err)
		}
	}

	plan, err := planner.Plan(ctx, input)
	if err != nil {
		log.Fatalf("plan error: %v", err)
	}

	if err := policy.ValidateScript(plan.Script); err != nil {
		log.Fatalf("policy validation failed: %v", err)
	}

	// Display a concise, human‑friendly summary of the plan
	fmt.Println("=== Plan Summary ===")
	fmt.Printf("Summary: %s\n", plan.Summary)
	fmt.Printf("Risk: %s (requires confirmation: %t)\n", plan.Risk, plan.RequiresConfirmation)
	fmt.Printf("Targets: %s\n", plan.TargetsHint)
	fmt.Println("\n--- Generated Script ---")
	fmt.Println(plan.Script)

	// If the plan is low risk, execute the generated script safely.
	if strings.ToLower(plan.Risk) == "low" {
		// Write script to a temporary file.
		tmpFile, err := os.CreateTemp("", "fleet_script_*.sh")
		if err != nil {
			log.Fatalf("failed to create temp script file: %v", err)
		}
		defer os.Remove(tmpFile.Name())
		// Ensure script has a shebang; if missing, add one.
		scriptContent := plan.Script
		if !strings.HasPrefix(strings.TrimSpace(scriptContent), "#!/") {
			scriptContent = "#!/bin/bash\n" + scriptContent
		}
		if _, err := tmpFile.WriteString(scriptContent); err != nil {
			log.Fatalf("failed to write script: %v", err)
		}
		tmpFile.Chmod(0755)
		tmpFile.Close()

		// Execute the script.
		cmd := exec.CommandContext(context.Background(), "bash", tmpFile.Name())
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &errBuf
		if err := cmd.Run(); err != nil {
			log.Printf("script execution error: %v, stderr: %s", err, errBuf.String())
		} else {
			fmt.Printf("\nScript output:\n%s\n", outBuf.String())
			// Generate an AI summary of the script output.
			summary, sumErr := planner.Summarize(ctx, outBuf.String())
			if sumErr != nil {
				log.Printf("summary generation error: %v", sumErr)
			} else {
				fmt.Printf("\nAI Summary of operation:\n%s\n", summary)
			}
		}
	} else {
		log.Printf("Plan risk is '%s'; not executing script.", plan.Risk)
	}
}

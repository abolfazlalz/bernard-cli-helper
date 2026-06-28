# Fleet Ollama Example

A minimal Go example that connects a Fleet-like automation workflow to Ollama.

## Features
- Ollama chat client
- Planner interface
- Structured JSON plan generation
- Simple policy validation for dangerous commands

## Run

1. Start Ollama
2. Pull a model, for example:
   ```bash
   ollama pull llama3.1
   ```
3. Run the example:
   ```bash
   go run .
   ```

By default it connects to:
- Base URL: `http://localhost:11434`
- Model: `llama3.1`

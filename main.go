package main

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Println("Usage: retrylens <topology.yaml> [--json]")
		fmt.Println("Detect cascading failure risks in microservice retry/timeout configs.")
		os.Exit(0)
	}
	topo, err := LoadTopology(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	risks := Analyze(topo)
	jsonOut := len(os.Args) > 2 && os.Args[2] == "--json"
	if jsonOut {
		out := map[string]interface{}{"services": len(topo.Services), "risks": risks}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
	} else {
		printReport(topo, risks)
	}
	for _, r := range risks {
		if r.Severity == "CRITICAL" {
			os.Exit(2)
		}
	}
}

func printReport(topo Topology, risks []Risk) {
	fmt.Printf("RetryLens — %d services analyzed\n\n", len(topo.Services))
	for _, r := range risks {
		tag := "[WARN]"
		if r.Severity == "CRITICAL" {
			tag = "[CRIT]"
		}
		fmt.Printf("  %s %s\n        %s\n\n", tag, r.Rule, r.Message)
	}
	if len(risks) == 0 {
		fmt.Println("  All clear — no cascading failure risks detected.")
	}
}

func LoadTopology(path string) (Topology, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Topology{}, err
	}
	var topo Topology
	return topo, yaml.Unmarshal(data, &topo)
}

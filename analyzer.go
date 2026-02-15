package main

import "fmt"

type ServiceConfig struct {
	Name           string   `yaml:"name" json:"name"`
	Timeout        string   `yaml:"timeout" json:"timeout"`
	Retries        int      `yaml:"retries" json:"retries"`
	PerTryTimeout  string   `yaml:"perTryTimeout" json:"perTryTimeout"`
	CircuitBreaker bool     `yaml:"circuitBreaker" json:"circuitBreaker"`
	Calls          []string `yaml:"calls" json:"calls"`
	TimeoutMs      int64    `yaml:"-" json:"-"`
	PerTryMs       int64    `yaml:"-" json:"-"`
}

type Topology struct {
	Services []ServiceConfig `yaml:"services"`
}

type Risk struct {
	Severity string   `json:"severity"`
	Rule     string   `json:"rule"`
	Message  string   `json:"message"`
	Services []string `json:"services"`
}

func Analyze(topo Topology) []Risk {
	svcMap := map[string]*ServiceConfig{}
	for i := range topo.Services {
		s := &topo.Services[i]
		s.TimeoutMs = parseDurationMs(s.Timeout)
		s.PerTryMs = parseDurationMs(s.PerTryTimeout)
		svcMap[s.Name] = s
	}
	var risks []Risk
	for _, svc := range topo.Services {
		if svc.Retries > 1 && !svc.CircuitBreaker {
			risks = append(risks, Risk{"WARNING", "MISSING_CIRCUIT_BREAKER",
				fmt.Sprintf("%s has %d retries but no circuit breaker", svc.Name, svc.Retries),
				[]string{svc.Name}})
		}
		for _, dep := range svc.Calls {
			ds := svcMap[dep]
			if ds == nil {
				continue
			}
			total := maxInt(svc.Retries, 1) * maxInt(ds.Retries, 1)
			if total > 9 {
				risks = append(risks, Risk{"CRITICAL", "RETRY_STORM",
					fmt.Sprintf("%s->%s amplification %dx (>9)", svc.Name, dep, total),
					[]string{svc.Name, dep}})
			} else if total > 4 {
				risks = append(risks, Risk{"WARNING", "RETRY_AMPLIFICATION",
					fmt.Sprintf("%s->%s amplification %dx", svc.Name, dep, total),
					[]string{svc.Name, dep}})
			}
			if svc.TimeoutMs > 0 && ds.Retries > 0 && ds.PerTryMs > 0 {
				budget := int64(ds.Retries) * ds.PerTryMs
				if budget > svc.TimeoutMs {
					risks = append(risks, Risk{"CRITICAL", "TIMEOUT_MISMATCH",
						fmt.Sprintf("%s timeout(%s) < %s retry budget(%dms)", svc.Name, svc.Timeout, dep, budget),
						[]string{svc.Name, dep}})
				}
			}
		}
	}
	return risks
}

func parseDurationMs(s string) int64 {
	var v int64
	if n, _ := fmt.Sscanf(s, "%dms", &v); n == 1 {
		return v
	}
	if n, _ := fmt.Sscanf(s, "%ds", &v); n == 1 {
		return v * 1000
	}
	return 0
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

# RetryLens

Microservice retry / timeout / circuit-breaker topology analyzer.  
Detect cascading failure risks **before** deployment.

## The Problem

Service A retries 3× → Service B retries 3× = **9× load amplification** during outages.  
Add one more hop → **27×**. This is how retry storms take down entire platforms.

RetryLens statically analyzes your service topology and catches:

- **Retry Storms** — multiplicative retry amplification across call chains
- **Timeout Mismatches** — caller timeout < downstream retry budget
- **Missing Circuit Breakers** — retries without breakers = guaranteed cascade

## 🚀 Quick Start

```bash
go install github.com/retrylens/retrylens@latest
retrylens topology.yaml
```

### Example `topology.yaml`

```yaml
services:
  - name: api-gateway
    timeout: "10s"
    retries: 3
    circuitBreaker: false
    calls: [order-service]
  - name: order-service
    retries: 4
    perTryTimeout: "3s"
    circuitBreaker: false
    calls: [payment-service]
  - name: payment-service
    retries: 3
    perTryTimeout: "2s"
    circuitBreaker: true
    calls: []
```

```
$ retrylens topology.yaml

RetryLens — 3 services analyzed

  [CRIT] RETRY_STORM
        api-gateway->order-service amplification 12x (>9)

  [CRIT] RETRY_STORM
        order-service->payment-service amplification 12x (>9)

  [WARN] MISSING_CIRCUIT_BREAKER
        api-gateway has 3 retries but no circuit breaker
```

### CI/CD Integration

```bash
retrylens topology.yaml --json
# Exit code 2 on CRITICAL risks — fails your pipeline automatically
```

## 💰 Pricing

| Feature | Free | Pro $29/mo | Enterprise $149/mo |
|---|---|---|---|
| Topology YAML analysis | ✅ | ✅ | ✅ |
| Retry storm detection | ✅ | ✅ | ✅ |
| Timeout mismatch detection | ✅ | ✅ | ✅ |
| JSON output for CI/CD | ✅ | ✅ | ✅ |
| Auto-extract from Istio configs | ❌ | ✅ | ✅ |
| Auto-extract from K8s manifests | ❌ | ✅ | ✅ |
| gRPC / HTTP client code scanning | ❌ | ✅ | ✅ |
| Multi-cluster topology merge | ❌ | ❌ | ✅ |
| Slack / PagerDuty alerting | ❌ | ❌ | ✅ |
| SSO & audit log | ❌ | ❌ | ✅ |
| Priority support | ❌ | Email | Dedicated |

## 📊 Why Pay?

Manual topology YAML works for small setups. **Pro** auto-extracts retry, timeout, and circuit-breaker configs from live Istio VirtualServices, DestinationRules, and Kubernetes manifests — zero manual work, always in sync with production. One prevented retry-storm outage saves 10+ years of subscription cost.

## License

Core CLI: Apache-2.0 | Pro/Enterprise features: Commercial

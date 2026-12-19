# CloudOps Monitor

Go availability probes, Prometheus metrics and AWS cost planning.

```mermaid
flowchart LR
A["HTTP probe"] --> B["Concurrent metrics snapshot"] --> C["Prometheus"] --> D["Grafana"]
```

## Run and verify

Set TARGET to an approved endpoint and HOURLY_USD to its hourly rate. Run `go run .` and open http://localhost:9091/metrics on a private network. A failed probe sets probe_up to zero. GET /health checks monitor freshness independently. Redirects are disabled. Projected monthly spend uses 730 hours at a fixed rate. Actual AWS costs require provider billing data.

Import deploy/grafana.json into Grafana with Prometheus as the default source. The Terraform example uses the current Kubernetes context, an existing image, scrape annotations and an account-wide AWS budget alert at 80%. Review a plan with the five input variables before deploying. This repository has no automatic cloud deployment. Use `go test -bench . -benchmem` for the separate in-process handler benchmark.

```sh
go test -race ./...
```

## Local measurements

| Scenario | p50 ms | p95 ms | p99 ms |
|---|---:|---:|---:|
| GET /metrics | 1.1286 | 2.5805 | 3.054 |

Run `python benchmarks/http_load.py --port 9091` against the local service. The script warms up with 16 requests, runs 240 validated loopback requests with eight clients and measures 6041.28 requests/s in this run. The [sample log](benchmarks/local.json) records one local run with synthetic data. These numbers describe the measured workload only. Production capacity depends on traffic patterns, external calls and deployment resources.

# kube-auto-sizer

`kube-auto-sizer` is an automated Kubernetes Mutating Admission Webhook designed to dynamically optimize the resource footings of compute-heavy microservices and Machine Learning workloads. By intercepting pod lifecycles, it enforces runtime scaling configurations and dynamic baseline injection to safely reduce cloud spend by up to 25% without impacting execution latencies.

## Features
- **Dynamic Resource Mutation:** Automatically applies optimized CPU and Memory bounds if workloads step out of established structural guardrails.
- **Label-Driven Automation:** Zero cluster configuration drift. Workloads safely opt-in via simple decoupled labels (`kube-auto-sizer/enabled: "true"`).
- **Hardened for Enterprise Environments:** Multistage distroless runtime builds running over non-root UIDs, enforcing modern TLS 1.3 server suites.

## Architectural Flow
1. A resource creation request is issued to the Kubernetes cluster.
2. The K8s API server proxies the payload to `kube-auto-sizer` via TLS.
3. The server validates configurations, builds RFC 6902 JSON Patches, and returns the mutating payload back to control scheduling loops.

## Repository Layout
- `cmd/`: Process bootstrap and application configuration layers.
- `pkg/`: Core mutation algorithms and standalone unit tests.
- `deployment/`: Cloud-native manifest patterns (RBAC, Webhooks, Deployments).

## Getting Started

### Local Unit Validation
```bash
go test -v ./pkg/mutation/...
# go-example

A tiny Go HTTP service used to demonstrate ArgoCD GitOps on a local kind cluster.

- `GET /` — returns a hello string with the pod hostname.
- `GET /healthz` — returns `200 ok` (used by the readiness/liveness probes).

## Layout

- `main.go` — stdlib-only HTTP server on `:8080`.
- `Dockerfile` — multi-stage build (no host Go toolchain needed).
- `k8s/` — plain Kubernetes manifests (`Deployment` + `Service`) that ArgoCD applies.

## How it is deployed

ArgoCD (in the `sre-as-agent` repo) defines an `Application` that points at this
repo's `k8s/` directory and syncs it into the `go-example` namespace. ArgoCD
deploys the manifests only — the container image is built and pushed to the kind
registry separately:

```bash
# from the sre-as-agent repo
make go-example-image        # build + push localhost:5001/go-example:0.1.0
make argocd-app-go-example   # register the ArgoCD Application
```

Auto-sync watches git, not the registry, so when you change `main.go` rebuild
with a **new** image tag and bump the tag in `k8s/deployment.yaml` to trigger a
rollout.

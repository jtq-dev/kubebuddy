# kubeBuddy 🚀  
A single-binary Go CLI that helps you quickly inspect **Pods per namespace** in a Kubernetes cluster using your local **kubeconfig**.  
Built with **client-go** + **Cobra**, designed to be fast, readable, and easy to extend.

---

## Why kubeBuddy?
When you’re debugging or checking cluster status, you often just want:
- “Show me pods in this namespace”
- “Show me pods across all namespaces”
- “Give me something clean I can paste in a ticket”

kubeBuddy does that with a simple CLI UX.

---

## Features
- ✅ List pods in a namespace (default: `default`)
- ✅ List pods across all namespaces
- ✅ Uses your kubeconfig automatically (no special setup)
- ✅ Clean, readable output (name, status, node, age)
- ✅ Cobra command structure (easy to add new commands)
- ✅ Single-binary distribution mindset (great for tooling)

---

## Requirements
- Go **1.21+** (recommended)
- Access to a Kubernetes cluster
- A valid kubeconfig:
  - `~/.kube/config` (macOS/Linux)
  - `%USERPROFILE%\.kube\config` (Windows)

You can also point kubeBuddy at a kubeconfig using `--kubeconfig`.

---

## Install

### Option 1 — Clone + build locally
```bash
git clone https://github.com/jtq-dev/kubebuddy.git
cd kubebuddy
go mod tidy
go build -o kubebuddy .

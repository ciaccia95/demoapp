# DesoApp - Ultra Light Application

Demo completa che mostra **TUTTI** i concetti avanzati di Kubernetes con applicazione reale Go + PostgreSQL.

## Index

- [Architettura](#architettura)
- [Concetti](#concetti)
- [QuickStart](#quickstart)
- [Spiegazione](#spiegazione)
- [Testing](#testing)
- [Troubleshooting](#troubleshooting)

## Size Overview

- Final Docker image: ~36MB MB
- Compiled Go binary: ~7 MB

## Project Structure

```bash
desoapp/
├── main.go              # Go web application
├── Dockerfile           # Image build instructions
├── pod.yaml             # Single Pod definition
├── deployment.yaml      # Deployment definition (recommended)
├── service.yaml         # Service to expose the app
└── README.md            # This guide
```

## Architettura

```graph
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                       │
│                                                             │
│  ┌──────────────┐                                           │
│  │   Service    │                                           │
│  │ (NodePort)   │ ← Espone l'app all'esterno                │
│  │  :30080      │                                           │
│  └──────┬───────┘                                           │
│         │                                                   │
│  ┌──────▼──────────────────────────────────────┐            │
│  │         Deployment (3 replicas)             │            │
│  ├─────────────────────────────────────────────┤            │
│  │  ┌─────────┐  ┌─────────┐    ┌─────────┐    │            │
│  │  │ Pod 1   │  │ Pod 2   │    │ Pod 3   │    │            │
│  │  │         │  │         │    │         │    │            │
│  │  │ Init ✓  │  │ Init ✓  │    │ Init ✓  │    │            │
│  │  │ App     │  │ App     │    │ App     │    │            │
│  │  │ Hooks ✓ │  │ Hooks ✓ │    │ Hooks ✓ │    │            │
│  │  │ Probes✓ │  │ Probes✓ │    │ Probes✓ │    │            │
│  │  └────┬────┘  └────┬────┘    └────┬────┘    │            │
│  └───────┼────────────┼──────────────┼─────────┘            │
│          │            │              │                      │
│          └────────────┴──────────────┘                      │
│                       │                                     │
│                       ▼                                     │
│          ┌────────────────────────┐                         │
│          │  StatefulSet Postgres  │                         │
│          ├────────────────────────┤                         │
│          │  ┌──────────────────┐  │                         │
│          │  │  postgres-0      │  │                         │
│          │  │  Init Container  │  │                         │
│          │  │  Main Container  │  │                         │
│          │  │  PreStop Hook    │  │                         │
│          │  └────────┬─────────┘  │                         │
│          │           │            │                         │
│          │           ▼            │                         │
│          │  ┌──────────────────┐  │                         │
│          │  │ PersistentVolume │  │ ← Storage persistente   │
│          │  │     1Gi          │  │                         │
│          │  └──────────────────┘  │                         │
│          └────────────────────────┘                         │
│                                                             │
│  ConfigMap ──→ Configurazione                               │
│  Secret ─────→ Credenziali DB                               │
└─────────────────────────────────────────────────────────────┘
```

## Concetti

### Init Contianers

### Lifecycle Hooks

### Health Probe

### Liveness Probe

### Readiness Probe

### StatefulSet

### ConfigMaps & Secrets

### Downward API

## QuickStart

## Spiegazione

## Testing

## Troubleshooting

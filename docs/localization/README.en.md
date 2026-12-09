# Nexus

<p align="center">
  <img src="./docs/img/nexus-banner.png" alt="registry-homlab" width="100%">
</p>

Nexus is a personal cloud platform project that utilizes the resources of idle PCs to provide integrated management of storage and computing assets.

It aims to move beyond development environments that rely on a single machine by connecting resources from multiple devices into a unified platform, offering services for storage, containers, and registries.

Currently, the project is in the design and development phase, with a focus on the Controller Core, alongside Compute, Storage, and Registry services.


# 1. Web

# 2. Server

# 3. Infra

## 3.1 Docker

```md
# -------------------------------------------------------------------------------
# Dockerfile.dev
# -------------------------------------------------------------------------------
# Purpose:
# - local development
# - Docker Compose development environment [Option: `Development PC` --> `Laptop PC` = Context creation and use]
# - Kubernetes local test environment
#
# Notes:
# 1. This Dockerfile focuses on developer productivity, debugging, and
# And prioritize build verification.
#
# 2. Image reduction through multi-stage build, binary stripping,
# Optimization work for the operating environment, such as minimizing runtime, is
# Processed separately in Dockerfile.prod.
#
# 3. Environment variables and secrets are managed through external settings.
# Configure it to remain the same across all environments as much as possible.
#
# 4. Distribution and operation procedures are organized in separate documents.
# -------------------------------------------------------------------------------
```

## 3.2 Kubernetes

```md
# --------------------------------------------------------------------------------------------------------------
# Kubernetes Architectural Design
# --------------------------------------------------------------------------------------------------------------
# Common-ConfigMap   --> ConfigMap
# Common-Secret      --> Secret
# Common-Volume      --> ?
# --------------------------------------------------------------------------------------------------------------
# PostgreSQL         --> StatefulSet + PVC + Service + Job [Option: Initialization SQL scripts + Health check]
# Server Application --> Deployment + Service [Option: Health check]
# Web Application    --> Deployment + Service
# Core Controller    --> Deployment + PVC + Service + Job
# --------------------------------------------------------------------------------------------------------------
# Harbor                    --> StatefulSet + PVC + Service [Option: Initialization SQL scripts + Health check]
# GitHub Container Registry --> ?
# --------------------------------------------------------------------------------------------------------------
```

# 4. Contoller

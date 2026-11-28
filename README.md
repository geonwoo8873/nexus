# Registry HomeLab

<p align="center">
  <img src="./docs/img/registry-banner.png" alt="registry-homlab" width="100%">
</p>

# 1. Rust Web

# 2. Rust Server

# 3. Infra

## 3.1 Docker

```md
# ------------------------------------------------------------------------------
# Dockerfile.dev
# ------------------------------------------------------------------------------
# Purpose:
# - Local Development
# - Docker Compose Development Environment
# - Kubernetes Local Test Environment
#
# Notes:
# 1. This Dockerfile prioritizes developer productivity, debugging and
#    build validation over image size optimization.
#
# 2. Production-grade optimization such as aggressive multi-stage reduction,
#    binary stripping and runtime minimization is handled separately in
#    Dockerfile.prod.
#
# 3. Environment variables and secrets are managed through external
#    configuration and are intended to remain identical across environments
#    whenever possible.
#
# 4. Deployment and operational procedures are documented separately.
# ------------------------------------------------------------------------------
```

## 3.2 Kubernetes


# 4. Go Utility Tools

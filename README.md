# Nexus

<p align="center">
  <img src="./docs/img/nexus-banner.png" alt="registry-homlab" width="100%">
</p>

Nexus는 유휴 PC의 자원을 활용하여 스토리지와 컴퓨팅 리소스를 통합 관리하는 개인 클라우드 플랫폼 프로젝트입니다.

단일 장비에 의존하는 개발 환경에서 벗어나 여러 장비의 자원을 하나의 플랫폼으로 연결하고, 스토리지·컨테이너·레지스트리 서비스를 제공하는 것을 목표로 합니다.

현재 Controller Core를 중심으로 Compute, Storage, Registry 서비스를 설계 및 개발 중입니다.

---

Nexus is a personal cloud platform project that utilizes the resources of idle PCs to provide integrated management of storage and computing assets.

It aims to move beyond development environments that rely on a single machine by connecting resources from multiple devices into a unified platform, offering services for storage, containers, and registries.

Currently, the project is in the design and development phase, with a focus on the Controller Core, alongside Compute, Storage, and Registry services.


# 1. Web

# 2. Server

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

```yaml
#------------------------------------------------------------------------------------------------------
# Kubernetes Design Architecture
# This file defines the development environment for the project using Docker Compose.
# 
# PostgreSQL         --> statefulSet + PVC + Service + Job [Option: Init SQL Scripts + Health Check]
# Server Application --> Deployment + Service [Option: Health Check]
# Web Application    --> Deployment + Service
#------------------------------------------------------------------------------------------------------
```

## 3.2 Kubernetes


# 4. Contoller

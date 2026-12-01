# Nexus

<p align="center">
  <img src="./docs/img/nexus-banner.png" alt="registry-homlab" width="100%">
</p>

Nexus는 유휴 PC 자원을 활용하여 스토리지와 컴퓨팅 리소스를 분산 관리하는 개인 클라우드 플랫폼 프로젝트입니다. 단일 개발 PC에 의존하지 않고 여러 장비의 자원을 통합하여 보다 효율적인 개발 및 운영 환경을 구축하는 것을 목표로 합니다.

Nexus is a personal cloud platform designed to make use of idle computing resources. By connecting multiple machines, Nexus aims to provide distributed storage, container management, and resource orchestration in a lightweight homelab environment.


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

## 3.2 Kubernetes


# 4. Contoller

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
# 목적:
# - 로컬 개발
# - Docker Compose 개발 환경
# - Kubernetes 로컬 테스트 환경
#
# 참고 사항:
# 1. 본 Dockerfile은 이미지 크기 최적화보다 개발자 생산성, 디버깅,
#    그리고 빌드 검증에 우선순위를 둡니다.
#
# 2. 다중 단계(multi-stage) 빌드를 통한 이미지 축소, 바이너리 스트리핑,
#    런타임 최소화 등 운영 환경을 위한 최적화 작업은
#    Dockerfile.prod에서 별도로 처리합니다.
#
# 3. 환경 변수 및 비밀 정보(secrets)는 외부 설정을 통해 관리하며,
#    가능한 한 모든 환경에서 동일하게 유지되도록 구성합니다.
#
# 4. 배포 및 운영 절차는 별도의 문서로 정리되어 있습니다.
# ------------------------------------------------------------------------------
```

## 3.2 Kubernetes

```md
# --------------------------------------------------------------------------------------------------------------
# 쿠버네티스(Kubernetes) 설계 아키텍처
# --------------------------------------------------------------------------------------------------------------
# Common-ConfigMap   --> ConfigMap
# Common-Secret      --> Secret
# Common-Volume      --> ?
# --------------------------------------------------------------------------------------------------------------
# PostgreSQL         --> StatefulSet + PVC + Service + Job [Option: 초기화 SQL 스크립트 + 상태 확인(Health Check)]
# 서버 애플리케이션    --> Deployment + Service [Option: 상태 확인(Health Check)]
# 웹 애플리케이션      --> Deployment + Service
# Core Contoller     --> Deployment + Service 
# --------------------------------------------------------------------------------------------------------------
# Harbor             --> StatefulSet + PVC + Service [Option: Init SQL Scripts + Health Check]
# --------------------------------------------------------------------------------------------------------------
```

# 4. Contoller

# GitHub Actions

> [!WARNING]
> `https://blog.github.com/changelog/2026-12-08-dependabot-will-require-docker-v23-or-higher-ga/` 의 인용을 빌려 작성하자면 2027년 2월 1일부터 Dependabot 셀프 호스팅 러너는 Docker Engine 23.0.0 이상이 필수이며, 구버전 Docker 환경에서는 Dependabot 작업이 실패할 수 있으므로 사전 업그레이드가 필요합니다.


# 1. Trivy


# 2. Docker Image Build

```md
Path trigger --> Docker image builder [Option: Buildx] --> Image form container create --> Status check and remove resource
```

각 Web, Server, Contoller에서 발생하는 이벤트 [Push, PR] 트리거가 발견이 된다면, 이에 맞는 이미지를 빌드할 수 있도록 합니다. 이미지 태그는 최종 PR 기준 최근 Commit SHA-256을 베이스로 첫 번째 식별 데이터 글자로 부터 약 7자리 까지만 적용되도록 하여, 상대적인 쉬운 식별을 할 수 있도록 합니다.
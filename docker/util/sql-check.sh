#!/usr/bin/env bash

set -e

echo "Checking SQL Setup..."
# `-sSf`는 curl의 옵션으로, HTTP 요청 시 silent[s] 모드, 에러 발생 시 메시지 출력[S], 요청 실패 시 curl 실패[f]를 의미함
curl -sSf http://localhost:5432 >/dev/null

if [[ $? -ne 0 ]]; then
    echo "SQL Setup check failed."
    exit 1
fi

echo "SQL Setup check passed."
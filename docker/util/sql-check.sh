#!/usr/bin/env bash

set -e

echo "Checking SQL Setup..."
curl -sSf http://localhost:5432 >/dev/null

if [[ $? -ne 0 ]]; then
    echo "SQL Setup check failed."
    exit 1
fi

echo "SQL Setup check passed."
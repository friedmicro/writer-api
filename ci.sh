#!/usr/bin/env bash
set -euo pipefail

git clone --depth 1 http://git.friedmicro-lab.org/Homelab_Infra_Public/writer-api.git src
cd src
CGO_ENABLED=0 go build -o /writer-api .
cd ..
/tools/garage-upload.sh writerapi service /writer-api >/dev/null
./docker.sh writerapi service

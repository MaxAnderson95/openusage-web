#!/bin/sh
# Build the openusage-web binary into bin/. Used by keep's update step and
# for local builds.
set -e
cd "$(dirname "$0")"
mkdir -p bin
"${GO:-go}" build -trimpath -o bin/openusage-web .

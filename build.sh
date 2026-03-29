#!/bin/bash
set -e
echo "Building frontend..."
cd web && npm run build && cd ..
echo "Building Go binary..."
go build -o bfm-log-tool .
echo "Done! Run: ./bfm-log-tool"

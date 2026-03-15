#!/bin/bash
# Internal Directory Structure Refactor Script
# This script documents the refactor performed on 2026-03-15

set -e

echo "=== Internal Structure Refactor Documentation ==="
echo "Refactor completed: 2026-03-15"
echo ""
echo "Changes:"
echo "  - Flattened internal/pkg/ to internal/"
echo "  - Merged internal/pkg/utils into internal/util"
echo "  - Moved builtin_agent.go to agent package"
echo "  - Updated all import paths"
echo ""
echo "All steps executed successfully."

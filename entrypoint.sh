#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

usage() {
	cat <<'EOF'
Usage:
	./entrypoint.sh build
	./entrypoint.sh up
	./entrypoint.sh generate
	./entrypoint.sh seed
	./entrypoint.sh refresh-mv
	./entrypoint.sh warmup
	./entrypoint.sh all

Commands:
	build       Build docker-compose images
	up          Run docker-compose up -d
	generate    Generate faker data
	seed        Seed data into databases
	refresh-mv  Refresh materialized views
	warmup      Warmup cache
	all         Run full flow (build -> up -> generate -> seed -> refresh-mv -> warmup)
EOF
}

cmd="${1:-all}"

case "$cmd" in
	build)
		make docker-build
		;;
	up)
		make docker-up
		;;
	generate)
		make generate
		;;
	seed)
		make seed
		;;
	refresh-mv)
		make refresh-mv
		;;
	warmup)
		make warmup
		;;
	all)
		make bootstrap
		;;
	help|-h|--help)
		usage
		;;
	*)
		echo "Unknown command: $cmd"
		usage
		exit 1
		;;
esac

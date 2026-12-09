#!/usr/bin/env bash

#######################
##### maintenance #####
#######################

# Script to do general maintenance on a go module.
# Make sure to run this script from project's root

BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

logger_info() {
	echo -e "${BLUE}[INFO]${NC} $1" >&2
}
logger_error() {
	echo -e "${RED}[ERR]${NC} $1" >&2
}

validate_license() {
	logger_info ":: Validating LICENSE..."

	if command -v "go-licenses" >/dev/null 2>&1; then
		go-licenses check ./... \
			--disallowed_types=forbidden,restricted \
			--ignore=golang.org/x/sys
	else
		logger_info ":: go-licenses is not installed, skipping license check..."
	fi
}

if [[ ! -f "./go.mod" ]]; then
	logger_error ":: Not a Go module directory, exiting..."
	exit 1
else
	logger_info ":: Found go.mod !"
fi

if ! command -v "go" >/dev/null 2>&1; then
	logger_error ":: command not found: go"
	exit 1
else
	logger_info ":: Go is installed !"
fi

if [[ -f "./LICENSE" ]]; then
	validate_license
fi

if command -v "golangci-lint" >/dev/null 2>&1; then
	logger_info ":: Running golangci-lint..."
	golangci-lint run
fi

logger_info ":: Running gofmt..."
gofmt -w -e .

if command -v "gitleaks" >/dev/null 2>&1; then
	logger_info "Checking project integrity for potential leaked secrets..."
	gitleaks detect --source . --no-git=false
fi

#!/usr/bin/env bash

# SECTION: Path resolution
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)" || exit 1
APP_DIR="${SCRIPT_DIR}/../app/frontend"
LOG_DIR="${SCRIPT_DIR}/logs"
LOG_FILE="${LOG_DIR}/frontend.log"

# SECTION: Initialization
mkdir -p "${LOG_DIR}" || exit 1
: > "${LOG_FILE}" || exit 1
cd "${APP_DIR}" || exit 1

# SECTION: Result display
GREEN=$'\033[1;38;2;0;138;69m'
RED=$'\033[1;38;2;220;50;47m'
MUTED=$'\033[32m\033[2m'
RESET=$'\033[0m'

print_result() {
  local label="$1"
  local result="$2"
  local color="${GREEN}"

  if [[ "${result}" == FAIL* || "${result}" == "RED" ]]; then
    color="${RED}"
  fi

  printf '%-24s %s● %s%s\n' \
    "${label}" "${color}" "${result}" "${RESET}"
}

# SECTION: Check execution
run_check() {
  local label="$1"
  local script="$2"
  local output
  local exit_code
  local result="PASS"

  printf '\n--- npm run %s ---\n' \
    "${script}" >> "${LOG_FILE}" || exit 1

  output="$(npm run "${script}" 2>&1)"
  exit_code=$?

  if [[ ${exit_code} -ne 0 ]]; then
    result="FAIL"
    CHECK_RESULT="RED"
  fi

  printf '%s\nExit code: %s\nResult: %s\n' \
    "${output}" "${exit_code}" \
    "${result}" >> "${LOG_FILE}" || exit 1

  print_result "  ${label}" "${result}"
}

printf '=== Frontend Verification ===\n'

# SECTION: Check

CHECK_RESULT="GREEN"

# STEP: Prettier
run_check "Prettier" "check:prettier"

# STEP: svelte-check
run_check "svelte-check" "check:svelte"

# STEP: tsc
run_check "tsc" "check:tsc"

# STEP: ESLint
run_check "ESLint" "check:eslint"

# SECTION: Result
RESULT="${CHECK_RESULT}"
EXIT_CODE=0

if [[ "${RESULT}" == "RED" ]]; then
  EXIT_CODE=1
fi

printf '\nResult: %s\nExit code: %s\n' \
  "${RESULT}" "${EXIT_CODE}" >> "${LOG_FILE}" || exit 1

printf '\n'
print_result "Result" "${RESULT}"
printf '%sLog: %s%s\n' "${MUTED}" "${LOG_FILE}" "${RESET}"

exit "${EXIT_CODE}"

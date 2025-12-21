#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG_FILE="${ROOT_DIR}/data/config.conf"
MASTER_FILE="${ROOT_DIR}/data/master_config.json"

mkdir -p "${ROOT_DIR}/data"

COLOR_RESET='\033[0m'
COLOR_PRIMARY='\033[38;5;51m'
COLOR_ACCENT='\033[38;5;201m'
COLOR_INFO='\033[38;5;45m'
COLOR_WARN='\033[38;5;226m'
COLOR_SUCCESS='\033[38;5;82m'
COLOR_DIM='\033[2m'
COLOR_BOLD='\033[1m'

show_logo() {
  echo -e "${COLOR_PRIMARY}${COLOR_BOLD}╔════════════════════════════════════════╗${COLOR_RESET}"
  echo -e "${COLOR_PRIMARY}${COLOR_BOLD}║${COLOR_RESET}    ${COLOR_ACCENT}${COLOR_BOLD}MediaServer Setup Wizard${COLOR_RESET}    ${COLOR_PRIMARY}${COLOR_BOLD}║${COLOR_RESET}"
  echo -e "${COLOR_PRIMARY}${COLOR_BOLD}╚════════════════════════════════════════╝${COLOR_RESET}"
  echo ""
}

prompt() {
  local label="$1"
  local default="$2"
  local value
  read -r -p "$(echo -e "${COLOR_INFO}${label}${COLOR_RESET} [${default}]: ")" value
  if [[ -z "${value}" ]]; then
    value="${default}"
  fi
  printf "%s" "${value}"
}

confirm() {
  local label="$1"
  local default="$2"
  local value
  read -r -p "$(echo -e "${COLOR_INFO}${label}${COLOR_RESET} [${default}]: ")" value
  if [[ -z "${value}" ]]; then
    value="${default}"
  fi
  case "${value}" in
    y|Y|yes|YES) return 0 ;;
    *) return 1 ;;
  esac
}

require_port() {
  local label="$1"
  local default="$2"
  local value
  while true; do
    value="$(prompt "${label}" "${default}")"
    if [[ "${value}" =~ ^[0-9]+$ ]] && (( value > 0 && value <= 65535 )); then
      printf "%s" "${value}"
      return
    fi
    echo -e "${COLOR_WARN}Invalid port. Enter a number between 1 and 65535.${COLOR_RESET}"
  done
}

require_path() {
  local label="$1"
  local default="$2"
  local value
  while true; do
    value="$(prompt "${label}" "${default}")"
    if [[ -n "${value}" ]]; then
      printf "%s" "${value}"
      return
    fi
    echo -e "${COLOR_WARN}Path cannot be empty.${COLOR_RESET}"
  done
}

backup_if_exists() {
  local path="$1"
  if [[ -f "${path}" ]]; then
    local ts
    ts="$(date +%Y%m%d_%H%M%S)"
    cp "${path}" "${path}.bak.${ts}"
    echo -e "${COLOR_DIM}Backed up ${path} -> ${path}.bak.${ts}${COLOR_RESET}"
  fi
}

DEFAULT_MUSIC="${HOME}/Music"
DEFAULT_PICTURES="${HOME}/Pictures"
DEFAULT_VIDEOS="${HOME}/Videos"
DEFAULT_DOCUMENTS="${HOME}/Documents"
DEFAULT_PORT="8080"

show_logo
echo -e "${COLOR_DIM}This wizard creates ${CONFIG_FILE} and ${MASTER_FILE}.${COLOR_RESET}"
echo -e "${COLOR_DIM}Press Enter to accept defaults, or type a new value.${COLOR_RESET}\n"

echo -e "${COLOR_BOLD}Step 1:${COLOR_RESET} Core server settings"
echo -e "${COLOR_DIM}Choose the port for the web UI and API.${COLOR_RESET}"
SERVER_PORT="$(require_port "Server port" "${DEFAULT_PORT}")"

echo ""
echo -e "${COLOR_BOLD}Step 2:${COLOR_RESET} Media paths"
echo -e "${COLOR_DIM}These folders are used for browsing, uploads, and indexing.${COLOR_RESET}"
MUSIC_PATH="$(require_path "Music path" "${DEFAULT_MUSIC}")"
PICTURES_PATH="$(require_path "Pictures path" "${DEFAULT_PICTURES}")"
VIDEOS_PATH="$(require_path "Videos path" "${DEFAULT_VIDEOS}")"
DOCUMENTS_PATH="$(require_path "Documents path" "${DEFAULT_DOCUMENTS}")"

for path in "${MUSIC_PATH}" "${PICTURES_PATH}" "${VIDEOS_PATH}" "${DOCUMENTS_PATH}"; do
  if [[ ! -d "${path}" ]]; then
    echo -e "${COLOR_WARN}Directory not found:${COLOR_RESET} ${path}"
    if confirm "Create this directory now" "y"; then
      mkdir -p "${path}"
    fi
  fi
done

echo ""
echo -e "${COLOR_BOLD}Step 3:${COLOR_RESET} Security and protocols"
echo -e "${COLOR_DIM}You can enable FTP/SFTP access in addition to the web UI.${COLOR_RESET}"
AUTH_REQUIRED="false"
if confirm "Require authentication" "n"; then
  AUTH_REQUIRED="true"
fi

ENABLE_FTP="true"
if ! confirm "Enable FTP" "y"; then
  ENABLE_FTP="false"
fi
FTP_PORT="2121"
if [[ "${ENABLE_FTP}" == "true" ]]; then
  FTP_PORT="$(require_port "FTP port" "2121")"
fi

ENABLE_SFTP="true"
if ! confirm "Enable SFTP" "y"; then
  ENABLE_SFTP="false"
fi
SFTP_PORT="2222"
if [[ "${ENABLE_SFTP}" == "true" ]]; then
  SFTP_PORT="$(require_port "SFTP port" "2222")"
fi

echo ""
echo -e "${COLOR_BOLD}Review:${COLOR_RESET}"
echo -e "  ${COLOR_INFO}Server port:${COLOR_RESET} ${SERVER_PORT}"
echo -e "  ${COLOR_INFO}Music path:${COLOR_RESET} ${MUSIC_PATH}"
echo -e "  ${COLOR_INFO}Pictures path:${COLOR_RESET} ${PICTURES_PATH}"
echo -e "  ${COLOR_INFO}Videos path:${COLOR_RESET} ${VIDEOS_PATH}"
echo -e "  ${COLOR_INFO}Documents path:${COLOR_RESET} ${DOCUMENTS_PATH}"
echo -e "  ${COLOR_INFO}Auth required:${COLOR_RESET} ${AUTH_REQUIRED}"
echo -e "  ${COLOR_INFO}FTP:${COLOR_RESET} ${ENABLE_FTP} (port ${FTP_PORT})"
echo -e "  ${COLOR_INFO}SFTP:${COLOR_RESET} ${ENABLE_SFTP} (port ${SFTP_PORT})"
echo -e "${COLOR_DIM}Config file: ${CONFIG_FILE}${COLOR_RESET}"
echo -e "${COLOR_DIM}Master rules: ${MASTER_FILE}${COLOR_RESET}"

if ! confirm "Write configuration files" "y"; then
  echo -e "${COLOR_WARN}Setup canceled. No changes written.${COLOR_RESET}"
  exit 0
fi

backup_if_exists "${CONFIG_FILE}"

cat > "${CONFIG_FILE}" <<CONFIG
# Link Media Software Configuration File
# Generated by scripts/setup.sh

# Server Configuration
server_port=${SERVER_PORT}

# Media Directory Paths
music_path=${MUSIC_PATH}
pictures_path=${PICTURES_PATH}
video_path=${VIDEOS_PATH}
documents_path=${DOCUMENTS_PATH}

# Upload Settings
max_upload_size=524288000

# Transcoding Settings
enable_transcode=false
transcode_quality=medium

# Thumbnail Settings
thumbnail_size=200

# Cache Settings
cache_enabled=true
cache_path=./cache

# Logging Settings
log_level=info

# Security Settings
allowed_origins=*
session_timeout=168
max_sessions=100

# Metrics Settings
enable_metrics=true

# Protocol Settings
enable_ftp=${ENABLE_FTP}
ftp_port=${FTP_PORT}
enable_sftp=${ENABLE_SFTP}
sftp_port=${SFTP_PORT}
enable_smb=false
enable_nfs=false

# Permissions
auth_required=${AUTH_REQUIRED}
master_config_path=data/master_config.json

# Performance
list_cache_enabled=true
list_cache_ttl_seconds=30
metadata_cache_enabled=true
metadata_cache_max_entries=20000
metadata_lazy=true
fast_list_threshold=1000
search_max_results=500

# UI Default Settings
theme_default=light
layout_default=grid
CONFIG

echo -e "${COLOR_SUCCESS}Wrote ${CONFIG_FILE}${COLOR_RESET}"

if [[ ! -f "${MASTER_FILE}" ]]; then
  cat > "${MASTER_FILE}" <<MASTER
{
  "enforce": false,
  "default_role": "user",
  "roles": {
    "admin": {
      "allow": ["*"],
      "deny": [],
      "permissions": ["admin", "read", "write", "delete"]
    },
    "user": {
      "allow": ["music:/", "pictures:/", "videos:/"],
      "deny": [],
      "permissions": ["read"]
    }
  },
  "users": {}
}
MASTER
  echo -e "${COLOR_SUCCESS}Wrote ${MASTER_FILE}${COLOR_RESET}"
fi

if [[ "${ENABLE_SFTP}" == "true" ]]; then
  if [[ ! -f "${ROOT_DIR}/ssh_host_key" ]]; then
    if confirm "Generate SSH host key now" "y"; then
      ssh-keygen -t rsa -f "${ROOT_DIR}/ssh_host_key" -N ""
    else
      echo -e "${COLOR_WARN}Skipped SSH host key generation.${COLOR_RESET} Run: ssh-keygen -t rsa -f ssh_host_key -N ''"
    fi
  fi
fi

mkdir -p "${ROOT_DIR}/extensions"

echo -e "${COLOR_SUCCESS}Setup complete.${COLOR_RESET}"

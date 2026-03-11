#!/usr/bin/env bash
set -euo pipefail

# Usage:
#   ./run-golitecc-qemu-alpine.sh <path-to-file-in-repo>
#
# Example:
#   ./run-golitecc-qemu-alpine.sh tests/inputs/foo.golite
#
# Required env:
#   ALPINE_QCOW2=/path/to/alpine-arm64.qcow2
#   ALPINE_SSH_PASSWORD='root-password-in-image'
#   GIT_DEPLOY_KEY=/path/to/deploy_key_private_key
#
# Optional env:
#   BIOS=/usr/share/qemu-efi-aarch64/QEMU_EFI.fd
#   MEM=2G
#   SSH_PORT=2222
#   REPO_SSH=git@github.com:mpcs51300-win26/proj-davidvsgoliteith.git
#   REPO_DIR=/root/proj-davidvsgoliteith
#   REPO_REF=main
#   MAKE_TARGETS="tidy generate build"
#   QEMU_LOG=/tmp/qemu-alpine-golite.log

FILE_IN_REPO="${1:-}"
if [[ -z "${FILE_IN_REPO}" ]]; then
  echo "ERROR: missing parameter <path-to-file-in-repo>"
  echo "Usage: $0 <path-to-file-in-repo>"
  exit 2
fi

ALPINE_QCOW2="${ALPINE_QCOW2:-}"
ALPINE_SSH_PASSWORD="${ALPINE_SSH_PASSWORD:-mpcs}"
GIT_DEPLOY_KEY="${GIT_DEPLOY_KEY:-}"
SSH_CONNECT=;

if [[ -z "${ALPINE_QCOW2}" || ! -f "${ALPINE_QCOW2}" ]]; then
  echo "ERROR: set ALPINE_QCOW2 to an existing qcow2 path"
  exit 2
fi
if [[ -z "${ALPINE_SSH_PASSWORD}" ]]; then
  echo "ERROR: set ALPINE_SSH_PASSWORD (default root password in the qcow2)"
  exit 2
fi
if [[ -z "${GIT_DEPLOY_KEY}" || ! -f "${GIT_DEPLOY_KEY}" ]]; then
  echo "ERROR: set GIT_DEPLOY_KEY to an existing private key file"
  exit 2
fi

BIOS="${BIOS:-/usr/share/qemu-efi-aarch64/QEMU_EFI.fd}"
MEM="${MEM:-2G}"
SSH_PORT="${SSH_PORT:-2222}"
REPO_SSH="${REPO_SSH:-git@github.com:mpcs51300-win26/proj-davidvsgoliteith.git}"
REPO_DIR="${REPO_DIR:-/root/proj-davidvsgoliteith}"
REPO_REF="${REPO_REF:-main}"
QEMU_LOG="${QEMU_LOG:-/tmp/qemu-alpine-golite.log}"

need() { command -v "$1" >/dev/null 2>&1 || { echo "ERROR: missing: $1"; exit 2; }; }
need qemu-system-aarch64
need ssh
need scp
need nc
need sshpass

if [[ ! -f "${BIOS}" ]]; then
  echo "ERROR: BIOS not found at: ${BIOS}"
  exit 2
fi

WORKDIR="$(pwd)"
MONSOCK="${WORKDIR}/mon.sock"

cleanup() {
  set +e
  if [[ -S "${MONSOCK}" ]]; then
    if [ -z "${SSH_CONNECT}" ]; then
        printf "quit\n" | socat - UNIX-CONNECT:"${MONSOCK}" >/dev/null 2>&1 || true
      else
        sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@"${SSH_HOST}" "poweroff"
      fi
  fi
}
trap cleanup EXIT

echo "[host] Starting VM..."
qemu-system-aarch64 \
  -m "${MEM}" \
  -M virt,gic-version=3  \
  -cpu cortex-a57 \
  -smp 2 \
  -bios "${BIOS}" \
  -drive if=virtio,cache=unsafe,file="${ALPINE_QCOW2}" \
  -netdev user,id=net0,hostfwd=tcp::"${SSH_PORT}"-:22 \
  -device virtio-net-device,netdev=net0 \
  -monitor unix:"${MONSOCK}",server,nowait \
  -nographic \
  >"${QEMU_LOG}" 2>&1 &

echo "[host] QEMU log: ${QEMU_LOG}"
echo "[host] Waiting for localhost:${SSH_PORT}..."
for _ in {1..180}; do
  nc -z 127.0.0.1 "${SSH_PORT}" >/dev/null 2>&1 && break
  sleep 1
done

SSH_HOST="127.0.0.1"

SSH_COMMON=(
  -o StrictHostKeyChecking=no
  -o UserKnownHostsFile=/dev/null
  -o ConnectTimeout=3
  -p "${SSH_PORT}"
)

SCP_OPTS=(
  -o StrictHostKeyChecking=no
  -o UserKnownHostsFile=/dev/null
  -o ConnectTimeout=3
  -P "${SSH_PORT}"
)

echo "[host] Waiting for SSH auth..."
sleep 60
for _ in {1..3}; do
  if sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@"${SSH_HOST}" "echo ok" >/dev/null 2>&1; then
    break
  fi
done
echo "[host] SSH ready."
SSH_CONNECT=1;

echo "[host] Injecting deploy key + ssh config for github.com..."
sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@"${SSH_HOST}" "mkdir -p /root/.ssh && chmod 700 /root/.ssh"
sshpass -p "${ALPINE_SSH_PASSWORD}" scp "${SCP_OPTS[@]}" "${GIT_DEPLOY_KEY}" "root@${SSH_HOST}:/root/.ssh/id_ed25519"
sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@"${SSH_HOST}" "chmod 600 /root/.ssh/id_ed25519"

sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@127.0.0.1 /bin/sh -s <<'SH'
set -eu

cat > /root/.ssh/config <<'CFG'
Host github.com
  HostName github.com
  User git
  IdentityFile /root/.ssh/id_ed25519
  IdentitiesOnly yes
  StrictHostKeyChecking accept-new
CFG
chmod 600 /root/.ssh/config

ssh-keyscan -t rsa,ecdsa,ed25519 github.com >> /root/.ssh/known_hosts 2>/dev/null || true
chmod 644 /root/.ssh/known_hosts
SH

echo "[host] Clone, build, run ./golitecc -S ..."
sshpass -p "${ALPINE_SSH_PASSWORD}" ssh "${SSH_COMMON[@]}" root@127.0.0.1 /bin/sh -s -- \
  "${REPO_SSH}" "${REPO_DIR}" "${REPO_REF}" "${FILE_IN_REPO}" <<'SH'
set -eu

REPO_SSH="$1"
REPO_DIR="$2"
REPO_REF="$3"
FILE_IN_REPO="$4"

apk update

rm -rf "$REPO_DIR"
mkdir -p "$(dirname "$REPO_DIR")"
git clone "$REPO_SSH" "$REPO_DIR"
cd "$REPO_DIR"

# If branch doesn't exist (or ref is a sha/tag), this is fine; ignore checkout failures.
git checkout "$REPO_REF" >/dev/null 2>&1 || true

export PATH="$PATH:/usr/local/go/bin"
echo "[vm] make tidy generate build"
go clean -modcache
make tidy generate build

if [ ! -x "./golitecc" ]; then
  echo "[vm] ERROR: expected ./golitecc in repo root after build, but it's missing or not executable." >&2
  echo "[vm] Contents of repo root:" >&2
  ls -la >&2
  exit 4
fi

if echo "$FILE_IN_REPO" | grep -q '^/'; then
  TARGET="$FILE_IN_REPO"
else
  TARGET="$REPO_DIR/$FILE_IN_REPO"
fi

if [ ! -f "$TARGET" ]; then
  echo "[vm] ERROR: target file not found: $TARGET" >&2
  echo "[vm] (You passed: $FILE_IN_REPO)" >&2
  exit 3
fi

echo "[vm] ./golitecc -S $TARGET"
./golitecc -S "$TARGET"

BASE_TARGET=`basename $TARGET`
BASE_TARGET=${BASE_TARGET%".golite"}

cat "$BASE_TARGET".s
cat "Compiling ..."
gcc "$BASE_TARGET".s -o exec
cat "Executing ..."
./exec

sleep 5
rm exec
rm *.s
poweroff
SH

echo "[host] Done. Shutting down VM."
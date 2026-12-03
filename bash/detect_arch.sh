#
# Detects the architecture of this machine. Meant to be sourced, it only defines one variable:
#
#   ARCH_DIR    arm64 | x64      name of the directory of the binary: bin/${ARCH_DIR}/cliauth
#
# Used by compile.sh (where to put the binary) and examples/*.sh (where to find it).
#
#   source "${_DIR}/bash/detect_arch.sh"
#   echo "${ARCH_DIR}"
#

case "$(uname -m)" in
  arm64 | aarch64)
    ARCH_DIR="arm64"
    ;;
  *)
    ARCH_DIR="x64"
    ;;
esac

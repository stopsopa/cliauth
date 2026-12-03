#
# The last step before the artifact for GitHub Pages is created: removes from the directory of the
# site everything what should not be published, then lists what is left.
#
#   /bin/bash .github/clean_before_release_to_gh_pages.sh <directory of the site>
#
# example (what .github/workflows/ci.yml does, job pages-build):
#   /bin/bash .github/clean_before_release_to_gh_pages.sh "${RUNNER_TEMP}/site"
#
# The directory is required on purpose: this script deletes, it never guesses where.
# It refuses to work on the root of this repository, on / and on the home directory.
#
# What is removed: see "REMOVE" below - add there whatever should never reach Pages.
#
# What is printed at the end:
#   1. find . -type f                 every file which will be published
#   2. the same files once more, from the biggest to the smallest: size on the left, path on the right
#
# Exit code: 0 - cleaned, 1 - wrong argument, or auth.html is missing after cleaning
#

_SHELL="$(ps -p $$ -o comm=)"; # bash || sh || zsh
_SHELL="$(basename ${_SHELL//-/})"
case ${_SHELL} in
  zsh)
    _DIR="$( cd "$( dirname "${(%):-%x}" )" && pwd -P )"
    ;;
  sh)
    # be carefull this will not work when sourcing this file in sh shell
    # will though work when called /bin/sh my_script.sh from any shell
    _DIR="$( cd "$( dirname "${0}" )" && pwd -P )"
    ;;
  *)
    _DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd -P )"
    ;;
esac
_ROOT="$(cd "${_DIR}/.." && pwd -P)"

SITE="${1}"

if [[ -z "${SITE}" ]]; then
  echo "${0} error: directory of the site not specified, usage: /bin/bash .github/clean_before_release_to_gh_pages.sh <directory of the site>" >&2
  exit 1
fi

if [[ ! -d "${SITE}" ]]; then
  echo "${0} error: SITE=>${SITE}< is not a directory" >&2
  exit 1
fi

SITE="$(cd "${SITE}" && pwd -P)"

if [[ "${SITE}" == "/" || "${SITE}" == "${_ROOT}" || "${SITE}" == "$(cd "${HOME}" && pwd -P)" ]]; then
  echo "${0} error: refusing to clean SITE=>${SITE}<: it is the root of this repository, / or the home directory" >&2
  exit 1
fi

cd "${SITE}" || exit 1

cat <<EEE

Cleaning >${SITE}<

EEE

# REMOVE: directories, anywhere in the site (with everything inside)
for NAME in node_modules .git .github .vscode .idea __linked vendor target bin dist coverage; do
  find . -depth -type d -name "${NAME}" -print -exec rm -rf {} +
done

# REMOVE: files, anywhere in the site
#   tests                              *.test.js *.test.ts ...
#   typescript sources                 *.ts (the page loads only *.js)
#   things of the operating system     .DS_Store ._* Thumbs.db
#   secrets and local configuration    .env .env.*
#   tooling                            package.json, lock files, xx.*, logs, source maps, shell scripts
find . -type f \( \
  -name "*.test.js" -o -name "*.test.ts" -o -name "*.test.mjs" -o -name "*.test.cjs" \
  -o -name "*.ts" \
  -o -name ".DS_Store" -o -name "._*" -o -name "Thumbs.db" \
  -o -name ".env" -o -name ".env.*" \
  -o -name "package.json" -o -name "package-lock.json" -o -name "yarn.lock" -o -name "pnpm-lock.yaml" \
  -o -name "xx.ts" -o -name "xx.js" -o -name "xx.mjs" -o -name "xx.cjs" -o -name "xx_generated.sh" \
  -o -name "*.log" -o -name "*.map" -o -name "*.sh" \
  -o -name ".gitignore" -o -name ".gitattributes" -o -name ".prettierignore" \
\) -print -exec rm -f {} +

# directories which became empty
find . -mindepth 1 -depth -type d -empty -print -exec rmdir {} +

# the one file the tool can't work without
if [[ ! -f "auth.html" ]]; then
  echo "${0} error: >${SITE}/auth.html< doesn't exist after cleaning, nothing to publish" >&2
  exit 1
fi

cat <<EEE

Files which will be published (find . -type f):

EEE

find . -type f

cat <<EEE

The same files from the biggest to the smallest:

EEE

# size in bytes with wc: the same on Linux and macOS (stat and "ls" formats differ)
find . -type f -print0 | while IFS= read -r -d '' FILE; do
  printf '%s\t%s\n' "$(wc -c < "${FILE}" | tr -d ' ')" "${FILE}"
done | sort -t $'\t' -k1,1nr -k2,2 | awk -F '\t' '
  {
    size = $1
    unit = "B"
    if (size >= 1073741824) { size = size / 1073741824; unit = "G" }
    else if (size >= 1048576) { size = size / 1048576; unit = "M" }
    else if (size >= 1024) { size = size / 1024; unit = "K" }

    if (unit == "B") { human = sprintf("%d%s", size, unit) }
    else { human = sprintf("%.1f%s", size, unit) }

    total += $1
    printf "%8s  %s\n", human, $2
  }
  END {
    printf "\n%8d  files, %d bytes in total\n", NR, total
  }
'

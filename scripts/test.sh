#!/usr/bin/env bash
set -ex; set -o pipefail

SCRIPT_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )

while IFS= read -r script; do
    if [[ "${script}" -ef "${BASH_SOURCE[0]}" ]]; then
        continue
    fi

    bash "${script}"
done < <(find "${SCRIPT_DIR}/.." -name "test.sh" | sort)

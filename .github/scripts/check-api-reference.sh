#!/bin/sh
# Copyright 2026 Always August, LLC
# SPDX-License-Identifier: Apache-2.0
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.


if [ "$#" -ne 2 ] || [ -z "$2" ]; then
    echo 'usage: check-api-reference.sh DIR LABEL' >&2
    exit 2
fi

dir=$1
label=$2
LC_ALL=C
export LC_ALL

pages=$(find "$dir" -type f -name '*.html' 2>/dev/null | sort)
if [ -z "$pages" ]; then
    printf 'check-api-reference: no HTML page in %s\n' "$dir"
    exit 1
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/check-api-reference.XXXXXX") || exit 1
trap 'rm -rf "$tmp"' 0 HUP INT TERM

status=0
while IFS= read -r page; do
    if ! grep -F "$label" "$page" >/dev/null; then
        printf '%s: no label "%s"\n' "$page" "$label"
        status=1
    fi

    grep -o 'href="#[^"]*"' "$page" | sed 's/^href="#//; s/"$//' | sort -u >"$tmp/links"
    grep -o 'id="[^"]*"' "$page" | sed 's/^id="//; s/"$//' | sort -u >"$tmp/anchors"
    missing=$(comm -23 "$tmp/links" "$tmp/anchors")
    if [ -n "$missing" ]; then
        printf '%s\n' "$missing" | while IFS= read -r anchor; do
            printf '%s: link #%s has no anchor\n' "$page" "$anchor"
        done
        status=1
    fi

    sed 's/<[^>]*>//g' "$page" >"$tmp/text"
    matches=$(grep -Eo '\[[A-Z][A-Za-z0-9_]*(\.[A-Z][A-Za-z0-9_]*)?\]' "$tmp/text" || :)
    if [ -n "$matches" ]; then
        printf '%s\n' "$matches" | while IFS= read -r link; do
            printf '%s: doc link %s names no identifier\n' "$page" "$link"
        done
        status=1
    fi
done <<EOF
$pages
EOF

exit "$status"
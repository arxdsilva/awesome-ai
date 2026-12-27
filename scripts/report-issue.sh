#!/usr/bin/env bash
# Keeps one open issue holding the latest weekly check.
# Usage: report-issue.sh <report.md> <findings>. Needs gh, jq and GH_TOKEN.
set -euo pipefail

report=$1
findings=$2
title="Weekly entry check"

[[ $findings =~ ^[0-9]+$ ]] || { echo "findings must be a number: '$findings'" >&2; exit 1; }

# Only an issue the workflow opened counts, so nobody else's is overwritten.
issues=$(gh issue list --app github-actions --state open --limit 100 --json number,title)
number=$(jq -r --arg title "$title" 'map(select(.title == $title)) | .[0].number // empty' <<<"$issues")

if [[ -n $number ]]; then
  gh issue edit "$number" --body-file "$report"
elif ((10#$findings > 0)); then
  gh issue create --title "$title" --body-file "$report"
fi

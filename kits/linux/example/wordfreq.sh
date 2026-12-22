#!/usr/bin/env bash
# Prints the words a text uses most, each with how many times it occurs, most frequent first.
# Usage: wordfreq.sh [-n COUNT] [FILE]; with no FILE, it reads its standard input.
set -euo pipefail

count=10
while getopts 'n:' option; do
	case "$option" in
	n) count="$OPTARG" ;;
	*)
		echo "usage: wordfreq.sh [-n COUNT] [FILE]" >&2
		exit 2
		;;
	esac
done
shift $((OPTIND - 1))

if ! [[ "$count" =~ ^[1-9][0-9]*$ ]]; then
	echo "wordfreq.sh: COUNT must be a positive number, not '$count'" >&2
	exit 2
fi
if [[ $# -gt 0 && ! -r "$1" ]]; then
	echo "wordfreq.sh: cannot read '$1'" >&2
	exit 1
fi

# One word a line, in lower case; then the words counted and sorted by their counts, ties by the
# word itself, so that the order does not depend on the input's. awk reads to the end and prints
# the first lines alone: `head`, which closes the pipe early, would end sort by SIGPIPE, which
# pipefail makes the script's status.
tr -cs '[:alpha:]' '\n' <"${1:-/dev/stdin}" |
	tr '[:upper:]' '[:lower:]' |
	sed '/^$/d' |
	sort |
	uniq -c |
	sort -k1,1nr -k2,2 |
	awk -v count="$count" 'NR <= count { print $2, $1 }'

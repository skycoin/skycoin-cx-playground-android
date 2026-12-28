#!/bin/sh
# codingbench-runs-fetch.sh puts the recorded coding benchmark runs in
# codingbench-cx.test/, 278 MB that git ignores here. They come from
# skycoin/skycoin-cx-agents at the last commit that has every run of this
# repository, the mimiclaw ones too. failures-diagnosis.md stays, as its
# newest text is only here. It does nothing when the runs are there.
set -eu
commit=e4b2ecef316b9fcf95e73904118c4b09a50a54b2
repository=${CODINGBENCH_RUNS_REPOSITORY:-https://github.com/skycoin/skycoin-cx-agents}
root=$(cd "$(dirname "$0")/.." && pwd)
runs=$root/codingbench-cx.test
if [ "$(cat "$runs/.fetched-commit" 2> /dev/null)" = "$commit" ]; then
	exit 0
fi
mkdir -p "$root/build"
work=$(mktemp -d "$root/build/codingbench-runs.XXXXXX")
trap 'rm -rf "$work"' EXIT
git init -q --bare "$work/git"
git -C "$work/git" fetch -q --depth=1 "$repository" "$commit"
git -C "$work/git" archive -o "$work/runs.tar" "$commit" codingbench-cx.test
tar -xf "$work/runs.tar" -C "$root" --exclude=codingbench-cx.test/failures-diagnosis.md
echo "$commit" > "$runs/.fetched-commit"
echo "fetched the recorded runs of $commit into $runs"

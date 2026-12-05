#!/bin/sh
# Kampania fuzzingu gosigngo na stacji M6 (darwin/arm64). Commit: 66d3b24 (kryterium K5, ADR 0001).
# Dwa fuzzery jednocześnie, każdy 3 procesy przez 8 h = 24 h rdzenia na fuzzer (suma procesów 6, limit stacji).
# Binarki są budowane na miejscu z -fuzz (instrumentacja pokrycia).
#
# Użycie przez kolejkę: ~/fuzz/queue.sh ~/fuzz/gosigngo/66d3b24     (./run.sh [MINUTY_NA_FUZZER])
# Wynik każdego fuzzera: logs/<nazwa>.log; podsumowanie: journal.tsv w układzie, który czyta `tools/fuzz -import`
# (data, commit, pakiet, fuzzer, sekundy, wykonania, wynik). Wejście łamiące niezmiennik Go zapisuje
# w src/<pakiet>/testdata/fuzz/<Fuzzer>/.
set -u
COMMIT=66d3b24
PER=${1:-480}
WORKERS=3
BASE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$BASE/logs" "$BASE/cache" "$BASE/bin"
echo "$(date '+%F %T') gosigngo fuzz, darwin-arm64, commit $COMMIT, host $(hostname), $(go version)"
( cd "$BASE/src" && go test -c -fuzz=Fuzz -o "$BASE/bin/jcs.test" ./jcs && go test -c -fuzz=Fuzz -o "$BASE/bin/verify.test" ./verify ) || { echo "build failed"; exit 1; }
one() { # katalog binarka fuzzer
	cd "$BASE/src/$1" || exit 1
	stamp=$(date '+%F %H:%M'); t0=$(date +%s)
	echo "$(date '+%F %T') start $3 ${PER}m x $WORKERS workers"
	"$BASE/bin/$2" -test.run '^$' -test.fuzz "^$3\$" -test.fuzztime "${PER}m" -test.fuzzminimizetime 10s \
		-test.parallel "$WORKERS" -test.timeout 0 -test.fuzzcachedir "$BASE/cache/$3" > "$BASE/logs/$3.log" 2>&1
	rc=$?
	secs=$(( $(date +%s) - t0 ))
	if grep -q 'not built with coverage instrumentation' "$BASE/logs/$3.log"; then rc=99; fi
	execs=$(grep '^fuzz: elapsed' "$BASE/logs/$3.log" | tail -1 | sed -n 's/.*execs: \([0-9]*\).*/\1/p')
	if [ "$rc" -eq 0 ]; then result=ok; else result="FAIL rc=$rc"; fi
	printf '%s\t%s\t./%s\t%s\t%s\t%s\t%s\n' "$stamp" "$COMMIT" "$1" "$3" "$secs" "${execs:-0}" "$result" >> "$BASE/journal.tsv"
	echo "$(date '+%F %T') done $3 rc=$rc"
	return $rc
}
one jcs jcs.test FuzzCanonicalize & p1=$!
one verify verify.test FuzzVerify & p2=$!
FAILED=0
wait $p1 || FAILED=1
wait $p2 || FAILED=1
exit $FAILED

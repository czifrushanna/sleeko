#!/bin/sh
# Steps 6–8 of the plan after the TDK report: the end-of-life-aware W2 and the
# hybrid, against W2 and the rule-based baseline as the report ran them and
# against the end-of-life-aware rule alone, on one snapshot of the base
# images and on the same base image tables.
#
#   LLMGW_API_BASE_URL=... LLMGW_API_KEY=... LLMGW_MODEL=... eval/runs/s15.sh RESULTS_DIR
#
# The arms:
#   w2.jsonl        W0+W1+W2: the model chooses from tables that ignore end of
#                   life (eval/runs/w2.sh), measuring the tables;
#   w2eol.jsonl     W0+W1+W2-EOL: the same, with tables that mark end-of-life
#                   rows and a verify check that the final base is not on one;
#   hybrid.jsonl    Hybrid (baseimage,rebase,generate,verify): the
#                   end-of-life-aware rule chooses the base, the model adapts
#                   the rest and must keep it;
#   rule-eol.jsonl  Rebase-EOL: the end-of-life-aware rule alone, no model;
#   baseline.jsonl  Rebase: the rule alone as the report ran it, ignoring end
#                   of life (eval/runs/baseline.sh), so the end-of-life-aware
#                   rule and W2 have it on the same snapshot.
# Every arm after the first replays the tables w2.jsonl recorded, so all face
# the same choice. Success uses the refined G6; the reports also give it under
# the strict G6 of the TDK report. Like eval/runs/study.sh, it shares one O′
# per item (MAX_ORIGINAL_AGE=96h), runs everything twice to retry harness
# errors, refuses to start when the LLM gateway does not answer, and resumes
# when run again. Run from a committed tree.
set -eu

out=${1:?usage: eval/runs/s15.sh RESULTS_DIR}
: "${LLMGW_API_BASE_URL:?set LLMGW_API_BASE_URL}"
: "${LLMGW_API_KEY:?set LLMGW_API_KEY}"
: "${LLMGW_MODEL:?set LLMGW_MODEL}"
export MAX_ORIGINAL_AGE="${MAX_ORIGINAL_AGE:-96h}"
export LLMGW_TEMPERATURE="${LLMGW_TEMPERATURE:-0.7}"
export LLMGW_SEED="${LLMGW_SEED:-1000}"
concurrency=${CONCURRENCY:-3}
runs=$(cd "$(dirname "$0")" && pwd)

status=$(curl -s -o /dev/null -m 30 -w '%{http_code}' "$LLMGW_API_BASE_URL" \
	-H "Authorization: Bearer $LLMGW_API_KEY" -H 'Content-Type: application/json' \
	-d "{\"model\":\"$LLMGW_MODEL\",\"max_tokens\":1,\"messages\":[{\"role\":\"user\",\"content\":\"hi\"}]}" || true)
if [ "$status" != 200 ]; then
	echo "the LLM gateway does not answer (HTTP ${status:-none}); connect to its network and try again" >&2
	exit 1
fi

cd "$runs/../.."
mkdir -p "$out"
out=$(cd "$out" && pwd)
go build -o "$out/sleeko-eval" ./cmd/sleeko-eval
run() { # NAME STAGES REPS OUT [FLAGS...]
	name=$1 stages=$2 reps=$3 file=$4
	shift 4
	"$out/sleeko-eval" run --manifest eval/benchmark/v1.yaml \
		--pipeline "$stages" --name "$name" --reps "$reps" \
		--concurrency "$concurrency" --build-timeout 10m \
		--max-original-age "$MAX_ORIGINAL_AGE" --out "$out/$file" "$@"
}

for pass in 1 2; do
	echo "=== pass $pass: W0+W1+W2 $(date)"
	BASE_EOL=ignore "$runs/w2.sh" "$out"
	echo "=== pass $pass: W0+W1+W2-EOL $(date)"
	run W0+W1+W2-EOL baseimage,generate,verify 3 w2eol.jsonl --base-eol avoid --tables "$out/w2.jsonl"
	echo "=== pass $pass: Hybrid $(date)"
	run Hybrid baseimage,rebase,generate,verify 3 hybrid.jsonl --base-eol avoid --tables "$out/w2.jsonl"
	echo "=== pass $pass: Rebase-EOL $(date)"
	run Rebase-EOL baseimage,rebase 1 rule-eol.jsonl --base-eol avoid --tables "$out/w2.jsonl"
	echo "=== pass $pass: Rebase $(date)"
	BASE_EOL=ignore "$runs/baseline.sh" "$out" "$out/w2.jsonl"
done

for arm in w2eol hybrid rule-eol; do # w2.sh and baseline.sh write their own
	"$out/sleeko-eval" report --out "$out/$arm-report.md" "$out/$arm.jsonl"
	"$out/sleeko-eval" failures --out "$out/$arm-failures" "$out/$arm.jsonl" > "$out/$arm-failures.txt"
done
"$out/sleeko-eval" compare --a W0+W1+W2 --b W0+W1+W2-EOL --out "$out/w2-vs-w2eol.md" "$out/w2.jsonl" "$out/w2eol.jsonl"
"$out/sleeko-eval" compare --a W0+W1+W2-EOL --b Hybrid --out "$out/w2eol-vs-hybrid.md" "$out/w2eol.jsonl" "$out/hybrid.jsonl"
"$out/sleeko-eval" compare --a Rebase-EOL --b Hybrid --out "$out/rule-eol-vs-hybrid.md" "$out/rule-eol.jsonl" "$out/hybrid.jsonl"
"$out/sleeko-eval" compare --a Rebase --b Rebase-EOL --out "$out/baseline-vs-rule-eol.md" "$out/baseline.jsonl" "$out/rule-eol.jsonl"
"$out/sleeko-eval" compare --a Rebase --b W0+W1+W2 --out "$out/baseline-vs-w2.md" "$out/baseline.jsonl" "$out/w2.jsonl"
echo "=== done $(date): reports $out/{w2,w2eol,hybrid,rule-eol,baseline}-report.md, comparisons $out/*-vs-*.md"

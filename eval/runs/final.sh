#!/bin/sh
# The final study: the base image rule and the model, alone and combined,
# and the combination with build feedback, on one snapshot of the base
# images and the same base image tables.
#
#   LLMGW_API_BASE_URL=... LLMGW_API_KEY=... LLMGW_MODEL=... eval/runs/final.sh RESULTS_DIR
#
# The arms, each over every project of the benchmark (MANIFEST, by default
# eval/benchmark/v1.yaml):
#   w0.jsonl        W0 (generate), 3 repetitions: the model alone, given the
#                   Dockerfile and its scan report;
#   rule.jsonl      Rebase (baseimage,rebase), 1: the rule alone, moving the
#                   final stage to the table's base with the lowest V;
#   rule-eol.jsonl  Rebase-EOL (baseimage,rebase), 1: the same rule, avoiding
#                   end-of-life releases when the table offers a supported one;
#   w2eol.jsonl     W0+W1+W2-EOL (baseimage,generate,verify), 3: the model
#                   chooses from the end-of-life-aware table, and its candidate
#                   is verified and repaired, failing a final base left on an
#                   end-of-life release;
#   hybrid.jsonl    Hybrid (baseimage,rebase,generate,verify), 3: the
#                   end-of-life-aware rule chooses the base, and the model
#                   adapts the rest and must keep it;
#   hybrid-b.jsonl  Hybrid+B (baseimage,rebase,generate,verify,build), 3: the
#                   hybrid, then the candidate is built as production would,
#                   with placeholders for the project's files, and when it
#                   does not build the model is shown the build's error and
#                   repairs what does not come from the placeholders.
# The rule is deterministic, so its one repetition stands for three.
#
# The tables are measured once, before any arm (sleeko-eval bases, into
# bases.jsonl), and every arm replays them: all face the same choice, and no
# arm's latency includes measuring them. When measuring fails for a project
# (a registry or scanner failure, not the rule's own refusal), the script
# stops before any arm runs; run it again. Each arm applies its own
# end-of-life setting to the replayed tables. Every arm shares one O′ per
# project (MAX_ORIGINAL_AGE=96h) and the vulnerability database already
# downloaded (sleeko-eval db), which no run updates. Success uses the refined
# G6; the reports also give it under the strict G6. Everything runs twice,
# the second pass retrying harness errors; running the script again resumes
# it and keeps a complete bases.jsonl. It refuses to start when the LLM
# gateway does not answer, and pauses while it cannot reach it (an expired
# VPN session: renew it and the run carries on). Run it from a committed
# tree.
set -eu

out=${1:?usage: eval/runs/final.sh RESULTS_DIR}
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
manifest=${MANIFEST:-eval/benchmark/v1.yaml}

if [ ! -s "$out/bases.jsonl" ]; then
	echo "=== base image tables $(date)"
	if ! "$out/sleeko-eval" bases --manifest "$manifest" --out "$out/bases.jsonl.part" > "$out/bases.log" 2>&1; then
		echo "measuring the base image tables failed for some projects (see $out/bases.log); run the script again" >&2
		exit 1
	fi
	mv "$out/bases.jsonl.part" "$out/bases.jsonl"
fi

run() { # NAME STAGES REPS OUT [FLAGS...]
	name=$1 stages=$2 reps=$3 file=$4
	shift 4
	"$out/sleeko-eval" run --manifest "$manifest" \
		--pipeline "$stages" --name "$name" --reps "$reps" \
		--concurrency "$concurrency" --build-timeout 10m \
		--max-original-age "$MAX_ORIGINAL_AGE" --out "$out/$file" "$@"
}

for pass in 1 2; do
	echo "=== pass $pass: Rebase-EOL $(date)"
	run Rebase-EOL baseimage,rebase 1 rule-eol.jsonl --base-eol avoid --tables "$out/bases.jsonl"
	echo "=== pass $pass: Rebase $(date)"
	run Rebase baseimage,rebase 1 rule.jsonl --base-eol ignore --tables "$out/bases.jsonl"
	echo "=== pass $pass: W0 $(date)"
	run W0 generate 3 w0.jsonl
	echo "=== pass $pass: W0+W1+W2-EOL $(date)"
	run W0+W1+W2-EOL baseimage,generate,verify 3 w2eol.jsonl --base-eol avoid --tables "$out/bases.jsonl"
	echo "=== pass $pass: Hybrid $(date)"
	run Hybrid baseimage,rebase,generate,verify 3 hybrid.jsonl --base-eol avoid --tables "$out/bases.jsonl"
	echo "=== pass $pass: Hybrid+B $(date)"
	run Hybrid+B baseimage,rebase,generate,verify,build 3 hybrid-b.jsonl --base-eol avoid --tables "$out/bases.jsonl"
done

for arm in rule-eol rule w0 w2eol hybrid hybrid-b; do
	"$out/sleeko-eval" report --out "$out/$arm-report.md" "$out/$arm.jsonl"
	"$out/sleeko-eval" failures --out "$out/$arm-failures" "$out/$arm.jsonl" > "$out/$arm-failures.txt"
done
compare() { # A B A_FILE B_FILE OUT
	"$out/sleeko-eval" compare --a "$1" --b "$2" --out "$out/$5" "$out/$3" "$out/$4"
}
compare W0 W0+W1+W2-EOL w0.jsonl w2eol.jsonl w0-vs-w2eol.md
compare Rebase Rebase-EOL rule.jsonl rule-eol.jsonl rule-vs-rule-eol.md
compare Rebase-EOL W0+W1+W2-EOL rule-eol.jsonl w2eol.jsonl rule-eol-vs-w2eol.md
compare W0+W1+W2-EOL Hybrid w2eol.jsonl hybrid.jsonl w2eol-vs-hybrid.md
compare Rebase-EOL Hybrid rule-eol.jsonl hybrid.jsonl rule-eol-vs-hybrid.md
compare Hybrid Hybrid+B hybrid.jsonl hybrid-b.jsonl hybrid-vs-hybrid-b.md
echo "=== done $(date): reports $out/*-report.md, comparisons $out/*-vs-*.md"

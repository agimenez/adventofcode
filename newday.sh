#!/bin/bash

test -z ${AOC_SESSION} && {
	echo "Need to set AOC_SESSION environment variable"
	exit 1
}

year=$(date +%Y)
day=$(date +%d)
dir="${year}/${day}"

if [[ -n "$1" ]]; then
	dir=$1
fi

year=${dir%%/*}
day=${dir##*/}
day=${day#0}

# Start a jj change for the day, named like the others: "2026-04: p1".
# Reuse @ if it is empty and has no description. Skip it if the change
# already exists, so running the script again does not add another one.
# When it creates or reuses the change, it adds an empty scratch change on
# top at the end, so the day's files stay in the day's change.
msg=$(printf '%s-%02d: p1' "${year}" "${day}")
scratch=
if jj root >/dev/null 2>&1; then
	if [[ -n $(jj log --no-graph -r "description(substring:\"${msg}\")" -T 'change_id') ]]; then
		echo "jj change '${msg}' already exists, not creating it"
	elif [[ -n $(jj log --no-graph -r @ -T 'if(empty && !description, "reuse")') ]]; then
		jj describe -m "${msg}"
		scratch=1
	else
		jj new -m "${msg}"
		scratch=1
	fi
fi

mkdir -p ${dir}
test -f ${dir}/main.go || cp main.go ${dir}
test -f ${dir}/main_test.go || cp main_test.go ${dir}
cd ${dir}

curl https://adventofcode.com/${year}/day/${day}/input \
	--silent --cookie "session=${AOC_SESSION}" \
	--output input.txt

cat <<EOF > README.md
## $year - Day ${day}

\`\`\`
curl https://adventofcode.com/${year}/day/${day}
\`\`\`
EOF

touch test.txt

# Create the scratch change now that the day's files exist.
if [[ -n ${scratch} ]]; then
	jj new
fi

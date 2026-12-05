# Shared by every day. just looks for a Justfile in the parent folders, so
# running `just` in YEAR/DAY finds this one. no-cd runs each recipe in the
# folder you call just from (the day folder), not in the repository root.
# A day that needs its own recipes can keep a Justfile in its folder.
set no-cd

d name="test.txt":
	go run main.go -debug < {{name}}

# Extra arguments go to the program, e.g. `just a -loops 1000`.
t *args:
	go run main.go {{args}} < test.txt

a *args:
	go run main.go {{args}} < input.txt

ad *args:
	go run main.go -debug {{args}} < input.txt

# Extra arguments go to go test, e.g. `just test -v -run 'TestPart1/^rgb$'`.
# "$@" keeps quoted arguments as one argument.
[positional-arguments]
test *args:
	go test "$@"

submit part answer:
	go run {{justfile_directory()}}/submit.go {{part}} {{answer}}

s part answer: (submit part answer)
s1 answer: (submit "1" answer)
s2 answer: (submit "2" answer)

help:
	@just -l

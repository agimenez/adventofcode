# Shared by every day. just looks for a Justfile in the parent folders, so
# running `just` in YEAR/DAY finds this one. [no-cd] runs each recipe in the
# folder you call just from (the day folder), not in the repository root.
# A day that needs its own recipes can keep a Justfile in its folder.

[no-cd]
d name="test.txt":
	go run main.go -debug < {{name}}

[no-cd]
t:
	go run main.go < test.txt

[no-cd]
a:
	go run main.go < input.txt

[no-cd]
ad:
	go run main.go -debug < input.txt

[no-cd]
test *args:
	go test {{args}}

[no-cd]
submit part answer:
	go run {{justfile_directory()}}/submit.go {{part}} {{answer}}

s part answer: (submit part answer)
s1 answer: (submit "1" answer)
s2 answer: (submit "2" answer)

help:
	@just -l
	@just --evaluate

# jj workflow

Each past year has a bookmark named after it (`2017`, `2018`, ...) on top of
`master`. The bookmark points to the day you work on. You work in an empty
scratch change on top of it, and `jj squash` moves the work down.

`jj bookmark advance` moves the bookmark to `@-`, the change under the scratch
change (`revsets.bookmark-advance-to` in the jj config).

`newday.sh YEAR/DAY` creates the day's change "YEAR-DD: p1", or reuses `@` if
it is empty and has no description. It then adds a scratch change on top.

Run `jj squash` before each step below, so `@` is the empty scratch change.

## New day, same year

```bash
./newday.sh 2017/22 && jj bookmark advance
```

While you work:

```bash
jj squash
```

Part 2:

```bash
jj squash && jj commit -m "2017-22: p2" && jj bookmark advance
```

## Another year, new day

Year not started (its bookmark is on an empty change):

```bash
jj edit 2018 && ./newday.sh 2018/01
```

Year already started:

```bash
jj new 2018 && ./newday.sh 2018/05 && jj bookmark advance
```

## Another year, unfinished day

```bash
jj new 2018
```

## Other tasks

- See all years: `jj log -r 'master::'`.
- Move a shared change (utils, Justfile, templates) to `master`:
  1. `jj split` it into its own change.
  2. `jj rebase -r CHANGE -A master` inserts it after `master`. Every year
     rebases on top of it.
  3. `jj bookmark move master --to CHANGE` when it should be on `master`.
- Undo the last operation: `jj undo`. For older states, find one in
  `jj op log`, then run `jj op restore ID`.

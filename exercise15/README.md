# Exercise 15 - Bonkey Watcher: Fix the Go

Back to [Main](../README.md)

**Time limit:** 30 minutes

## Overview

**Bonkey Watcher** is a tiny Go command-line tool. It reads a list of health
checks from `targets.json`, runs them all at the same time, and prints a
summary:

```text
$ go run .
4 passed, 0 failed
```

It does not work yet. There are **five small bugs**, one per step below. Each
step has a test that fails until you fix its bug. **Every fix is a few lines
at most** — you are finding the bugs, not writing new features.

You are not expected to be a Go expert. Reading the code, reading the test
output, and searching the web are all fair game. Talk through what you are
thinking as you go.

## The code

```text
exercise15/
├── main.go            # the command: reads targets.json, runs checks, prints a summary
├── targets.json       # the checks to run
└── watch/             # the library main.go uses
    ├── watch.go       # Target, ParseTargets, Validate, Registry, the "file" and "env" checks
    ├── run.go         # RunAll (runs the checks) and Summary (counts the results)
    └── watch_test.go  # the tests — DO NOT EDIT
```

You fix code in **`watch/watch.go`** and **`watch/run.go`**. Do not edit
`watch_test.go`.

## Getting started

```shell
cd exercise15
go test ./...
```

Everything fails at first. Work through the steps **in order**: each step's
command runs only that step's test.

## Step 1: The registry

```shell
go test ./... -run Step1
```

**Expected:** after `NewRegistry()`, you can `Register` a check and then
`Lookup` finds it.

## Step 2: Bad JSON must be an error

```shell
go test ./... -run Step2
```

**Expected:** `ParseTargets` returns an error when the JSON is malformed. The
caller must be able to get the original JSON error back out of it with
`errors.As`.

## Step 3: The summary counts

```shell
go test ./... -run Step3
```

**Expected:** `Summarize` counts how many results passed and failed, and lists
each failure as `"name: error"`.

## Step 4: Valid targets must pass validation

```shell
go test ./... -run Step4
```

**Expected:** `Validate` returns `nil` for a complete target and a
`*ValidationError` for an incomplete one. Valid JSON parses cleanly.

## Step 5: Run the checks concurrently, safely

```shell
go test -race ./... -run Step5
```

**Expected:** `RunAll` runs every check **at the same time**, returns **one
result per target in the same order as the targets**, and the race detector
(`-race`) reports nothing.

## Done?

All of these should succeed:

```shell
go vet ./...
go test -race ./...
go run .
```

`go run .` should print `4 passed, 0 failed`.

Then walk the interviewer through each fix: what was wrong, why your fix is
right, and anything else in the code you would change.

## Objectives

- Read an unfamiliar Go package and use the tests as the spec.
- Recognize common Go mistakes: maps, errors, receivers, interfaces, and
  goroutines.
- Choose the idiomatic fix over the one that merely makes the test pass.

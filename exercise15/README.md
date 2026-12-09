# Exercise 15 - Bonkey Watchdog: Incident to Cutover

Back to [Main](../README.md)

**Time limit:** 30 minutes

## Overview

You are picking up a node agent mid-incident. **Bonkey Watchdog** runs on
every edge node. The load balancer polls its `GET /api/health`: a `200`
keeps the node **in rotation**, anything else (or no answer within 1 second)
takes it **out**. Which checks run is decided by a **policy** that operators
publish to a bucket (here: a JSON file).

Last night went badly. Start by reading the on-call handoff:
[`notes/HANDOFF.md`](./notes/HANDOFF.md).

**Your goal:** get edge-07 cleared for Friday's cutover — `./verify.sh`
replays last night's incidents and the cutover, and must end with:

```text
ALL 14 CHECKS PASS — edge-07 is cleared for Friday's cutover.
```

This exercise tests your ability to:

- Find your way around an unfamiliar, multi-package codebase quickly
- Troubleshoot from symptoms to root cause
- Put a fix in the layer that owns the behavior
- Judge someone else's change before you ship it

**Every fix in this exercise is small — a few lines at most.** You are not
asked to write new features. If you find yourself writing a lot of code,
step back and re-read the symptom.

> **Not a Go expert?** That is fine. The code is small, every package starts
> with a comment saying what it owns, and the bugs are about logic and
> wiring, not language trivia. `go doc`, the standard library docs, and web
> search are all fair game. Strong systems reasoning counts for more than
> syntax.

## The system

```text
                 GET /api/health (1s timeout)
load balancer ─────────────────────────────▶ watchdog :8181
                                                │
                       reads run/policy.json ◀──┤ (cached, 1s TTL)
                                                │
          telephone sidecar :9180  ◀── http ────┤
          upstream-db       :9181  ◀── tcp ─────┤ (new for the cutover)
          local disk               ◀── disk ────┘
```

## Code layout

| Path | Owns |
|------|------|
| `cmd/bonkeydog/` | Entry point: load config, run the app |
| `internal/config/` | Environment variables → validated `Config` |
| `internal/app/` | Composition root: builds and wires everything |
| `internal/policy/` | Policy model, file source, TTL cache |
| `internal/check/` | `Checker` interface, check types, registry |
| `internal/health/` | Turns a policy into a health report |
| `internal/api/` | HTTP routes; translates reports to responses |

Do **not** edit `start.sh`, `verify.sh`, `harness/`, `testdata/`, or `go.mod`.
Everything else is yours.

## How health is decided

This is the spec. Each check in the policy is reported according to:

| `enabled` | `override` | Check is… | Reported as |
|-----------|------------|-----------|-------------|
| `false` | any | not run | `skipped` |
| `true` | set | not run | `overridden`, with the override code |
| `true` | unset | run, passes | `healthy`, `200` |
| `true` | unset | run, fails | `unhealthy`, `503` |

The node's code is the worst (highest) code among non-skipped checks.

If the policy **cannot be loaded**:

- and a policy was loaded before → keep using that **last-known-good** policy
- and no policy has ever loaded → fail closed: `503`

## Environment Setup

Run in the BonkeyWonkers Codespace (Go is preinstalled). In one terminal:

```bash
cd exercise15
./start.sh        # builds and runs the harness + watchdog; Ctrl-C to stop
```

Restart `start.sh` after every code change. In a second terminal:

```bash
cd exercise15
./verify.sh                                      # the scorecard
curl -s http://127.0.0.1:8181/api/health | jq    # what the LB sees
go test ./...                                    # unit tests
```

## Your tasks

Work through the handoff in order — each item is an act in `./verify.sh`.

### Step 1 - Get the new build to start

Diagnose why the watchdog refuses to boot and fix it.

### Step 2 - Make the maintenance drain work

Ops must be able to take a node out of rotation with an `override`.

### Step 3 - Survive a policy bucket blip

A short policy outage must not change what a node reports — and a node that
has never seen a policy must not report healthy. Decide whether the on-call
patch should ship, and be ready to say why.

### Step 4 - Get the cutover check working

The network team's `tcp` check is already in the codebase. Find out why the
cutover policy still does not work, and fix it. A `tcp` check passes when a
TCP connection to `target` opens within `timeout_ms`.

### Step 5 - Leave it releasable

`go vet ./...` and `go test ./...` still pass.

## A note on shortcuts

There are quick hacks that turn `verify.sh` green. We are interviewing for the
fix you would ship to production. If you take a shortcut to keep moving, that
is a legitimate call — say so, and say what the real fix would be.

## Validation

```bash
./verify.sh
```

**Expected Result**: every check passes and the summary line reads
`edge-07 is cleared for Friday's cutover`.

### Objectives

By completing this exercise, you will demonstrate:

- Navigating a layered Go service (config, composition root, interfaces)
- Fixing a precedence rule against a spec, in the layer that owns it
- Failure-mode reasoning: last-known-good vs. fail-closed
- Tracing wiring (registry) and timeouts through to real network calls
- Reviewing a plausible change critically before applying it
- Recognizing when green unit tests do not prove production behavior

## Exercise 15 Complete

Return to [Main](../README.md).

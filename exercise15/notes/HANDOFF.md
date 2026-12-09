# On-call handoff — edge-07

From: last night's on-call. To: you.

Rough night. Here is where things stand, in the order they happened.

## 00:40 — the new watchdog build will not start

Rolled the new Bonkey Watchdog build to edge-07 and it died on boot:

```text
ERROR invalid configuration
  err="policy path is required (set BONKEY_POLICY_PATH)"
```

`BONKEY_POLICY_PATH` *is* set (see `start.sh`). I rolled back for the night;
the new build still needs fixing before anything else can happen.

## 01:10 — the maintenance drain did not drain

Ops put edge-07 into maintenance the usual way: an `override` of `503` on
the `disk` check in its policy. The load balancer kept sending edge-07
traffic for the whole window. The watchdog kept answering `200`.

## 02:30 — the policy bucket blip

The policy bucket was unreachable for about four minutes. During that window
**every node in the fleet went green** — including edge-12, whose disk was
full. It took traffic and served errors until the bucket came back.

I started a fix in [`oncall-patch.diff`](./oncall-patch.diff) but ran out of
night before I could test it. Apply it from `exercise15/` with
`patch -p1 < notes/oncall-patch.diff` if you think it is right.

## Friday — network cutover

The network team's cutover adds a TCP check for `upstream-db`. They merged
the check last week (`internal/check/tcp.go`, unit tests passing) and their
policy is already written:
[`testdata/policy-cutover.json`](../testdata/policy-cutover.json).
Nobody has run it against the real policy yet. Change freeze is Thursday.

`go test ./...` is all green, for whatever that is worth.

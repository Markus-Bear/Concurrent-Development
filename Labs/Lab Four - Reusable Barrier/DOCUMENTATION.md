# Lab Four - Reusable Barrier - Documentation

## barrier2.go

### How it works
Ten goroutines go through a barrier three times. It is a two phase barrier using
an atomic counter (`arrived`) and two unbuffered channels (`firstGate` and
`secondGate`).

1. **Phase 1:** after Part A each goroutine adds 1 to `arrived`. `Add` returns
   the new value, so only the last to arrive sees `max`. It sends `max - 1`
   signals on `firstGate`, letting every other goroutine through.
2. **Phase 2:** after Part B each goroutine subtracts 1. The last one to bring
   it back to 0 sends `max - 1` signals on `secondGate`.

### Why two phases
With only one gate, a fast goroutine could loop back to the next round and
take a signal meant for a goroutine still waiting in the current round.
The second gate stops anyone starting the next round until everyone has
finished the current one. It also resets `arrived` to 0, which is what makes
the barrier reusable.

### Why it can't deadlock
At each gate exactly `max - 1` goroutines wait and exactly `max - 1` signals
are sent, so every send has a matching receive. No locks are held while blocking.

### Fairness
Every goroutine passes each gate exactly once per round and blocked receivers
are served in order, so none can be overtaken forever.

### Known issues
None known.

## barrierStruct.go

### How it works
The barrier is its own data type holding an unbuffered channel, a Mutex,
the total number of goroutines and a count of arrivals. In `wait()`, each
goroutine adds 1 to the count under the lock. Every goroutine except the last
sends on the channel and blocks. The last one receives `total - 1` times,
releasing them all.

### Why it can't deadlock
The lock is released before any channel operation, and `total - 1` sends
are matched by `total - 1` receives.

### Fairness
Every goroutine passes the barrier exactly once.

### Known issues
- Single use: `count` is never reset, so it can't be used in a loop.
- `createBarrier` returns the struct by value, which copies its Mutex.
  `go vet` warns about this. It works because the copy is made before the
  barrier is used, but returning a pointer would be better.

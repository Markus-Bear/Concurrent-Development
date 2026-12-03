# Barrier - Documentation

## barrier.go

### How it works
Ten goroutines each print Part A, wait at a barrier, then print Part B.
The barrier uses a shared counter (`arrived`) protected by a Mutex and a
weighted semaphore used as a turnstile.

1. `main` takes every permit from the semaphore, so the turnstile starts locked.
2. Each goroutine locks the mutex, adds 1 to `arrived` and checks whether it
   is the last to arrive. The last one releases one permit, opening the turnstile.
3. Every goroutine then acquires a permit and immediately releases it, so they
   pass through the turnstile one after another.

### Why it can't deadlock
- The mutex is never held while waiting on the semaphore.
- The count is checked while holding the mutex, so exactly one goroutine sees
  `arrived == max` and the turnstile is opened exactly once.
- Each goroutine that passes the turnstile releases it again, so every waiting
  goroutine is let through.

### Fairness
Every goroutine passes the barrier exactly once. The semaphore serves waiting
goroutines in the order they arrived, so none can be overtaken forever.

### Known issues
Single use: `arrived` is never reset, so the barrier can't be used in a loop.
Lab Four fixes this.

## rendezvous.go

### How it works
Ten goroutines meet at a barrier coordinated by `main` using two unbuffered
channels.

1. Each goroutine prints Part A, sends on `barrier` to report that it has
   arrived, then waits to receive on `release`.
2. `main` receives 10 arrivals, then sends 10 releases.

### Why it can't deadlock
Both channels are unbuffered, so every send needs a matching receive.
`main` receives exactly 10 arrivals and sends exactly 10 releases, and each
goroutine sends once and receives once, so every operation is matched.

### Fairness
`main` releases every goroutine once all have arrived. Blocked channel operations
are served in the order they arrived, so no goroutine is left waiting.

### Known issues
None known. `main` has to take part as the coordinator, so the barrier
isn't self-contained.

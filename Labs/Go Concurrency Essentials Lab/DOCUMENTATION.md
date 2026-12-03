# Go Concurrency Essentials Lab - Documentation

## atomic.go
10 goroutines each add 1 to a shared total 1000 times. The total is an
`atomic.Int64`, so each `Add` happens as one indivisible step and no update is
lost. The result is always 10000.
- **Deadlock:** none possible, as no locks or blocking operations are used apart
  from the WaitGroup.
- **Fairness:** each goroutine does a fixed amount of work and always finishes.

## mutex.go
The same task, but the total is a plain `int64` protected by a Mutex. Each
goroutine locks before `total++` and unlocks after, making it a critical section.
- **Deadlock:** every `Lock` is followed by an `Unlock` and nothing blocks
  while the lock is held.
- **Fairness:** Go's Mutex switches to starvation mode if a goroutine waits
  longer than 1ms, handing the lock directly to the longest waiter.

## semaphore.go
A counting semaphore built from a buffered channel of size 5. `Acquire` puts
an item in the channel and blocks when it is full. `Release` takes one out.
20 tasks run with at most 5 at a time (a multiplex).
- **Deadlock:** `Release` is deferred, so a slot is always returned.
- **Fairness:** goroutines blocked on a full channel are woken in the order
  they arrived.

## sem-ex.go
The worker pool example from `golang.org/x/sync/semaphore`. A weighted semaphore
allows one worker per CPU. At the end, `main` acquires every permit, which only
succeeds once all workers have finished.
- **Deadlock:** every worker releases its permit with `defer`.
- **Fairness:** the semaphore serves waiting goroutines in order.

## signalling.go
Two goroutines synchronise through an unbuffered channel. `StuffOne` sends
and `StuffTwo` receives, so both print Part A before either prints Part B.
- **Deadlock:** there is exactly one send and one receive.
- **Fairness:** both goroutines run to completion.

## Known issues
None known.

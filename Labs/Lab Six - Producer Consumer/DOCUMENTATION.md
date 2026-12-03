# Lab Six - Producer Consumer - Documentation

## How it works
One producer puts 20 tasks into a finite buffer and 4 workers (the consumers)
take them out and square each value. `main` prints each result as it arrives.

The buffer is a buffered channel of size 8. It does the job of the three
semaphores from the slides:
- **mutex:** the channel controls access to the buffer itself.
- **items:** a receive blocks while the buffer is empty.
- **spaces:** a send blocks while the buffer is full.

## Shutting down
- **Normal finish:** the producer closes `tasks` after the last task. Workers
  finish what's left in the buffer, then stop. Once every worker has stopped,
  `results` is closed, which ends `main`'s loop.
- **Early finish:** closing `done` stops the producer and every worker, even if
  they are blocked, because every blocking send is in a `select` with
  `case <-done`.

## Why it can't deadlock
No locks are used. The producer always closes `tasks` when it stops, so workers
never wait forever for more work. `results` is closed only after every worker has
stopped, so `main` never waits forever for more results.

## Fairness
Workers waiting on an empty buffer are served in the order they arrived, so
tasks are shared between them and no worker is left idle while work remains.

## Known issues
- The order of the results changes between runs, because workers finish at
  different times. This is expected.
- `Err` in `Result` is always nil, as `consume` can't fail.

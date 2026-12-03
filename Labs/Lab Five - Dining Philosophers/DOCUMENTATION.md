# Lab Five - Dining Philosophers - Documentation

## How it works
Five philosophers sit at a table with five forks. Each fork is a buffered
channel of size 1: sending into it picks the fork up (and blocks if a neighbour
has it), and receiving puts it down.

To eat, a philosopher takes a seat, picks up the left fork then the right,
eats, puts both forks down and leaves the table. A footman (a buffered channel
of size 4) lets only four philosophers sit at once.

## Why it can't deadlock
The original template could deadlock: if all five picked up their left fork at
the same time, every right fork would be taken and nobody could continue.

With the footman, at most four philosophers are seated and they share five
forks. By the pigeonhole principle, at least one of them can get both forks.
That philosopher eats and puts the forks down, which lets the others progress.
A deadlock needs all five waiting in a circle, which the footman prevents.

## Fairness
Philosophers blocked on the footman or on a fork are woken in the order they
arrived, so every philosopher eventually gets a seat and both forks.
No philosopher can starve. More than one philosopher can eat at the same time.

## Known issues
- The philosophers loop forever, so the program runs until stopped with Ctrl+C.
- `wg.Done()` in `doPhilStuff` is never reached, which `go vet` reports as
  unreachable code.

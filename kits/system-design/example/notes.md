# A URL shortener

## Requirements

- A user turns a long URL into a short one, and the short one redirects to it.
- A short link lives for five years; a link may have an alias of the user's choice.
- Redirects are fast, under 50 ms, and do not go down when a part of the system does.

## Estimates

- 100 M new links a month: about 40 writes a second, 400 at the peak.
- Reads to writes are 100 to 1: about 4 000 redirects a second, 40 000 at the peak.
- A link is about 500 bytes: 100 M × 12 × 5 × 500 B ≈ 3 TB over five years.

## Design

The load balancer spreads requests over the stateless shortener service. A redirect reads the cache
first and the links database on a miss; a new link is written to the database, and the cache takes
it on its first read.

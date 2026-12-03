# dist-sys

My solutions to the [fly.io distributed systems challenges](https://fly.io/dist-sys/).

I'm doing this to explore distributed systems and see whether I like the field or not.

Fly.io provides a Go library that handles requests and messaging, but I'm **not** using it. I decided to write everything for the node myself (reading stdin, parsing the JSON, replying), and only use their tool, Maelstrom, for testing.

The code might not be the best, but I'm doing it just for fun.

## Done so far

- Echo
- Unique IDs
- Broadcast (3a, 3b)

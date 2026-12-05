# advent of code 2026

learning Go by doing [advent of code](https://adventofcode.com/2026) in it.

i work out the solutions in my head and use voice dictation to give an exact description about the program to an LLM that's banned from helping me find the solution. it transcribes my spec to Go and answers my questions about the language. this has been a pretty fast and streamlined way to learn Go syntax and capabilites for me, i've been enjoying the process. usually after my initial solution i'll continue chatting about my approach and Go-specific optimisations afterwards.

[AGENTS.md](AGENTS.md) has the instructions i gave it, and [go-progress.md](go-progress.md) is where i keep track of the go i've picked up so far.

each day has the solution + the examples from the puzzle page as tests in its own folder.

```
go run ./day03
go test ./day03
```

puzzle inputs go in `dayNN/input.txt`.

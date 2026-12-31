# DESIGN.md — plugin-console: the word `console`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the word `console`, which this repository serves. Its rules have ids of their own, `D-CONSOLE-<n>`.

**D-CONSOLE-1 The `console` command holds a terminal on the console of a deployment:**
`charly console <deployment>` carries what the person types to the console, what the console prints back,
and the size of the window both ways. It asks the driver of the deployment for its `console` method; a
deployment that does not run, or whose driver does not serve a console, is named.

**D-CONSOLE-2 `console` changes nothing.** The caller leaves it by ending its call, at the key it names when
it begins, and the deployment runs on; ending the shell inside ends the console too.

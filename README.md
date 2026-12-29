# plugin-console

`charly console <deployment>` for OpenCharly (`subcommand:console`).

The command holds your terminal on the console of a deployment: what you type goes to the console, what
the console prints comes back, and the size of your window follows. It ends when the console ends. It
changes nothing.

## What it provides

| Key | Word | Rows |
|---|---|---|
| `subcommand` | `console` | `run` |

## How to use it

```bash
charly console <deployment>
```

It needs a deployment that is running and whose driver serves a console. The command asks the driver
for it, so `charly status` tells you whether the deployment runs.

To leave, press Ctrl-] (the command names the key when it begins): the deployment keeps running. Ending
the shell inside, with `exit` or Ctrl-D, ends the console too.

| You see | It means | Do |
|---|---|---|
| `the driver ... serves no such method` | this kind of deployment has no console | nothing was changed; use another way `charly` offers |
| any other error on stderr, exit 1 | the deployment could not be looked up, or the console failed | run `charly status` |
| the line naming the key, then nothing | you are on the console and it has printed nothing yet | press Enter, or leave with Ctrl-] |

Do not go around `charly` with `podman exec` or `docker exec`.

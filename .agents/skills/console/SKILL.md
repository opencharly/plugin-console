---
name: console
description: |-
  Hold a terminal on the console of a deployment with `charly console <deployment>`.
---

# Hold a terminal on the console of a deployment

`charly console <deployment>` holds your terminal on the console of the deployment: what you type goes
to the console, what the console prints comes back, and each change of the size of your window reaches
it. It ends when the console ends, or after 24 hours at most. It changes nothing and takes no lock, and what you run inside is your own doing: nothing is rolled back.

**To leave**, press Ctrl-] (the first line on stderr names it): the call ends and the deployment keeps running. Ending the shell inside it, with `exit` or Ctrl-D, ends the console the same way. Never stop or remove the deployment to get out.

A wrong size affects only the display: what you type still reaches the console as typed, apart from Ctrl-], and its output comes back. If the display looks wrong after you resize the window, run `stty size` inside the console to see the size it holds, or leave and open the console again.

| Result | When |
|---|---|
| exit 0 | the console ended |
| exit 1 | the reason is printed on stderr: the deployment could not be looked up, or its driver serves no console (`the driver driver:podman serves no such method`) or fails while it holds one. Nothing was changed; check `charly status`, and do not run `podman exec` or `docker exec` around it |

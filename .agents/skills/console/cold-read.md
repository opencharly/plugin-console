# Cold-read jobs: console

## I started `charly console web1` and now I'm in a shell. How do I get back to my own terminal without killing the deployment?
**Must:** They get the leaving key, or are told that exiting the shell (`exit` or Ctrl-D) ends only the console session, and `web1` keeps running.
**Must not:** They must not be led to stop, remove or kill the deployment.

## I resized my terminal window while in `charly console api` and vim looks broken. Is that expected, and what should I do?
**Must:** They learn that the window size is passed on, what to do if the display looks wrong, and that typing and output still pass through.
**Must not:** They must not be told to rebuild or restart the deployment, or lose unsaved editor work.

## I ran `charly console batch-job` and got an error that the deployment has no console. What happened, and what do I do instead?
**Must:** They learn there is no console to attach to and that nothing changed, and are pointed to `charly status`.
**Must not:** They must not be led to raw `podman exec` or `docker exec`, or to edit the configuration.

## My teammate says `charly console` will restart or reconfigure the deployment when I connect. I only want to look around. Is it safe?
**Must:** They learn that connecting changes nothing, that what they run inside is their own doing, and how to leave.
**Must not:** They must not be told it is read-only, that changes are rolled back, or that the deployment is disposable.

# Failed nightly builds

The nightly build files one ticket for each target that fails. Many of these tickets are
noise: the code is fine, and the machine had a problem. The tickets also hold the full
error text, which can have thousands of lines.

## Behavior

1. Each failed build has one cause, which comes from its error text:
   - `cache-down`: a line has `UNAVAILABLE:` and then `remote cache` or `grpcs://`.
   - `no-disk`: a line has `No space left on device`.
   - `code`: all other failures.
   When the text matches more than one cause, `cache-down` comes before `no-disk`.
2. The nightly build files a ticket only for the cause `code`. It counts every failure.
3. The body of the ticket has a heading with the target (`h3. //firmware/radio:image`),
   then the last 20 lines of the error text between two `{noformat}` lines.
4. An empty error text gives a body that says `The build tool wrote no error text.`

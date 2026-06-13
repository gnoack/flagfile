# flagfile

`flagfile` reads command line flags from files and applies them to a
`flag.FlagSet`.

## Usage

To use it, define your flagfile flag:

```
flagfile = flag.String("flagfile", "/etc/foo.conf", "Configuration file path")
```

Right after parsing the flags, parse the contents of the flagfile:

```
flag.Parse()
flagfile.Parse(*flagfile)
```

## Flagfile syntax

The flagfile is a plain text file that lists the flags in the same
syntax as they are accepted on the command line.

Empty lines and comments starting with `#` are permitted.

### Example

```
# Server socket address
-listen.net=unix
-listen.addr=/var/run/foo.sock

# Logging
-verbosity=99

# Whitespace does not need escaping
-all.your.base=Are belong to us!

# Boolean argument values must be spelled out
-yolo=true
```

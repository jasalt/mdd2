# Jolt reference implementation

This directory retains the original Jolt implementation of `mdd2`. It uses
`markdown-clj` to find D2 fences and invokes an external `d2` executable for
each block.

## Run

```sh
JOLT_FEATURES=clj,jolt,default jolt -M:run [FILE]
```

## Build

```sh
JOLT_FEATURES=clj,jolt,default jolt build -m mdd2 -o mdd2
```

`deps.edn` keeps the optimized, tree-shaken profile used by the platform
comparison. The local `clj-yaml` shim replaces markdown-clj's unused optional
YAML-front-matter dependency.

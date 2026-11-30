# Clarify stable installation versus checkout examples

Status: implementation and local checks complete; awaiting hosted CI.
Base: `61ec7fad2458340804c06d2209c8cc5e745531ea`.

The public README shows examples newer than the tagged Go module. Clarify the
two entry points so a new reader can get the basic Quick Start running with
the release and find the responsive, AutoGrid and ClipView sources on main.
Only README and this record are in scope. No release, dependency or consumer
changes.

Verify latest module resolution and exercise the README Quick Start in a
fresh consumer. Check feature availability independently at both revisions
and verify checkout example paths. Keep the checkout requirements explicit.

## Validation

The Go proxy selected v0.1.2 in a fresh module. With Go 1.25.5,
the exact README Quick Start ran and printed all four panel labels.
The same version ran the responsive demo from the source checkout
in snapshot mode. On Go 1.27.4, an external compile probe found
neither ClipView nor AutoGrid at v0.1.2, and compiled with both when
using the checkout. All three source demos ran in snapshot mode.

Formatting, tidy with an unchanged dependency graph, vet, build and
the full race suite passed locally on Go 1.27.4. No code, module
manifest, tag or downstream repo changed.

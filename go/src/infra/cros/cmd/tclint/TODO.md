# Implementation plan scratchpad

## Features

* Lint `DUTCondition`
    * Parse and Check incoming expression

## Refactors

* Split `metadata/lint.go`, convert free functions to more readable types.
* Reorganize diff tests into a directory tree.

## (Bug) Fixes

* Return non-0 return code on lint failure.

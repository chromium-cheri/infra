# Glossary

## Blink

Chrome's rendering engine. Forked from [WebKit](#WebKit) in 2013.

- [Source](https://chromium.googlesource.com/chromium/src/+/master/third_party/WebKit)

## Buildbot

A continuous integration framework that orchestrates builds. It is currently
being replaced by [LUCI](#LUCI).

- [Homepage](https://buildbot.net/)
- [Documentation](http://docs.buildbot.net/current/index.html)

## Chops

Short for Chrome Operations.

## Gerrit

The current code review system.

Named after Dutch designer Gerrit Rietveld.

- https://chromium-review.googlesource.com

## Go

A compiled language used by all new projects in [Chops](#Chops). [LUCI](#LUCI) and
[Sheriff-o-Matic](#Sheriff-o-Matic) are written in Go, for example.

## LUCI

Stands for Layered Universal Continuous Integration. Primary features include
automatic sharding to run tests in O(1) time. Built as a replacement for
[Buildbot](#Buildbot).

- [GitHub project](https://github.com/luci)
- [Documentation (forthcoming)](http://luci.github.io/)

## PolyGerrit

A Polymer front-end for [Gerrit](#Gerrit).

## Python

Is the language much of infra's tools are built with, however new projects
must use [Go](#Go).

Python has a strong lineage in web platform infrastructure development. Much
of [WebKit](#WebKit) and [W3C](#W3C)'s infrastructure is written in Python.

## Recipe

These are source files written in a [Python](#Python) DSL that describe what
steps a build should run.

- [Documentation](/doc/users/recipes.md)

## Rietveld

The deprecated code review system Chromium used for many years.

Named after Dutch designer Gerrit Rietveld.

- https://codereview.chromium.org/

## Sheriff

A sheriff is someone who monitors builds to make sure the tree is always green.

## Sheriff-o-Matic

A tool to make the lives of Chromium [Sherrifs](#Sheriff) easier.

- https://sheriff-o-matic.appspot.com

## W3C

The World-Wide-Web Consortium.

The [web-platform-tests](#web-platform-tests) are in a W3C repository.

## WebKit

The rendering engine that powered Chrome until 2013 and currently powers Safari.

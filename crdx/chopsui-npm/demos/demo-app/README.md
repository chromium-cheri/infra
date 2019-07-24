# ChOpsUI Demo Application

This is a minimal app that demonstrates:
- typescript
- webpack
- sourcemaps
- protobuf support
- @chopsui npm package components

TODO:
- Redux in TypeScript

## Quick Start
```
npm ci
npm run build:proto
npm run start:dev
```

Then point your browser at the `Project is running at` URL it spits out to the console, e.g. http://localhost:8082

The `start:dev` command will run a webpack devserver in "watch" mode, so changes you
make to any of the source files should automatically be reprocessed (compiled, bundled etc)
and the browser window you have open to the devserver should automatically reload itself.

## TypeScript

`ts` is pretty noisy and generates a lot of junk files alongside your source, so we ignore it for git purposes (see `.gitignore` for details).

- `*.d.ts` are type declaration files. These are kind of like header files.
- `*.ts.map` and `*.js.map` are sourcemap files. Indespensable for interactive debugging, but otherwise ignorable. See Source Maps section below.
- `.tsbuildinfo` some diagnostic info about your compile.

You can run `npm run lint` to run the linter over the typescript code in this project.  This would be a good
presubmit check, actually.

TODO: Link to more formal TypeScript guidelines for ChOps Apps.

## WebPack

The `npm run start:dev` command is great for debugging and local testing, but it doesn't produce anything you can deploy to prod or other environments.
For that, there's a `npm run build` command, and it generates minified and bundled js in the ./dist directory.

## Source Maps

It's a miracle that this works at all, given the house of cards upon which it rests, but you can indeed open up Chrome Dev Tools and set breakpoints
in the original TypeScript code.  Look for the "top/webpack://" tree in the "Sources" tab of devtools. Depending on your source layout, the original
.ts file may be under different sub-trees so keep digging if you don't see it right away.

## Protocol Buffers

The `npm run build:proto` command will run protoc with the [`ts-protoc-gen`](https://www.npmjs.com/package/ts-protoc-gen)
extension to generate typescript bindings for the message and service definitions in demo.proto.

This will place the generated typescript files in `./generated` and create the directory first if necessary. This
directory is git ignored because it can be entirely reconstructed from existing source files.

Note that you have to have `protoc` installed before this will work. That's beyond this README file, but if you're
working on ChOps code you should already have it in your environment.

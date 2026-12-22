The subject's part, for TypeScript, whose toolchain is the one you can run: Node 26.15.0, which runs
a `.ts` file by stripping its types, with no build, and tsc 7.0.2, TypeScript's native compiler,
with @types/node 26.6.12. The course's container has no network to install a package: a task of
TypeScript runs there with Node's standard library, a module and its tests in `*.test.ts` beside it,
of `node:test` and `node:assert`.
Node strips types and runs what is left, so it runs the syntax that erases alone: an `enum`, a
`namespace` with code, a parameter property `constructor(private x: number)` stop it with an error.
A module imports another of the lesson by its file, `./counter.ts`.
A lesson is a folder with a `package.json` of `{"type": "module"}` and a `tsconfig.json` whose
`compilerOptions` are `"module": "nodenext"`, `"strict": true`, `"noEmit": true`,
`"allowImportingTsExtensions": true`, `"erasableSyntaxOnly": true`, `"verbatimModuleSyntax": true`
and `"types": ["node"]`: since TypeScript 6 no package of types is taken unless `types` names it,
and `erasableSyntaxOnly` makes tsc report the syntax Node does not run.
`node --test` runs a lesson's tests: the test files of the folder it runs in and below it, such as
`*.test.ts`, or the files it is given; `--test-name-pattern=expression` runs some of them, and a flag that takes a
value is given with `=`.
`tsc --noEmit` checks the types of the project of the nearest `tsconfig.json` at or above the folder
it runs in, and takes no file on its command line while there is one; it reads no `--flag=value`,
and its switches of strictness, such as `--noUncheckedIndexedAccess`, are given bare.
The IDE's language service is code-server's own TypeScript 6.0.3, which reads the same
`tsconfig.json`: an option TypeScript 7 removed, such as `"baseUrl"` or `"moduleResolution":
"node10"`, is an error of both, which `"ignoreDeprecations": "6.0"` silences in the IDE alone. The
IDE debugs a file or the tests of its
folder from the profiles of `launch`, by its own debugger, js-debug; it has no view of the tests of
`node:test`.
The event loop taking a callback, a microtask of a resolved promise running before the next
macrotask, an `async` function suspended at `await` and resumed are mechanisms better seen in
motion, on a page of the lesson (`show_page`), than in one picture.

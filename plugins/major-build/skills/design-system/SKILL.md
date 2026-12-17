---
name: design-system
description: The app's design system, in packages/design-system/ and imported from @major/design-system. Use whenever writing UI (pages, components, styles) in an app that has that package.
---

# Design system

An app with `packages/design-system/` is built with the design system its organization picked. The package is the whole system, code and docs, and the app imports it from `@major/design-system`. Paths below are relative to the package.

## Start here

Read `docs/index.md` first. It names the system and the library it's built on, says which file answers which task, and gives every docs page, component and brand asset folder one line. Then open only the files your task needs. A package without `docs/index.md` is the template's placeholder: run `major design-system add` to put the app's system in, then start here.

## Rules

- Import UI only from `@major/design-system`. A component it lacks comes as Adding a component says, never from another UI library.
- In a Next.js app, a file that imports `@major/design-system` starts with `"use client"`: some libraries' components fail to build in a server component.
- Style only with the utilities `docs/index.md` says to use (usually `bg-primary`, `text-muted-foreground`; a library that owns the look brings its own), never with raw colors or arbitrary values.
- Join class names with `cn` from `@major/design-system` when `src/lib/utils.ts` exports it, never with the app's own: a plain one reads a text style such as `text-title` as a color and drops it next to `text-muted-foreground`.
- Read a component's README and the examples it places before writing UI with it.
- For a choice the docs don't settle, follow the system's principles, which `docs/index.md` gives under Introduction.

## Adding a component

A system built on an external library (`external.library` in `design-system.json`) takes no new components: build what you need in the app by composing the system's components.

Any other system takes the component in the package:

1. `pnpm --filter @major/design-system component:add <name>` puts a shadcn component in `src/components/<name>/` and exports it from `src/index.ts`. A component of your own goes in the same layout.
2. Write its `README.md`: frontmatter naming its group (`group: Inputs`, one of the groups in the index), a first paragraph on what it's for, then its usage rules, placing each file in `examples/` with an `<Example src="<file name>" />` line.
3. Nothing in the app rewrites the index, so add the component's line to `docs/index.md` yourself, under its group in Components and in the form the other lines have: `` - **<Name>** (`src/components/<name>/README.md`): <the README's first paragraph> ``. Later sessions find the component only through the index.

## When the system changes

`major design-system update` moves the app to the latest version of its system and rewrites `packages/design-system/`: read `docs/index.md` again, then the docs your pages rely on. Moving the app to another system with `major design-system add <designSystemId>` follows the `design-system-migration` skill.

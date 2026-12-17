---
name: design-system-builder
description: Build and edit a Major design system, a package that is its whole repo (tokens, fonts, components, docs and brand assets), on the template's shadcn components or on an npm component library. Use in a chat that edits a design system.
---

# Building a Major design system

A design system is a package, the whole of its repo, `/workspace/design-system` in its sandbox. The sandbox's preview is the showcase, which renders whatever the package holds; apps get the package, zipped when the system is published.

## Work fast

Building a system is filling in known files, not research.

- This skill is the whole convention: `major validate` names every rule a change breaks, with the fix.
- Read a library's docs or types only for the components you document, never its whole `node_modules` tree.
- Write all the files, then run `major validate` once and fix what it reports.
- With more than a few component folders, write one yourself, then hand the rest to parallel subagents in batches, each given the Components section below and your folder as the model.

## Pick the source

The tokens are the system's look, and its showcase is drawn in them: a system never keeps the template's tokens, which are Major's base look. They come from the brand when the user gives one, otherwise from the default theme of the library the system is built on; with neither, ask the user.

- **The user's tokens on the template's shadcn components**: change `design-system.json` (Tokens), then the components and docs the brand changes.
- **An npm component library** (Mantine, Carbon, MUI, Chakra, Ant...), restyled by the tokens or used as it ships: follow [references/component-library.md](references/component-library.md).
- **Brand materials** (a site, brand book, screenshots, logo files; a Figma link can't be read, so ask for exported frames): take everything the brand defines, then build on one of the two above, even when the user names only some of it:
  - The tokens: colors for light and dark, fonts, radius, spacing, shadows. From a site, `curl` the page and its stylesheets in the sandbox: WebFetch summarizes and loses exact values.
  - Its principles and its usage and voice rules, placed as Where a request goes says.

Whatever the source, take the brand's logo files (Assets); files the user attaches, as they are. From a site or a package, first check every place with brand material: brand, press, media kit and assets pages (linked from the footer, often `/brand` or `/press`, or under the system's own path, as `vercel.com/geist/brands`), brand book or Figma exports, the package's own assets, the docs of the brand's own library. Only when none has the files, fall back to the site's header `<svg>` or `<img>` and its `<link rel="icon">` favicon. Never take a third-party library's (Mantine, Carbon) logo.

## Package layout

```
design-system.json      tokens, fonts, the library it's built on
tokens.css              written from design-system.json; never edit
layers.css              the cascade layer order apps import first; a library's own layers go between base and components
styles.css              opens with @import "./tokens.css" and the two @source lines; keep them
src/index.ts            the package's exports
src/provider.tsx        DesignSystemProvider, which apps wrap their root in
src/lib/utils.ts        cn, told the system's text styles, radii and shadows; source imports cn from here, never from cn or tailwind-merge
src/next.tsx            what Next.js apps import DesignSystemProvider from; re-exports it unless the library needs more
src/tokens.ts           written from design-system.json for a library the tokens drive; never edit
src/components/<name>/  README.md, examples/*.tsx, and the source unless a library supplies it
docs/<folder>/*.md      introduction, foundations, guidelines, then the sections the user named
docs/index.md           written from the package; never edit
assets/                 the brand's logo, mark, their dark versions and favicon, and folders of other brand files
fonts/                  font files for `"source": "file"`
```

The dev server rewrites `tokens.css`, `src/tokens.ts` and `docs/index.md` on every change. `docs/index.md` is the map app-building agents start from: a docs page's line is its frontmatter `description`, and a component's line is its README's first paragraph. Leave `id`, `name`, `description` and `schemaVersion` in `design-system.json` as they are: the platform writes them, and the user renames the system in its settings. After changing `package.json` dependencies, run `pnpm install`.

## Where a request goes

A request usually spans several layers: "make it airy" is spacing tokens, a layout rule and a principle. Put each part on the most formal layer that can hold it, since an app's builder follows code more reliably than prose:

1. A value: a token (Tokens).
2. UI apps repeat, composed ones included: a component (Components), never a recipe in the docs.
3. A rule you could check on a screenshot or in the code (when to use what, how to combine it): `guidelines/`.
4. Only what none of these can hold, how the system should feel and what it puts first: a principle in `introduction/`, with what it means on a page, each consequence also made in 1–3. A principle with no consequence changes nothing.

## Tokens

In `design-system.json`:

- `color.primitives`: palettes, `{ "teal": { "500": "oklch(0.6 0.1 185)" } }`.
- `color.semantic`: each value is a primitive reference (`"teal.500"`), a CSS color, or `{ "light": ..., "dark": ... }`, and becomes a utility (`bg-primary`, `text-primary-foreground`). Required: `background` and `foreground`; `card`, `popover`, `primary`, `secondary`, `muted`, `accent` and `destructive`, each with its `-foreground`; `border`, `input` and `ring`. Pick each foreground to read on its pair in both schemes. Dark mode is the `dark` class on `<html>`: `tokens.css` switches every semantic variable under it, so whatever is built on the variables follows.
- `typography.fonts`: `sans` and `mono` are required, each with an optional `fallback` stack:
  - `{ "family": "Inter", "source": "google", "weights": "400;500;600" }`
  - `{ "family": "Inter Variable", "source": "npm", "package": "@fontsource-variable/inter" }`, with the package added to `dependencies`
  - `{ "family": "Brand Sans", "source": "file", "files": [{ "path": "fonts/BrandSans-Regular.woff2", "weight": "400" }] }`
  - `{ "family": "Segoe UI", "source": "system", "fallback": "-apple-system, BlinkMacSystemFont, Roboto, sans-serif" }`: a library's system stack, installed on the device so nothing loads; a font name in `family`, the rest of the stack in `fallback`
- `typography.scale` (`{ "sm": { "size": "0.875rem", "lineHeight": "1.25rem" } }`) gives `text-sm`. `typography.styles` (`{ "title": { "font": "sans", "size": "xl", "weight": 600, "tracking": "-0.025em" } }`) gives `text-title`; its `font` is a key of `fonts` and its `size` a key of `scale`.
- Optional groups: `spacing`, `radius`, `border`, `elevation` (`shadow-*`), `layout` (`breakpoints`, `container`, `grid`), `motion` (`duration`, `easing`) and `iconography` (`library`, `sizes`, `stroke`).

## Components

A component is a folder in `src/components/`, named in kebab-case after its export (`text-input/` for `TextInput`):

- **Own source** (the template's shadcn components, `component:add`, or your own): `.tsx` files that start with `"use client"`, exported from `src/index.ts` as `export * from "./components/<name>/<file>";`. `pnpm component:add <name>` puts a shadcn component in `src/components/<name>/` and exports it; one of your own goes in the same layout. Its README is below; the dev server writes the index.
- **From a library**: no source, only the README and examples. The showcase reads the props from the library's types.

`README.md`:

- Frontmatter `group:`, one of Brand, Actions, Inputs, Data display, Feedback, Navigation, Overlays or Layout.
- A first paragraph saying what the component is for, in one or two sentences: it is the component's line in the index and on its showcase card.
- Then when to use it, its variants and states, and do and don't. Place the example that shows each on its own line: `<Example src="variants" title="Variants" layout="row" />`, where `src` is a file in `examples/` without `.tsx` and `layout` is `row` (the default), `column`, `center` or `full`. Place every example file once.

An example file has an `export default function`, imports only from `@major/design-system`, and shows product content ("Delete customer", not "Button").

## Docs

A page is `docs/<folder>/<file>.md` and opens with a `description:` frontmatter line, its line in `docs/index.md`. Its title is the first `# ` line, else the file name without its number (`02-forms.md` is "Forms"). Docs tell an app's builder what to do, not how the system was made.

- `introduction/`: what the system is for, and its principles, whose page's `description` names them all so every builder reads them in the index. `cover.preview.tsx`, with a default export, is the showcase cover.
- `foundations/`: `<group>.md` (`color.md`) explains a token group and opens its showcase section; other files there are pages of their own.
- `guidelines/`: the rules of layer 3.
- A section the user names: its own folder of pages, after Guidelines.

## Assets

- The brand's own files sit at the top of `assets/`, the ones the brand has: `logo` (the full logo, the symbol with the name), `logo-dark` (its version for dark backgrounds), `mark` and `mark-dark` (the symbol alone, never named `logo`), each `.svg`, `.png` or `.webp`, and `favicon` (`.svg`, `.png` or `.ico`). Take them exactly as the brand publishes them: never recolor, crop, trace or convert one, and never make a mark, a dark version or a favicon the brand doesn't have. A `currentColor` SVG takes the text color on a page but renders black as a file in `<img>`: it is not a dark version. Take the SVG when there is one, otherwise the largest raster. With a logo, `src/components/logo/` documents a `Logo` component (group Brand). When the brand's library exports one, the folder is source-less like the library's other components: never write a second one. Otherwise add `logo.tsx`: it imports the files and renders them as `<img>`, a dark version under the `dark` class (`dark:hidden`, `hidden dark:block`), with `variant: "full" | "mark"` only when the brand has a mark. Without a dark version the logo shows as it is in dark mode: say so in your reply.
- Other brand files (illustrations, photos, patterns, textures) go in a folder of `assets/` whose `README.md` first paragraph says what they are and when to use them. Apps import one as `@major/design-system/assets/<folder>/<file>` and show it as it is. A file pages place in a set way, as a hero background or a section's pattern, also gets a component in group Brand that imports it, as `Logo` does, and holds the placement: position, size, its dark version, what sits on it. The folder's README names that component, and when pages use it is a rule in `guidelines/`.

## Package rules

- No `next/*` imports, no `@/` imports (an app resolves `@/` to its own source; import the package's files by relative path) and no `import.meta.env` in `src/` or `docs/`: the package has to run in any app. Only `src/next.tsx`, which Next.js apps alone import, may use `next/*`; `package.json` never names `next`, which pnpm would install in every app on the system.
- `react`, `react-dom`, `@types/react` and `@types/react-dom` are `peerDependencies` (`^19`), never `dependencies` or `devDependencies`: the app's copy serves the package, and a second copy breaks the app's types when its React differs.
- Keep the name `@major/design-system` and the `exports` of `package.json` (`"."` is `./src/index.ts`, `"./next"` is `./src/next.tsx`, `"./layers.css"` is `./layers.css`, `"./styles.css"` is `./styles.css`, `"./assets/*"` is `./assets/*`).

## Finish

1. `major validate`, and fix everything it reports.
2. Look at the pages you changed in both schemes: `major app browser navigate "/components/button?theme=dark"` (or `light`), then `major app browser screenshot`. The sandbox browser can't click the showcase's switch; never edit the package to change the scheme.
3. `major push -m "<notes>"`.
4. `major publish` releases a new version of the system for apps to adopt. Publish only when the user asks; they can also publish from the panel.

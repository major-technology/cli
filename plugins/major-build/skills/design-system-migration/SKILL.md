---
name: design-system-migration
description: "Moving an app to another design system with `major design-system add <designSystemId>`. Use before running that command, and until every page is rebuilt with the new system."
---

# Moving an app to another design system

`major design-system add <designSystemId>` replaces `packages/design-system/` whole. The app still imports from `@major/design-system`, but the names behind it change: each system has its own components, props, styling utilities and icons. The build only catches a name the new system doesn't export. A usage that still compiles can be wrong: a `Card` holding a metric compiles in a system that has its own component for metrics, and a `Badge` compiles where the new system shows statuses with a `Tag`. So move every usage by its role on the page, never by what the compiler reports.

## 1. Inventory, before the switch

While the old package is still in place, write `.session-files/design-system-migration.md` (the sandbox git-ignores `.session-files`), one line per role, not per usage: `role | old usage | files`.

- **Role**: what the usage does on the page, in plain words ("a metric with its trend", "a row's status", "details of the selected row beside the table", "confirm a destructive action"). Take it from the old component's README and from the page itself.
- **Old usage**: the component and the props that carry the role (`variant`, `size`, `tone`).
- **Files**: every file with that usage. `grep -rln "@major/design-system" frontend/src` lists the importing files (`app components lib` in place of `frontend/src` in a Next.js app).

Add lines for the app's styling: the utilities and tokens it uses (`bg-primary`, `text-muted-foreground`), the library's own styling (Mantine style props such as `c="dimmed"`, `cds--` classes) and its icons.

## 2. Switch

Run `major design-system add <designSystemId>`. It replaces the package, installs it, records the app's version, commits and restarts the preview. The old package stays in git, at `git show HEAD^:packages/design-system/<path>`.

An app from before design systems has no old package: its stylesheet (`frontend/src/styles.css`, or `app/globals.css` in a Next.js app) doesn't import `@major/design-system/styles.css`. Its own components in `components/ui/` (under `frontend/src/` in a Vite-Hono app) and its `theme.css` take that place in the inventory. `add` makes the package a dependency of the app's UI; wire the UI to it as the templates do:

- In the stylesheet, keep `@import "tailwindcss";`, import `@major/design-system/layers.css` above it, and import `@major/design-system/styles.css` in place of the theme import, the font imports and the token blocks (`@theme inline`, `@custom-variant dark`, the `@layer base` defaults), which it brings.
- Wrap the UI in `DesignSystemProvider`: around the router in `main.tsx`, from `@major/design-system`; in a Next.js app around `{children}` in `app/layout.tsx`, from `@major/design-system/next`, with the theme's font class dropped from `<body>`.
- In a Next.js app, add `packages/design-system` to `ignorePatterns` in `.oxlintrc.json`: the app's lint covers the whole repo, and the package is checked by its own `major validate`, not by the app's rules.
- Delete the old components, `theme.css` and a Next.js app's `lib/theme.ts` once nothing imports them, and the dependencies only they used.

## 3. Map

Read the new package's `docs/index.md`, then for each role the README of the component the index offers for it. Write the new component and its props into every line. Choose by what the README says the component is for, never because its name or props match the old one. When the new system has nothing for a role, compose it from its components as its docs say, or add a component to the package (the `design-system` skill, "Adding a component"); never build it in the app.

## 4. Rewrite

Go through the inventory line by line and rewrite every usage to its mapped component, the ones that still compile included, by the `design-system` skill's rules. Replace the old styling with the utilities the new `docs/index.md` names, and the old icons with the new system's.

Done when:

- every line of the inventory is checked off;
- no old-library class, style prop or icon is left in the app's UI;
- the build passes;
- every page looks right in the preview: `major app browser navigate <path>`, then `major app browser screenshot` and `major app browser console`;
- the inventory file is deleted.

From then on, the `design-system` skill applies as for any UI work.

# Building on a component library

The system re-exports an npm component library (Mantine, Carbon, MUI, Chakra, Ant...). Apps import the library only from `@major/design-system`, so its setup reaches every screen.

First decide who owns the look, and set it as `external.theming` in step 2:

- `"tokens"` (the default): the library has a theming API (a theme object or CSS variables), so the system's tokens restyle it. Follow the steps below. Working files for steps 3 to 6: [mui.md](mui.md), [ant-design.md](ant-design.md), [mantine.md](mantine.md), [chakra.md](chakra.md) and [carbon.md](carbon.md); another library takes the same steps with its own theming API.
- `"library"`: the library's look is fixed. Its docs forbid restyling it, it has no theming API, or the user asks for it as it ships. The tokens then describe the library without changing it: follow the steps below with the changes in [When the library owns the look](#when-the-library-owns-the-look).
- If neither the library's docs nor the user settles it, ask the user.

`validate` checks the choice: `"tokens"` needs `src/theme.ts` or `external.cssVariables`, and `"library"` forbids both.

1. **Dependencies.** Add the library and its peer packages to the package's `dependencies`. Remove the template's shadcn components so apps have one Button: their folders and export lines, `components.json`, the dependencies only they use (`@base-ui/react`, `recharts`, `class-variance-authority`, `sonner`, `tw-animate-css`), and the `tw-animate-css` import in `styles.css`. Keep `cn` and `src/lib/utils.ts`: the system's own components and apps join class names with it. Then run `pnpm install` at the workspace root.
2. **`design-system.json`.** Set `"external": { "library": "<package>", "docs": "<docs URL>" }`. The index reads the version from `package.json`. The tokens stay the source of every value. Without brand materials they take the library's default look ([Pick the source](../SKILL.md#pick-the-source)): its light and dark palettes, font, radius steps, spacing and shadows, read from the default theme the package exports (MUI `createTheme()`, Ant Design `theme.getDesignToken()`, Mantine `DEFAULT_THEME`, Chakra `defaultSystem`), so the system and its showcase look like the library. Add a semantic color for each role the library colors that the required ones don't cover (`success`, `warning`, `info`, `link`).
3. **Theme.** Every value the library lets you theme comes from a token, never a literal, so changing a token restyles the library. How depends on what the library is themed with:
   - **A theme object** (MUI, Ant Design, Mantine, Chakra): build it in `src/theme.ts` from `src/tokens.ts`, which the dev server writes from `design-system.json`, and pass it to the library's provider. Set `external.tokenFormat` to the form the library takes tokens in ([Theme objects](#theme-objects)). `validate` checks that `src/theme.ts` imports `./tokens` and writes no color of its own.
   - **CSS variables** (Carbon's `--cds-*`): map them in `external.cssVariables`, a token (`"--cds-interactive": "color.primary"`) or any CSS value (`var(--radius-md)`); `tokens.css` switches the color variables under `.dark`. They land unlayered in `tokens.css`'s `:root`, so they beat the library's own values in the components layer. Map the variables of each role, not every variable the library has. There is no `src/theme.ts`.

   `docs/index.md` tells apps to style library components only through `src/theme.ts` when that file exists, and only through the tokens otherwise.
4. **`src/provider.tsx`.** Starts with `"use client"`. `DesignSystemProvider` wraps its children in the library's provider with the theme, and keeps the library's own color scheme on the `dark` class of `<html>`, which apps and the showcase toggle. Next.js apps import it from `src/next.tsx`, which keeps the template's re-export when the library's styles are a stylesheet. A library that renders its styles from JS puts the server's in the page's `<head>` there with `useServerInsertedHTML`: Emotion's (MUI, Chakra) with the registry in [emotion.md](emotion.md), Ant Design's cssinjs as [ant-design.md](ant-design.md) shows. `next/navigation` is the app's Next; for the package's own type check, `tsconfig.json` maps `"next/navigation": ["./types/next-navigation.d.ts"]` in `paths`, a stub of what `src/next.tsx` uses:

   ```ts
   /** The Next.js API src/next.tsx uses, for the package's own type check: in an app, next/navigation is the app's Next. */
   export declare function useServerInsertedHTML(callback: () => import("react").ReactNode): void;
   ```
5. **`styles.css`.** Keep the first lines. Import the library's CSS right after `tokens.css` into the components layer, `@import "<library>/styles.css" layer(components);`, so Tailwind utilities still win over it. A library that injects its styles from JS has no CSS to import: [Theme objects](#theme-objects) says how its styles go below the utilities. A prebuilt stylesheet that loads its own fonts or resets elements fights `tokens.css` and Tailwind's base styles: compile it from the library's Sass with those parts off, and commit the result with the script that builds it. In `@layer components`, point the library classes that paint fixed colors at tokens.
6. **`src/index.ts`.** `export * from "./provider";`, `export * from "./lib/utils";`, the theme's exports if any, then `export * from "<library>";` and the library's hooks or icons package if it has one.
7. **Components.** A source-less folder for each component the system documents, named after the library's export in kebab-case (`TextInput` is `text-input/`), with a README and examples. Cover what apps reach for: Button, TextInput, Select, Checkbox, Switch or Toggle, Card or Tile, Table, Tabs, Modal, Tooltip, Alert or Notification, Badge or Tag. The index sends agents to the library's docs for every other component. Each README's first paragraph ends by saying it is the library's component themed with the system's tokens; its rules name the `color`, `kind` or `variant` values the system allows. Components of the system's own, built from the library's (a page header, a filter bar), keep their source as the template's do, but none exports a name the library exports: the library's comes first, and `validate` rejects the duplicate.
8. **Docs.** Add `docs/introduction/02-using-<library>.md`: the provider already sets the library up (no second provider, no import of its CSS), import from `@major/design-system` only, style through props, tokens and `src/theme.ts`, and a table from each token to what it drives in the library. Update the foundations and guidelines pages whose advice the library changes, and rebuild `docs/introduction/cover.preview.tsx` with the library's components.
9. **Assets.** When the library is the brand's own system, its package or docs are where the logo files and the Logo component come from: take them as Assets in SKILL.md says.

## Theme objects

`src/tokens.ts` holds every token in one shape, and `external.tokenFormat` picks its form:

- `"variables"` (the default): each token is its CSS variable: `tokens.color.primary` is `"var(--primary)"` and `tokens.radius.md` is `"var(--radius-md)"`. `tokens.css` switches the colors under `.dark`, so one theme serves both schemes.
- `"values"`: colors are hex, one set per scheme (`tokens.color.light.primary`, `tokens.color.dark.primary`); lengths are pixels (`tokens.radius.md` is `8`); fonts are their font stacks; shadows are as written, so the shadow color in them still switches. The provider gives the library the theme of the scheme the `dark` class on `<html>` names.

Use `"values"` only for a library that computes from the tokens it's given (shades, hovers and text from a color, smaller and larger steps from a size) and can't read a `var()`. For a library not listed below, read its color and size helpers, or try a `var()` color and size in its theme: an error, black or gray where the color should be, or `NaN` in a size means `"values"`.

A library that injects its styles from JS outranks Tailwind's utilities, which sit in a cascade layer, so its styles, global ones included, beat an app's `className` and markup. Put its styles in a layer of their own and name it in `layers.css`, between `base` and `components`: apps import that file ahead of Tailwind, and the first order declared wins. That holds for a library that appends its `<style>` tags to `<head>`. One that inserts them at its top, ahead of every app stylesheet, also declares the same order from `src/provider.tsx` through its own global styles, and `validate` checks that the two match. MUI does, and so does any Emotion cache with `prepend`; for a library not listed, its style engine's options say where it inserts (`insertionPoint`, `prepend`, `injectFirst`).

### MUI 9: `"variables"` ([mui.md](mui.md))

- `cssVariables: { nativeColor: true }` makes MUI derive hover, light, dark and contrast colors in CSS. Without it, a `var()` color throws.
- The same palette goes in `colorSchemes.light` and `.dark`, with `colorSchemeSelector: "class"`. `ThemeProvider` gets `colorSchemeNode={null}` and `storageManager={null}`, or MUI writes a scheme class of its own on `<html>`.
- Its styles go in layer `mui` with `StyledEngineProvider enableCssLayer`, at the top of `<head>`: `GlobalStyles` declares the order too.
- Apps color with `theme.alpha()`, `theme.lighten()` and `theme.darken()`, never the imported helpers, which throw on a variable: say so in `02-using-mui.md`.

### Ant Design 6: `"values"` ([ant-design.md](ant-design.md))

- It builds its palettes, hovers, backgrounds and borders from its seed colors in JS. Its color parser reads hex, rgb and hsl only, and turns anything else, `var()` and `oklch()` included, into black without an error.
- Its sizes (`borderRadius`, `fontSize`, `controlHeight`) are pixel numbers it computes from; `fontFamily` and `boxShadow` pass through as strings.
- Dark is a second theme on `theme.darkAlgorithm`, which shifts the colors it's given, so the tokens' colors go back on top. The provider picks the theme by the `dark` class.
- Its styles go in layer `antd` with `StyleProvider layer` from `@ant-design/cssinjs`. In Next.js they reach the server-rendered page only through `src/next.tsx`.

### Mantine 9: `"variables"` ([mantine.md](mantine.md))

- A palette entry may be a `var()` but not a `color-mix()`, which Mantine reads as black: define the shades in `cssVariablesResolver` and put their variables in the palette.
- `autoContrast` reads every variable as a dark color, so it stays off, and `variantColorResolver` puts the foreground token on filled colors.
- Mantine's own styles switch on its `data-mantine-color-scheme` attribute: `forceColorScheme` keeps it on the `dark` class.
- Its stylesheet goes in `layer(components)` (step 5).

### Chakra UI 3: `"variables"` ([chakra.md](chakra.md))

- It computes nothing from colors: a token reaches its CSS variable as written, and its `_dark` condition is the `dark` class.
- Its defaults give `bg`, `fg`, `border` and the shadows a light and a dark value, which beat a plain token: set them under `semanticTokens`. `colorPalette="primary"` reads the roles `solid`, `contrast`, `fg`, `subtle`, `muted`, `emphasized`, `focusRing` and `border`.
- `preflight: false`: Tailwind's preflight already resets the page.
- Its styles are in its layers `reset, base, tokens, recipes`.

## When the library owns the look

- **Step 2.** Add `"theming": "library"` and `"stylesheet"`: the stylesheet the library tells Tailwind apps to import (`"@major-tech/ui/tailwind.css"`). `tokens.css` imports it and adds nothing to Tailwind's theme, so apps get the library's utilities. Write each token as the library's variable, `var(--color-panel)`, never a literal or a primitive; `validate` checks every `var()` against the library's CSS. Pick each semantic color by role, not by name: a library's `--color-muted` may be a text color. Set the fonts to the library's and load them (`google` or `npm`) unless its stylesheet already does.
- **Step 3.** Skip it: no `src/theme.ts`, no `external.cssVariables`. Set only what the library's docs allow an app to set.
- **Step 4.** `DesignSystemProvider` wraps the children in the library's provider if it needs one, and returns them as they are otherwise.
- **Step 5.** Don't import the library's stylesheet again. Its theme may replace Tailwind's color, text and radius scales, so keep the `@layer base` lines of `styles.css` only where the library defines their utilities (`bg-background`); the dev server fails on an unknown one.
- **Steps 7 and 8.** READMEs and `02-using-<library>.md` say the components are used as they ship: the library's props and utilities as its docs name them, no restyling. The token table maps each token to the library variable it describes. Don't port the library's docs: the index links them.

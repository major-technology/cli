# MUI files

Working files from a system built on `@mui/material` 9: steps 3 to 5 of [component-library.md](component-library.md) and its `src/next.tsx`, with `"tokenFormat": "variables"`. Copy them, then adjust the palette and the shadow steps to the tokens the system has.

## package.json

Dependencies `@mui/material`, `@emotion/react` and `@emotion/styled`. MUI has no stylesheet: `styles.css` keeps the template's lines and imports nothing of MUI's.

## src/theme.ts

```ts
import { createTheme, type Overlays, type Shadows } from "@mui/material/styles";
import { tokens } from "./tokens";

// Types the ThemeProvider props of a theme with CSS variables (colorSchemeNode, storageManager).
declare module "@mui/material/styles" {
	interface CssThemeVariables {
		enabled: true;
	}
}

const color = tokens.color;
// One palette for both schemes: tokens.css switches the variables under .dark.
const palette = {
	primary: { main: color.primary, contrastText: color["primary-foreground"] },
	secondary: { main: color.secondary, contrastText: color["secondary-foreground"] },
	error: { main: color.destructive, contrastText: color["destructive-foreground"] },
	background: { default: color.background, paper: color.card },
	text: { primary: color.foreground, secondary: color["muted-foreground"] },
	divider: color.border,
};

export const theme = createTheme({
	// nativeColor: MUI derives hover, light, dark and contrast colors in CSS, so it can take variables.
	cssVariables: { nativeColor: true, colorSchemeSelector: "class" },
	colorSchemes: {
		light: { palette },
		// MUI lays a white overlay on dark Paper; the card token is already the surface.
		dark: { palette, overlays: Array.from({ length: 25 }, () => "none") as Overlays },
	},
	shape: { borderRadius: tokens.radius.md },
	typography: { fontFamily: tokens.font.sans },
	shadows: ["none", tokens.shadow.xs, tokens.shadow.sm, tokens.shadow.md, ...Array(21).fill(tokens.shadow.lg)] as Shadows,
	components: {
		// Skeleton's text variant computes its radius from a number.
		MuiSkeleton: { styleOverrides: { text: { borderRadius: tokens.radius.sm } } },
	},
});
```

## layers.css

```css
@layer theme, base, mui, components, utilities;
```

## src/material-theme.tsx

What `src/provider.tsx` and `src/next.tsx` both wrap an app in. `src/index.ts` doesn't export it.

```tsx
"use client";

import GlobalStyles from "@mui/material/GlobalStyles";
import { ThemeProvider } from "@mui/material/styles";
import type { ReactNode } from "react";
import { theme } from "./theme";

export function MaterialTheme({ children }: { children: ReactNode }) {
	return (
		<>
			{/* MUI inserts its styles ahead of the app's stylesheets, so it declares layers.css's order itself. */}
			<GlobalStyles styles="@layer theme, base, mui, components, utilities;" />
			{/* The app owns the dark class on <html>; MUI only follows it. */}
			<ThemeProvider theme={theme} colorSchemeNode={null} storageManager={null}>
				{children}
			</ThemeProvider>
		</>
	);
}
```

## src/provider.tsx

```tsx
"use client";

import { StyledEngineProvider } from "@mui/material/styles";
import type { ReactNode } from "react";
import { MaterialTheme } from "./material-theme";

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	return (
		// MUI's styles go in the `mui` layer, below Tailwind's utilities, so a className still wins.
		<StyledEngineProvider enableCssLayer>
			<MaterialTheme>{children}</MaterialTheme>
		</StyledEngineProvider>
	);
}
```

## src/next.tsx

The registry of [emotion.md](emotion.md), with this provider. It takes the place of `StyledEngineProvider`, whose cache would replace the registry's, and wraps MUI's styles in the `mui` layer as that provider does.

```tsx
export function DesignSystemProvider({ children }: { children: ReactNode }) {
	return (
		<EmotionRegistry cacheKey="mui" layer="mui">
			<MaterialTheme>{children}</MaterialTheme>
		</EmotionRegistry>
	);
}
```

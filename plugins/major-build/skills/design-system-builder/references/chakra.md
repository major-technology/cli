# Chakra UI files

Working files from a system built on `@chakra-ui/react` 3: steps 3 to 5 of [component-library.md](component-library.md) and its `src/next.tsx`, with `"tokenFormat": "variables"`. Copy them, then adjust the palettes and scales to the tokens the system has.

## package.json

Dependencies `@chakra-ui/react` and `@emotion/react`. Chakra has no stylesheet: `styles.css` keeps the template's lines and imports nothing of Chakra's.

## src/theme.ts

```ts
import { createSystem, defaultConfig, defineConfig } from "@chakra-ui/react";
import { tokens } from "./tokens";

const color = tokens.color;

export const system = createSystem(
	defaultConfig,
	defineConfig({
		// Tailwind's preflight already resets the page; two resets fight.
		preflight: false,
		theme: {
			tokens: {
				fonts: { body: { value: tokens.font.sans }, heading: { value: tokens.font.sans }, mono: { value: tokens.font.mono } },
				radii: {
					sm: { value: tokens.radius.sm },
					md: { value: tokens.radius.md },
					lg: { value: tokens.radius.lg },
					xl: { value: tokens.radius.xl },
				},
			},
			// Chakra's defaults give bg, fg, border and the shadows a light and a dark value, which beat a plain token.
			semanticTokens: {
				colors: {
					bg: { DEFAULT: { value: color.background }, panel: { value: color.card }, muted: { value: color.muted } },
					fg: { DEFAULT: { value: color.foreground }, muted: { value: color["muted-foreground"] } },
					border: { DEFAULT: { value: color.border } },
					// colorPalette="primary": the roles Chakra's components read from a palette.
					primary: {
						DEFAULT: { value: color.primary },
						solid: { value: color.primary },
						contrast: { value: color["primary-foreground"] },
						fg: { value: color.primary },
						subtle: { value: "{colors.primary/10}" },
						muted: { value: "{colors.primary/20}" },
						emphasized: { value: "{colors.primary/30}" },
						focusRing: { value: color.ring },
						border: { value: color.primary },
					},
				},
				shadows: {
					xs: { value: tokens.shadow.xs },
					sm: { value: tokens.shadow.sm },
					md: { value: tokens.shadow.md },
					lg: { value: tokens.shadow.lg },
				},
			},
		},
	}),
);
```

## layers.css

```css
@layer theme, reset, base, tokens, recipes, components, utilities;
```

## src/provider.tsx

```tsx
"use client";

import { ChakraProvider } from "@chakra-ui/react";
import type { ReactNode } from "react";
import { system } from "./theme";

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	return <ChakraProvider value={system}>{children}</ChakraProvider>;
}
```

## src/next.tsx

The registry of [emotion.md](emotion.md), with this provider. Chakra writes its own layers, so the registry adds none.

```tsx
import { DesignSystemProvider as BaseProvider } from "./provider";

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	return (
		<EmotionRegistry cacheKey="css">
			<BaseProvider>{children}</BaseProvider>
		</EmotionRegistry>
	);
}
```

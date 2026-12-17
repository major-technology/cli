# Mantine files

Working files from a system built on `@mantine/core` 9: steps 3 to 5 of [component-library.md](component-library.md), with `"tokenFormat": "variables"`. Copy them, then adjust the palettes and overrides to the components the system documents.

## src/theme.ts

```ts
/**
 * The Mantine theme, mapped onto the system's tokens. Every value comes from src/tokens.ts (generated from
 * design-system.json) as a CSS variable, never a literal, so changing a token restyles every Mantine component, in light
 * and dark.
 *
 * - Colors: `primary` and `destructive` are palettes built from their tokens; `gray` and `dark` (the palettes Mantine
 *   draws its surfaces, borders and text from) point at the semantic surface tokens.
 * - Type, radius, spacing and shadows point at the font, radius, spacing and shadow tokens.
 * - Light and dark come from the tokens too: tokens.css switches them under `.dark`, so both schemes map the same way.
 */
import {
	Card,
	Checkbox,
	Combobox,
	createTheme,
	defaultVariantColorsResolver,
	Popover,
	Tooltip,
	type CSSVariablesResolver,
	type MantineColorsTuple,
	type VariantColorsResolver,
} from "@mantine/core";
import { tokens } from "./tokens";

const color = tokens.color;

/** A palette's ten shades as CSS variables, which `cssVariablesResolver` below defines: Mantine reads a tuple entry that is a variable, not a color-mix(). */
const palette = (name: string) => Array.from({ length: 10 }, (_, shade) => `var(--ds-${name}-${shade})`) as unknown as MantineColorsTuple;

const mix = (token: string, percent: number, base: string = color.background) => `color-mix(in oklab, ${token} ${percent}%, ${base})`;

/** Shades 0–5 fade the token into the background, 6 is the token itself, 7–9 deepen it toward the text color. */
const tokenShades = (token: string) => [
	mix(token, 8),
	mix(token, 16),
	mix(token, 28),
	mix(token, 45),
	mix(token, 65),
	mix(token, 85),
	token,
	mix(token, 88, color.foreground),
	mix(token, 76, color.foreground),
	mix(token, 64, color.foreground),
];

/** Mantine's palettes that follow a token, with the text color that sits on that token. */
const TOKEN_COLORS = {
	primary: { token: color.primary, foreground: color["primary-foreground"] },
	destructive: { token: color.destructive, foreground: color["destructive-foreground"] },
} as const;

/** Mantine's gray palette: what it draws light-scheme hovers, borders and secondary text from. */
const GRAY = [
	color.muted,
	color.accent,
	color.border,
	color.border,
	color.input,
	color["muted-foreground"],
	color["muted-foreground"],
	mix(color.foreground, 75),
	mix(color.foreground, 88),
	color.foreground,
];

/** Mantine's dark palette: what it draws dark-scheme text (0–3), borders (4), hovers (5) and surfaces (6–9) from. */
const DARK = [
	color.foreground,
	mix(color.foreground, 80),
	color["muted-foreground"],
	color["muted-foreground"],
	color.input,
	color.accent,
	color.card,
	color.background,
	color.background,
	color.background,
];

/** A palette's role variables (filled, light, outline...), the same in both schemes because the tokens switch instead. */
function roleVariables(name: string, token: string) {
	return {
		[`--mantine-color-${name}-text`]: token,
		[`--mantine-color-${name}-filled`]: token,
		[`--mantine-color-${name}-filled-hover`]: mix(token, 88, color.foreground),
		[`--mantine-color-${name}-light`]: mix(token, 12),
		[`--mantine-color-${name}-light-hover`]: mix(token, 18),
		[`--mantine-color-${name}-light-color`]: token,
		[`--mantine-color-${name}-outline`]: token,
		[`--mantine-color-${name}-outline-hover`]: mix(token, 6),
	};
}

// In the light and dark blocks: Mantine's own scheme-scoped values would beat the shared block.
const schemeVariables = {
	"--mantine-color-body": color.background,
	"--mantine-color-text": color.foreground,
	"--mantine-color-bright": color.foreground,
	"--mantine-color-dimmed": color["muted-foreground"],
	"--mantine-color-placeholder": color["muted-foreground"],
	"--mantine-color-error": color.destructive,
	"--mantine-color-anchor": color.primary,
	"--mantine-color-default": color.background,
	"--mantine-color-default-hover": color.accent,
	"--mantine-color-default-color": color.foreground,
	"--mantine-color-default-border": color.input,
	"--mantine-color-disabled": color.muted,
	"--mantine-color-disabled-color": color["muted-foreground"],
	"--mantine-color-disabled-border": color.border,
	"--mantine-primary-color-contrast": color["primary-foreground"],
	...roleVariables("primary", color.primary),
	...roleVariables("destructive", color.destructive),
};

export const cssVariablesResolver: CSSVariablesResolver = () => {
	const shades: Record<string, string> = {};
	const palettes: Record<string, string[]> = {
		primary: tokenShades(color.primary),
		destructive: tokenShades(color.destructive),
		gray: GRAY,
		dark: DARK,
	};

	for (const [name, values] of Object.entries(palettes)) {
		values.forEach((value, shade) => {
			shades[`--ds-${name}-${shade}`] = value;
		});
	}

	return { variables: shades, light: schemeVariables, dark: schemeVariables };
};

/** Filled colors put the token's own foreground on top. autoContrast can't: it reads every variable as a dark color. */
const variantColorResolver: VariantColorsResolver = (input) => {
	const result = defaultVariantColorsResolver(input);
	const tokenColor = TOKEN_COLORS[(input.color ?? input.theme.primaryColor) as keyof typeof TOKEN_COLORS];

	if (tokenColor && input.variant === "filled") {
		return { ...result, color: tokenColor.foreground };
	}

	return result;
};

export const designSystemTheme = createTheme({
	primaryColor: "primary",
	primaryShade: 6,
	colors: {
		primary: palette("primary"),
		destructive: palette("destructive"),
		gray: palette("gray"),
		dark: palette("dark"),
	},
	variantColorResolver,
	autoContrast: false,
	fontFamily: tokens.font.sans,
	fontFamilyMonospace: tokens.font.mono,
	headings: { fontFamily: tokens.font.sans, fontWeight: "600" },
	fontSmoothing: true,
	fontSizes: { xs: tokens.text.xs.size, sm: tokens.text.sm.size, md: tokens.text.base.size, lg: tokens.text.lg.size, xl: tokens.text.xl.size },
	defaultRadius: "md",
	radius: { xs: tokens.radius.sm, sm: tokens.radius.sm, md: tokens.radius.md, lg: tokens.radius.lg, xl: tokens.radius.xl },
	spacing: { xs: tokens.spacing["2"], sm: tokens.spacing["3"], md: tokens.spacing["4"], lg: tokens.spacing["6"], xl: tokens.spacing["8"] },
	shadows: { xs: tokens.shadow.xs, sm: tokens.shadow.sm, md: tokens.shadow.md, lg: tokens.shadow.lg, xl: tokens.shadow.lg },
	focusRing: "auto",
	cursorType: "pointer",
	components: {
		// Mantine paints these surfaces white (light) or dark-6 (dark) directly; the tokens name them.
		Card: Card.extend({ styles: { root: { backgroundColor: color.card, color: color["card-foreground"] } } }),
		Popover: Popover.extend({ styles: { dropdown: { backgroundColor: color.popover, color: color["popover-foreground"], borderColor: color.border } } }),
		Combobox: Combobox.extend({ styles: { dropdown: { backgroundColor: color.popover, color: color["popover-foreground"], borderColor: color.border } } }),
		Tooltip: Tooltip.extend({
			vars: (_theme, props) => ({ tooltip: props.color ? {} : { "--tooltip-bg": color.foreground, "--tooltip-color": color.background } }),
		}),
		Checkbox: Checkbox.extend({
			vars: (_theme, props) => ({
				root: !props.iconColor && (!props.variant || props.variant === "filled") ? { "--checkbox-icon-color": (TOKEN_COLORS[props.color as keyof typeof TOKEN_COLORS] ?? TOKEN_COLORS.primary).foreground } : {},
			}),
		}),
	},
});
```

## src/provider.tsx

```tsx
"use client";

/**
 * Wraps an app in what the design system's components need: MantineProvider with the system's theme (src/theme.ts),
 * whose values are the tokens, and Mantine's color scheme following the `dark` class on <html>, which switches the tokens.
 */
import { MantineProvider } from "@mantine/core";
import { useSyncExternalStore, type ReactNode } from "react";
import { cssVariablesResolver, designSystemTheme } from "./theme";

const subscribeToScheme = (onChange: () => void) => {
	const observer = new MutationObserver(onChange);
	observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });

	return () => observer.disconnect();
};

const readScheme = () => (document.documentElement.classList.contains("dark") ? "dark" : "light");

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	// Mantine's own styles switch on its attribute, which forceColorScheme keeps on the dark class.
	const scheme = useSyncExternalStore(subscribeToScheme, readScheme, () => "light" as const);

	return (
		<MantineProvider theme={designSystemTheme} cssVariablesResolver={cssVariablesResolver} forceColorScheme={scheme}>
			{children}
		</MantineProvider>
	);
}
```

## styles.css

```css
@import "./tokens.css";
/* Mantine's styles sit in the components layer: above Tailwind's preflight, below its utilities, so a className wins. */
@import "@mantine/core/styles.css" layer(components);

@source "./src";
@source not "./src/components/*/examples";

@custom-variant dark (&:is(.dark *));

@layer base {
  * {
    @apply border-border outline-ring/50;
  }
  body {
    @apply bg-background text-foreground font-sans;
  }
}

/* What Mantine paints with fixed white or gray, painted with the tokens instead (src/theme.ts maps everything else). */
@layer components {
  .mantine-Combobox-option[data-combobox-selected] {
    color: var(--primary-foreground);
  }
  .mantine-Table-table {
    --table-border-color: var(--border);
    --table-hover-color: var(--muted);
    --table-striped-color: color-mix(in oklab, var(--muted) 60%, transparent);
  }
  .mantine-Table-th {
    color: var(--muted-foreground);
    font-weight: 500;
  }
  .mantine-Tabs-root {
    --tabs-text-color: var(--primary-foreground);
  }
  .mantine-Switch-track {
    --switch-bg: var(--input);
  }
  .mantine-Badge-root[data-variant="default"] {
    background-color: var(--background);
    border-color: var(--border);
    color: var(--foreground);
  }
  .mantine-Modal-content,
  .mantine-Modal-header {
    background-color: var(--popover);
    color: var(--popover-foreground);
  }
  .mantine-Modal-overlay {
    --overlay-bg: color-mix(in oklab, var(--foreground) 40%, transparent);
  }
}
```

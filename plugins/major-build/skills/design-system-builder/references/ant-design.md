# Ant Design files

Working files from a system built on `antd` 6: steps 3 to 5 of [component-library.md](component-library.md) and its `src/next.tsx`, with `"tokenFormat": "values"`. Copy them, then adjust the tokens each theme maps to the ones the system has.

## package.json

Dependencies `antd` and `@ant-design/cssinjs`, at the version range `antd` itself depends on (`npm view antd dependencies`), so one copy is installed and `StyleProvider` reaches antd. antd has no stylesheet and needs no reset next to Tailwind's: `styles.css` keeps the template's lines and imports nothing of antd's.

## src/theme.ts

```ts
import { theme as antdTheme, type MappingAlgorithm, type ThemeConfig } from "antd";
import { tokens } from "./tokens";

/** antd's dark palettes shift the colors it's given; the tokens are the exact colors, so they go back on top. */
const darkAlgorithm: MappingAlgorithm = (seed, map) => ({
	...antdTheme.darkAlgorithm(seed, map),
	colorPrimary: seed.colorPrimary,
	colorError: seed.colorError,
});

/** antd derives its palettes from plain colors and pixel sizes, so each scheme gets a theme of its own. */
function buildTheme(scheme: "light" | "dark"): ThemeConfig {
	const color = tokens.color[scheme];

	return {
		algorithm: scheme === "dark" ? darkAlgorithm : antdTheme.defaultAlgorithm,
		token: {
			colorPrimary: color.primary,
			colorError: color.destructive,
			colorBgBase: color.background,
			colorTextBase: color.foreground,
			// What antd would derive from the seeds above, set to the tokens that name it.
			colorBgLayout: color.background,
			colorBgContainer: color.card,
			colorBgElevated: color.popover,
			colorBorder: color.input,
			colorBorderSecondary: color.border,
			colorTextSecondary: color["muted-foreground"],
			borderRadius: tokens.radius.md,
			fontSize: tokens.text.sm.size,
			fontFamily: tokens.font.sans,
			fontFamilyCode: tokens.font.mono,
			boxShadow: tokens.shadow.md,
			boxShadowSecondary: tokens.shadow.lg,
		},
	};
}

export const themes = { light: buildTheme("light"), dark: buildTheme("dark") };
```

## layers.css

```css
@layer theme, base, antd, components, utilities;
```

## src/provider.tsx

```tsx
"use client";

import { StyleProvider } from "@ant-design/cssinjs";
import { ConfigProvider } from "antd";
import { useSyncExternalStore, type ReactNode } from "react";
import { themes } from "./theme";

const subscribeToScheme = (onChange: () => void) => {
	const observer = new MutationObserver(onChange);
	observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });

	return () => observer.disconnect();
};

const checkIfDark = () => document.documentElement.classList.contains("dark");

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	// The dark class on <html> picks the theme, as it switches the tokens.
	const isDark = useSyncExternalStore(subscribeToScheme, checkIfDark, () => false);

	return (
		<StyleProvider layer>
			<ConfigProvider theme={isDark ? themes.dark : themes.light}>{children}</ConfigProvider>
		</StyleProvider>
	);
}
```

## src/next.tsx

```tsx
"use client";

import { createCache, extractStyle, StyleProvider } from "@ant-design/cssinjs";
import { useServerInsertedHTML } from "next/navigation";
import { useState, type ReactNode } from "react";
import { DesignSystemProvider as BaseProvider } from "./provider";

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	// antd renders its styles on the server only into a cache: put them in the page, so it paints styled before hydration.
	const [cache] = useState(() => createCache());

	useServerInsertedHTML(() => {
		const styles = extractStyle(cache, { plain: true, once: true });

		return styles ? <style id="antd-cssinjs" dangerouslySetInnerHTML={{ __html: styles }} /> : null;
	});

	return (
		<StyleProvider cache={cache}>
			<BaseProvider>{children}</BaseProvider>
		</StyleProvider>
	);
}
```

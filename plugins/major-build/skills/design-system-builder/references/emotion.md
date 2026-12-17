# Emotion in Next.js

`src/next.tsx` for a library styled with Emotion (MUI, Chakra). On the server, Emotion renders its `<style>` tags next to the elements, and hydration under a server component fails on them ("Hydration failed because the server rendered HTML didn't match the client"). This registry collects them and puts them in `<head>`. Add `@emotion/cache` to the dependencies.

Two values come from the library's working file: `cacheKey`, the key of the cache its provider uses, and `layer`, set only when the provider, not the library, wraps the styles in a layer. The registry wraps what the provider renders inside its own Emotion cache provider, never that cache provider, which would replace the registry's cache.

```tsx
"use client";

import createCache from "@emotion/cache";
import { CacheProvider } from "@emotion/react";
import { useServerInsertedHTML } from "next/navigation";
import { useState, type ReactNode } from "react";

/** Emotion's cache for a server-rendered page, and `flush`, which hands the styles each render inserted to <head>. */
function createEmotionRegistry(key: string, layer?: string) {
	const cache = createCache({ key });
	// Compat mode stops Emotion from rendering its <style> elements next to the elements, which hydration doesn't expect.
	cache.compat = true;
	const insert = cache.insert;
	let inserted: { name: string; global: boolean }[] = [];
	cache.insert = (selector, serialized, sheet, shouldCache) => {
		if (layer && !/^@layer\s+[^{]*$/.test(serialized.styles)) {
			serialized.styles = `@layer ${layer} {${serialized.styles}}`;
		}

		if (cache.inserted[serialized.name] === undefined) {
			inserted.push({ name: serialized.name, global: !selector });
		}

		return insert(selector, serialized, sheet, shouldCache);
	};
	const flush = () => {
		const flushed = inserted;
		inserted = [];

		return flushed;
	};

	return { cache, flush };
}

function EmotionRegistry({ cacheKey, layer, children }: { cacheKey: string; layer?: string; children: ReactNode }) {
	const [{ cache, flush }] = useState(() => createEmotionRegistry(cacheKey, layer));

	useServerInsertedHTML(() => {
		const flushed = flush();
		const scoped = flushed.filter(({ global }) => !global).map(({ name }) => name);

		// A global style keeps its own <style>, which Emotion's <Global> takes over on hydration.
		return (
			<>
				{flushed
					.filter(({ global }) => global)
					.map(({ name }) => (
						<style
							key={name}
							data-emotion={`${cache.key}-global ${name}`}
							dangerouslySetInnerHTML={{ __html: String(cache.inserted[name]) }}
						/>
					))}
				{scoped.length > 0 && (
					<style
						data-emotion={`${cache.key} ${scoped.join(" ")}`}
						dangerouslySetInnerHTML={{ __html: scoped.map((name) => cache.inserted[name]).join("") }}
					/>
				)}
			</>
		);
	});

	return <CacheProvider value={cache}>{children}</CacheProvider>;
}

export function DesignSystemProvider({ children }: { children: ReactNode }) {
	return <EmotionRegistry cacheKey="<key>">{/* what the library's working file wraps */}</EmotionRegistry>;
}
```

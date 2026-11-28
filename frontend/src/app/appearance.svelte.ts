// The appearance store (workspace-themes design.md "The scheme model"),
// app-owned like the layout store: the chosen theme and scheme preference,
// the resolved scheme (System follows the OS), and the effect that writes
// the registry's colours onto <html> before first paint. In memory until
// the daemon-owned `ui-preferences` lands (no browser storage).
import { applyColours, DEFAULT_THEME, type Scheme, type SchemeChoice, type ThemeId } from '../shared/styles/themes.ts';

export type { Scheme, SchemeChoice, ThemeId };

export function createAppearance() {
  const media = typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null;
  let theme = $state<ThemeId>(DEFAULT_THEME);
  let scheme = $state<SchemeChoice>('system');
  let systemDark = $state(media?.matches ?? false);

  // System follows the OS live; an explicit choice ignores it.
  $effect(() => {
    if (!media) return;
    const onChange = (event: MediaQueryListEvent) => (systemDark = event.matches);
    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
  });

  const schemeResolved = $derived<Scheme>(scheme === 'system' ? (systemDark ? 'dark' : 'light') : scheme);

  // The one place colours are applied: inline on <html> (overriding the
  // Graphite first-paint fallback in tokens.css), before the browser paints.
  $effect(() => {
    const id = theme;
    const variant = schemeResolved;
    const values = applyColours(document.documentElement, id, variant);
    document.documentElement.dataset.theme = id;
    document.documentElement.dataset.scheme = variant;
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', values['--ds-color-background']);
  });

  return {
    get theme() { return theme; },
    set theme(value: ThemeId) { theme = value; },
    get scheme() { return scheme; },
    set scheme(value: SchemeChoice) { scheme = value; },
    /** The variant actually shown (light/dark). */
    get resolved() { return schemeResolved; },
    /** The header toggle: flip the shown variant and make it the explicit choice. */
    toggleScheme() { scheme = schemeResolved === 'dark' ? 'light' : 'dark'; },
    reset() { theme = DEFAULT_THEME; scheme = 'system'; },
  };
}

export type Appearance = ReturnType<typeof createAppearance>;

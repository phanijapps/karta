# desktop-shell Specification

## Purpose

Provide a desktop-style z-Bot workspace with recognizable Open WebUI visual styling, accessible navigation, and room for future context tools.

## Requirements

### Requirement: Open WebUI desktop visual language

The shell SHALL closely match the inspected Open WebUI desktop visual language in light and dark themes: neutral surfaces, compact icon-and-label navigation, subtle separators, centered conversation, rounded composer, and a rounded settings dialog. It SHALL use Karta identity rather than Open WebUI branding.

#### Scenario: Desktop visual review
- **WHEN** the shell is reviewed at 1440 by 900 in both themes
- **THEN** its navigation density, surface hierarchy, typography, chat width, composer shape, and settings layout match the reference characteristics documented in the design
- **AND** the layout is a chat workspace rather than a dashboard of cards

### Requirement: Karta product identity

The visible app SHALL use Karta in the browser title, sidebar wordmark, assistant identity, composer accessible label, and settings identity. Its collapsed wordmark SHALL show K. Internal `zbot` identifiers, daemon contracts, and `~/.zbot/` paths SHALL remain unchanged by this visual rebrand.

#### Scenario: App identity across surfaces
- **WHEN** the user opens the app, collapses the left sidebar, views a reply, and opens Settings
- **THEN** the browser title and product labels identify Karta, with K shown in the collapsed rail
- **AND** no API or storage migration occurs

### Requirement: Independently collapsible workspace sidebars
The workspace SHALL provide left navigation, a central chat area, and a right context panel. Each sidebar SHALL have an accessible independent toggle. Unimplemented destinations and context tools SHALL display explicit TODO or coming-soon content rather than imply completed functionality.

#### Scenario: Toggle desktop sidebars
- **WHEN** a user collapses either sidebar and then expands it
- **THEN** the central chat uses the available space and the other sidebar's state and current conversation remain unchanged

#### Scenario: Open placeholder destination
- **WHEN** a user selects an unfinished Wards or configuration navigation destination
- **THEN** the shell displays a named placeholder with its future purpose and an explicit not-implemented label
- **AND** no tool, filesystem, or daemon operation occurs

#### Scenario: Open the live context panel
- **WHEN** a user opens the right context panel for a session
- **THEN** it shows the active session's live context (chat-modes) and closing it changes nothing about the session's stream

#### Scenario: Width states with rules
- **WHEN** the window is wide enough to dock both panels and the user collapses the left sidebar
- **THEN** it becomes an icon rail with named buttons and focus-accessible tooltips, the centre gains the difference, and the right panel's width stays at its own preference (it never grows because the left shrank)
- **AND** hiding the left sidebar removes its track while the header toggle remains
- **AND** below the docking widths the panels open as overlays with an accessible close control and backdrop dismissal, as before, and the desktop preferences are untouched

#### Scenario: The centre keeps its floor at every width
- **WHEN** the user drags the left sidebar to its maximum while the window is at the left docking width, or prefers both panels at their maximum while the window is at the two-panel docking width
- **THEN** each panel's effective width is capped so the centre keeps at least its floor, and a capped panel returns to its preferred width once the window or the other panel allows it

#### Scenario: Preferred width survives a small window
- **WHEN** the user resizes a panel and later shrinks the window below the docking width, then widens it again
- **THEN** the panel returns to the width the user chose; the viewport never overwrites the preference

### Requirement: Responsive workspace

The shell SHALL keep the composer and main content usable from 375-pixel-wide screens through desktop sizes without page-level horizontal overflow. Below desktop sidebar breakpoints, sidebars SHALL become dismissible overlays rather than squeeze the conversation. Only one sidebar overlay SHALL be open at once.

#### Scenario: Narrow screen navigation
- **WHEN** the shell is used at 375 by 812 and a sidebar toggle is activated
- **THEN** an overlay opens with an accessible close control and backdrop dismissal
- **AND** closing it restores access and focus to the main workspace

#### Scenario: Return to desktop
- **WHEN** an open narrow-screen overlay crosses into desktop layout
- **THEN** stale backdrops, focus traps, and inert states are removed and the workspace remains operable

### Requirement: Accessible overlays and theme control
Settings and narrow-screen sidebar overlays SHALL have names, managed focus, Escape dismissal, and focus restoration. Controls SHALL expose accessible names, selection or expanded state, and visible keyboard focus. Theme switching SHALL work in memory for a curated set of themes, each with a light and a dark variant, respect the system appearance unless overridden, and respect reduced-motion preferences.

#### Scenario: Keyboard settings flow
- **WHEN** a keyboard user opens Settings, moves through its controls, and presses Escape
- **THEN** focus remains within the dialog while open and returns to the opener on dismissal

#### Scenario: Theme preview
- **WHEN** the user switches themes
- **THEN** workspace, settings, placeholders, and interactive states use the selected theme immediately, with no browser write (the daemon remembers the choice under the user's home when present)

#### Scenario: System appearance
- **WHEN** the scheme is set to System and the operating system preference changes
- **THEN** the resolved light or dark variant follows it, and an explicit Light or Dark choice stays fixed

### Requirement: Daemon-independent local preview
The built shell SHALL run from local static assets with no daemon and no external network: navigation, themes, settings, and the chat's daemon-connection state remain usable. The SHELL writes no browser storage; remembering preferences is the daemon's job, under the user's home, when a daemon is present.

#### Scenario: Offline preview
- **WHEN** the built shell is served locally with no daemon and external network access blocked
- **THEN** navigation, themes, settings, and the chat's daemon-connection state remain usable using only local static assets
- **AND** reloading resets UI state to the defaults and no localStorage, sessionStorage, IndexedDB, or application cookies have been written

### Requirement: Panels are resizable with keyboard parity
Each docked panel SHALL have a separator on its inner edge: pointer drag and keyboard (arrow keys, Home/End, a reset) resize it within bounds, the centre keeps a minimum width, and the separator exposes its role, orientation, controlled panel and current value.

#### Scenario: Resize by pointer and by keyboard
- **WHEN** the user drags the left separator or focuses it and presses the arrow keys
- **THEN** the left sidebar's width changes within its bounds, the centre never drops below its floor, and the separator's value reflects the width

#### Scenario: Reset to the default width
- **WHEN** the user double-clicks the separator or presses Enter on it
- **THEN** the panel returns to its default width

### Requirement: Panels toggle by shortcut and recover focus
The left sidebar SHALL toggle between expanded and rail, hide and show, and the right panel SHALL toggle docked and closed, by keyboard shortcuts that never fire for modifier-free keystrokes or while a modal is open. When a docked panel collapses or closes while focus is inside it, focus SHALL move to its header toggle.

#### Scenario: Shortcuts from the composer
- **WHEN** the user presses the left-sidebar shortcut while typing in the composer
- **THEN** the sidebar toggles and the composer's text and caret are unchanged

#### Scenario: Focus after a collapse
- **WHEN** focus is inside the right panel and the user closes it
- **THEN** focus moves to the header's right-sidebar toggle

### Requirement: Live indicators do not blink indefinitely
A running indicator SHALL be a static marker whose status is exposed to assistive technology; nothing the user needs SHALL run on a timer. Completion and failure remain announced through the existing live regions.

#### Scenario: A long run's indicator
- **WHEN** a run is in progress for longer than a few seconds
- **THEN** its indicator stays static and is announced as working, and the completion is announced when it lands

### Requirement: A theme applies everywhere without persistence
A theme SHALL be selected from Settings and applied to every surface. Every colour SHALL come from a three-tier token system — primitive ramps per theme, semantic roles written once per scheme, component tokens referencing roles only — and no surface SHALL carry a literal colour.

#### Scenario: Every surface follows the theme
- **WHEN** the user selects a theme
- **THEN** the workspace, the sidebars, the chat, the context panel and every dialog render with that theme's palette, and no element retains a colour from the previous theme

### Requirement: Every theme is measured
Each theme SHALL meet WCAG 2.2 AA contrast for its text, muted text, primary fill and focus indicator against its own surfaces in both variants, and a High Contrast theme SHALL reach 7:1 for text.

#### Scenario: Contrast holds in every theme
- **WHEN** the token set is generated
- **THEN** every semantic colour pair in every theme and variant meets its contrast threshold, verified by a test that names the pair and its measured ratio on failure

### Requirement: The theme picker is operable by keyboard
Settings SHALL offer an Appearance section with a theme picker that is a radio group operable with arrow keys, Home and End, exposes the checked theme, applies a selection immediately as a preview, and offers a reset to the default theme and system scheme.

#### Scenario: Pick a theme by keyboard
- **WHEN** a keyboard user moves through the theme cards and selects one
- **THEN** the selected card reports checked, the whole shell changes at once, and the scheme control offers System, Light and Dark with the current one checked

### Requirement: The daemon remembers the workspace layout and appearance
The daemon SHALL own the shell's preferred layout and appearance in one file under the user's home behind a typed GET/PUT contract, validate what it stores, write it atomically, and treat a missing or unparseable file as "no preferences". The shell SHALL apply stored preferences on start when the daemon answers, save the preferred state on user action (never a measured width), and keep working on defaults when the daemon does not answer.

#### Scenario: Reload restores the workspace
- **WHEN** the user changes a panel's mode or width, the tab, the theme or the scheme, and later reloads with the daemon running
- **THEN** the shell starts with those preferences and the derived layout follows from them

#### Scenario: Offline keeps the defaults
- **WHEN** the daemon does not answer
- **THEN** the shell starts and works on its defaults, preferences changed while offline are dropped silently, and no browser storage is written

#### Scenario: A broken file never blocks startup
- **WHEN** the preferences file is missing or cannot be parsed
- **THEN** the daemon reports no preferences, the shell uses its defaults, and the next save replaces the file atomically

#### Scenario: An action that races the load is kept
- **WHEN** the user toggles a panel before the stored preferences have arrived
- **THEN** the arriving preferences do not undo that toggle

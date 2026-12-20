# ui-theme Specification

## Purpose
The client's visual design system: the Material 3 colour roles every screen draws from, the
contrast each role pair guarantees in light and dark mode, the surface each kind of container
sits on, and the M3 styles of the components pages are built from.

## Requirements

### Requirement: Colour roles from one seed
Every theme colour SHALL be a Material 3 colour role derived from the seed `#4CAF50`, in a light and a dark scheme. The roles SHALL include `surfaceDim`, `surfaceBright` and five surface-container levels (`Lowest`, `Low`, base, `High`, `Highest`). Domain colours that are not roles (medals, pitch stripes, avatar inks, club crests) are exempt.

#### Scenario: Brand colour unchanged
- **WHEN** the app renders in light mode
- **THEN** the primary role is `#006e1c` and the primary container `#94f990`

#### Scenario: Brand colour unchanged in dark mode
- **WHEN** the app renders in dark mode
- **THEN** the primary role is `#78dc77` and the primary container `#005313`

#### Scenario: Surface container levels in light mode
- **WHEN** the app renders in light mode
- **THEN** the surface containers are `#ffffff`, `#f3f4ee`, `#eeeee8`, `#e8e9e2` and `#e2e3dd` from lowest to highest

#### Scenario: Surface container levels in dark mode
- **WHEN** the app renders in dark mode
- **THEN** the surface containers are `#0c0f0c`, `#1a1c19`, `#1e201d`, `#282b27` and `#333531` from lowest to highest

### Requirement: Contrast of role pairs
In both modes, text in an `on*` role over its paired role (primary, secondary, tertiary, error and their containers, and `onSurface`/`onSurfaceVariant` over every surface level) MUST have a contrast ratio of at least 4.5:1. The `outline` role over `surface` MUST reach at least 3:1.

#### Scenario: Text on a container
- **WHEN** text in `onErrorContainer` sits on `errorContainer` in light mode
- **THEN** the contrast ratio is at least 4.5:1 (it is 7.24:1 with `#93000a` on `#ffdad6`)

#### Scenario: Secondary text on the highest surface
- **WHEN** text in `onSurfaceVariant` sits on `surfaceContainerHighest` in light mode
- **THEN** the contrast ratio is at least 4.5:1 (it is 7.20:1)

#### Scenario: Outline on the page
- **WHEN** an outlined control sits on the page background in light mode
- **THEN** its outline reaches at least 3:1 against it (it is 4.28:1)

### Requirement: Surface hierarchy
The page background SHALL use the `surface` role. A raised panel SHALL use `surfaceContainerLow` and an outlined panel SHALL use `surface` with an `outlineVariant` border. Containers MUST NOT be tinted by blending the primary colour into them.

#### Scenario: Raised panel in light mode
- **WHEN** a raised panel is shown in light mode
- **THEN** its background is `#f3f4ee` on a `#f9faf4` page, with no green blended in

#### Scenario: Raised panel in dark mode
- **WHEN** the same panel is shown in dark mode
- **THEN** its background is `#1a1c19` on a `#121411` page

#### Scenario: Outlined panel
- **WHEN** an outlined panel is shown in light mode
- **THEN** its background matches the page and its border is `#c2c9bd`

### Requirement: Top app bar
The header SHALL use the `surface` role as background, `onSurface` for its icons and the `primary` role for the logo. While the page is scrolled more than 0 px under it, the header SHALL use `surfaceContainer`. It MUST NOT cast a shadow. On phones it keeps hiding on scroll down and returning on scroll up.

#### Scenario: Page at the top
- **WHEN** a signed-in user opens the dashboard in light mode and has not scrolled
- **THEN** the header background is `#f9faf4`, the logo is `#006e1c` and the icons are `#1a1c19`

#### Scenario: Content under the header
- **WHEN** the same user scrolls the dashboard down by 200 px on a 1280 px screen
- **THEN** the header stays visible with background `#eeeee8`

### Requirement: Button emphasis levels
Buttons SHALL come in four emphasis levels: filled (`primary` / `onPrimary`), tonal (`secondaryContainer` / `onSecondaryContainer`), outlined (`outline` border, `primary` text) and text. Every level SHALL be pill-shaped with sentence-case labels; a default-size button is at least 40 px tall with a pointer, the compact size keeps its height, and every button is at least 44 px tall on touch screens.

#### Scenario: Tonal button
- **WHEN** a tonal button is rendered in light mode
- **THEN** its background is `#d5e8cf`, its label `#3b4b38`, and it has no border or shadow

#### Scenario: Touch height
- **WHEN** any button is rendered on a 360 px touch screen
- **THEN** it is at least 44 px tall

### Requirement: Chip shape
Chips SHALL have 8 px corners, 32 px height at the default size and 24 px at the compact size, with clickable chips keeping a tap area of at least 44 px. A selected filter chip SHALL use `secondaryContainer` / `onSecondaryContainer` with a leading check icon; an unselected one an `outlineVariant` border.

#### Scenario: Compact status chip
- **WHEN** a compact chip with the success colour is shown in a list
- **THEN** it is 24 px tall with 8 px corners and keeps its success colour

#### Scenario: Selected filter chip
- **WHEN** the user selects a filter chip in light mode
- **THEN** it turns `#d5e8cf` with `#3b4b38` text and shows a check icon before its label

### Requirement: Segmented buttons
A single-choice button group SHALL render as M3 segmented buttons: a pill-shaped outline in the `outline` role, 1 px dividers between segments, the selected segment filled with `secondaryContainer` and `onSecondaryContainer` text. By default a segment is at least 40 px tall with a pointer and 44 px on touch screens; a group a page deliberately compacts keeps its own height.

#### Scenario: Position filter in the transfer market
- **WHEN** the transfer market's position filter is shown with "MID" selected in light mode
- **THEN** the group is pill-shaped with a `#72796f` outline and only the "MID" segment has the `#d5e8cf` fill

#### Scenario: Compact mentality picker
- **WHEN** the lineup page shows its mentality picker on a 360 px touch screen
- **THEN** it keeps its compact 36 px height and takes the segmented-button colours and pill outline

#### Scenario: No overflow at 360 px
- **WHEN** any segmented group is shown on a 360 px screen
- **THEN** the page does not scroll horizontally

### Requirement: Card styles
A card SHALL support three styles with 12 px corners: elevated (`surfaceContainerLow`, level-1 shadow), filled (`surfaceContainerHighest`, no shadow) and outlined (`surface` with an `outlineVariant` border, no shadow).

#### Scenario: Filled card in dark mode
- **WHEN** a filled card is shown in dark mode
- **THEN** its background is `#333531` and it casts no shadow

### Requirement: Tabs, switches and progress
Tabs SHALL mark the active tab with a 3 px `primary` indicator with rounded top corners, the active label in `primary` and inactive labels in `onSurfaceVariant`. A switch SHALL have a 52×32 px track: off, `surfaceContainerHighest` with a 2 px `outline` border and a 16 px `outline` thumb; on, a `primary` track and a 24 px `onPrimary` thumb. A linear progress bar SHALL be 4 px tall with rounded ends on a `secondaryContainer` track.

#### Scenario: Switch on
- **WHEN** the league page's "Live" switch is on in light mode
- **THEN** its track is `#006e1c` and its thumb is a 24 px `#ffffff` circle

#### Scenario: Switch tap area
- **WHEN** a switch is shown on a 360 px touch screen
- **THEN** its tap area is at least 44 px tall

### Requirement: Menus and dialogs
Menus and popovers SHALL use `surfaceContainer` with 4 px corners. Dialogs SHALL use `surfaceContainerHigh` with 28 px corners, except the full-screen dialogs phones get, which are square and use the page `surface`.

#### Scenario: Dialog in light mode
- **WHEN** a confirmation dialog opens on a 1280 px screen in light mode
- **THEN** its background is `#e8e9e2` with 28 px corners

#### Scenario: Full-screen dialog on a phone
- **WHEN** a responsive dialog opens full-screen on a 360 px phone in light mode
- **THEN** it has square corners and the `#f9faf4` page surface

### Requirement: Search bar
Every free-text search field SHALL be an M3 search bar: a pill on `surfaceContainerHigh`, 56 px tall (48 px in a compact filter row), with a leading search icon and its placeholder as the accessible name. While it holds text it SHALL show a trailing clear button named "Clear search" that empties it and returns focus to it.

#### Scenario: Search page
- **WHEN** a player opens the search page in light mode
- **THEN** the field is a 56 px pill on `#e8e9e2` with a search icon and no clear button

#### Scenario: Clearing a search
- **WHEN** the player has typed "ribera" and taps "Clear search"
- **THEN** the field is empty, keeps the focus, and the clear button is gone

#### Scenario: Compact filter
- **WHEN** the national teams filter or the admin users list shows its search field
- **THEN** it is the same pill, 48 px tall

### Requirement: Bottom sheet
A sheet that slides up from the bottom SHALL be an M3 modal bottom sheet on `surfaceContainerLow` with 28 px top corners and a centred 32×4 px drag handle, at most 640 px wide and 90 % of the window tall. Its footer SHALL stay clear of the bottom safe area.

#### Scenario: Market filters
- **WHEN** a player opens the transfer market's filters on a 360 px phone in light mode
- **THEN** a sheet on `#f3f4ee` with 28 px top corners and a drag handle slides up, with the filters, "Clear" and "Show N results"

### Requirement: Side sheet
On a window at least 900 px wide, a sheet of filters, settings or a player's actions SHALL be an M3 modal side sheet instead of a bottom sheet: it slides in from the right edge on `surfaceContainerLow`, 400 px wide (at most the window) and the full window tall, with 16 px corners on its leading edge and no drag handle. Its body SHALL scroll between the title, with its close button, and the footer.

#### Scenario: Market filters on desktop
- **WHEN** a player opens the transfer market's filters in a 1440 px window in light mode
- **THEN** a 400 px sheet on `#f3f4ee` slides in from the right with the same filters, "Clear" and "Show N results"

#### Scenario: A squad player's actions on desktop
- **WHEN** a manager clicks one of their players in the squad list in a 1440 px window
- **THEN** the player's sheet slides in from the right as a 400 px side sheet

#### Scenario: Market filters on a phone
- **WHEN** the same player opens them on a 390 px phone
- **THEN** the bottom sheet of the `Bottom sheet` requirement opens instead

### Requirement: Stat tiles
A glanceable figure with a label SHALL be shown on a filled card (`surfaceContainerHighest`) with its icon and label in `onSurfaceVariant` and the value in the `stat` type style. A tile that leads somewhere SHALL be a single link covering the whole card. A value may keep a meaning colour (a negative budget in error red).

#### Scenario: Dashboard KPIs
- **WHEN** a player opens the dashboard in light mode
- **THEN** budget, squad, position and fans show as `#e2e3dd` tiles, each a link to its page

#### Scenario: Negative budget
- **WHEN** the club's budget is below zero
- **THEN** the budget value shows in the theme's error colour

### Requirement: Icon style
Icons SHALL use the outlined style. A filled glyph SHALL appear only for a selected or current state (navigation entries, selected chips) or where the glyph has no outlined form in use (status icons in alerts). Two-tone icons MUST NOT be used.

#### Scenario: Dashboard card headers
- **WHEN** a player opens the dashboard
- **THEN** the card header icons (next match, last result, top scorer, sponsor deal…) are outlined glyphs

#### Scenario: No two-tone icon left
- **WHEN** the frontend is built
- **THEN** no source file imports a two-tone icon, and the icon style test fails if one does

### Requirement: Motion
Animated changes SHALL use M3 easing and durations: standard `cubic-bezier(0.2, 0, 0, 1)` for changes in place, emphasized decelerate `cubic-bezier(0.05, 0.7, 0.1, 1)` over 400 ms for surfaces entering, and emphasized accelerate `cubic-bezier(0.3, 0, 0.8, 0.15)` over 200 ms for surfaces leaving.

#### Scenario: Dialog opens
- **WHEN** a dialog, drawer or bottom sheet opens
- **THEN** it enters over 400 ms on the emphasized decelerate curve, and leaves over 200 ms on the emphasized accelerate curve

### Requirement: Reduced motion
When the system asks for reduced motion, every transition and animation SHALL complete at once.

#### Scenario: Reduce motion on
- **WHEN** a player with "reduce motion" on opens the navigation drawer or watches a LIVE chip
- **THEN** the drawer appears without sliding and the chip does not pulse

### Requirement: State layers
Interactive elements SHALL show M3 state layers over their content colour: 8 % on hover, 10 % on focus and on press. Inactive icons SHALL use `onSurfaceVariant`.

#### Scenario: Hovering a list item
- **WHEN** the pointer rests on a navigation drawer item in light mode
- **THEN** its background is `#1a1c19` at 8 % opacity

### Requirement: High contrast
When the system asks for more contrast, the app SHALL switch to M3's high-contrast scheme from the same seed, in light and dark mode. In that scheme every `on*` role over its paired role, and `onSurface` / `onSurfaceVariant` over every surface level, MUST reach 7:1, and the `outline` role MUST reach 4.5:1 against the page.

#### Scenario: Increase contrast in light mode
- **WHEN** a player with "increase contrast" on opens the app in light mode
- **THEN** the primary role is `#003509` and secondary text (`onSurfaceVariant`) is `#000000`

#### Scenario: Increase contrast in dark mode
- **WHEN** the same player switches to dark mode
- **THEN** the primary role is `#c5ffbc` and every text pair reaches at least 7:1

#### Scenario: No preference
- **WHEN** the system has no contrast preference
- **THEN** the standard scheme of the `Colour roles from one seed` requirement applies

## Code map

- Colour roles: `frontend/src/theme.ts` (`buildScheme`: the `DynamicScheme` over the app's core
  palettes; `buildPalette`: roles → `theme.palette.*`, including the `surfaceContainer*` levels and
  the `Palette` augmentation; `buildRatingScale` for `palette.rating`).
- Component styles: `frontend/src/theme.ts` (`buildComponents`: `MuiAppBar`, `MuiButton` with the
  `tonal` variant, `MuiChip`, `MuiToggleButtonGroup`/`MuiToggleButton`, `MuiCard` with the `elevated`
  and `filled` variants, `MuiTabs`, `MuiSwitch`, `MuiLinearProgress`, `MuiMenu`/`MuiPopover`,
  `MuiDialog`, `MuiPaper`; the `ButtonPropsVariantOverrides` / `PaperPropsVariantOverrides`
  augmentation), `frontend/src/touchMedia.ts` (`TOUCH`, the touch-screen media query).
- Top app bar: `frontend/src/app/Header.tsx` (logo in `primary`, the `surfaceContainer` scroll state).
- Tests: `frontend/src/theme.test.ts` (pinned colours, rating scale, contrast of every pair),
  `frontend/src/theme.components.test.tsx` (component scenarios), `frontend/src/app/Header.test.tsx`
  (top app bar), `frontend/src/features/lineup/MatchLineupForm.test.tsx` (compact mentality picker).
- Composite components: `frontend/src/components/m3/` (`SearchBar`, `BottomSheet`, `SideSheet`,
  `StatTile`, each with its test), used by `features/search/SearchPage.tsx`,
  `features/nationalteams/NationalMatchFilters.tsx`, `features/admin/UsersTab.tsx` (search bar),
  `features/transfers/marketUi.tsx` (`FilterSheet`: the bottom sheet on a phone, the side sheet
  from `md`), `features/team/SquadList.tsx` (`PlayerSheet`, the same switch on its own drawer) and
  `features/dashboard/DashboardPage.tsx` (`KpiGrid`).
- Icon style: `frontend/src/iconStyle.test.ts` (fails on any two-tone icon import).
- Motion, state layers and contrast: `frontend/src/theme.ts` (`M3_TRANSITIONS`, the palette
  `action` values, the reduced-motion rule in `MuiCssBaseline`, `buildTheme(mode, highContrast)`,
  `highContrastLightTheme` / `highContrastDarkTheme`), `frontend/src/app/ThemeModeProvider.tsx`
  (`prefers-contrast: more`), tested in `theme.test.ts` and `app/ThemeModeProvider.test.tsx`.
- Strings: `common.clearSearch` in `i18n/locales/{en,es}.json`.

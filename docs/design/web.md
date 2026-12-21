# Web design reference

The existing Afterimage visual foundation is retained in `apps/web/src/app/styles` and the reusable components in `apps/web/src/components`.

## Tokens and patterns

The source of truth is `styles/tokens.css`. Surfaces use warm white and cream, text uses near black and muted variants, and the primary accent is coral. Newsreader supplies the serif hierarchy, Inter Tight the interface, and Geist Mono technical labels. The existing buttons, cards, borders, radii, icon library, responsive breakpoints and reduced-motion rules remain in use.

## Page map

- Home and product pages explain Fenlow.
- Workspace overview shows recent files, conversations, deliveries and storage.
- Files and collections reuse the card, list and toolbar patterns.
- Shared deliveries and upload requests expose scoped access settings.
- Guest delivery and upload pages omit workspace navigation.
- Members, billing and settings use the workspace shell.
- Theme choices are light, dark and system.

The workspace preview at `/console` is the representative screen for review. Sample values are explicitly illustrative until connected to the API.

## Shared design

The semantic tokens now live in packages/design-system/tokens.css. Web and desktop admin share the ThemeSelect component. Flutter uses the coral seed and native light, dark and system themes.

The homepage uses illustrative media cards and an upload queue to explain the intended workflow. These previews are labeled as illustrative. The desktop admin has its own operations navigation and displays only metrics returned by authorized API calls.

## Afterimage reference review

The reference source is the adjacent Afterimage project at `/home/oyinlola/Desktop/Afterimage`. Review its homepage composition in `src/app/page.tsx`, shared shell in `src/components/site-page.tsx`, and `src/app/styles/hero.css` and `cta-footer.css`. The supplied `public/afterimage-homepage-desktop.png` shows the desktop hierarchy.

Fenlow retains the centered serif hero, particle field, overlapping product windows, editorial sections, and the coral gradient CTA and five-column footer. The announcement strip and synthetic scenario content are intentionally omitted in accordance with the Fenlow brief. Media workflows replace the reference's security-specific illustrations and copy. Shared tokens also support dark and system themes.

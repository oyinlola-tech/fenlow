# Web design reference

The existing Afterimage visual foundation is retained in `apps/web/src/app/styles` and the reusable components in `apps/web/src/components`.

## Tokens and patterns

The color source of truth is `packages/design-system/tokens.css`. Web typography and base styles live in `apps/web/src/app/styles/tokens.css`. Surfaces use warm white and cream, text uses near black and muted variants, and the primary accent is coral. Newsreader supplies the serif hierarchy, Inter Tight the interface, and Geist Mono technical labels. The existing buttons, cards, borders, radii, icon library, responsive breakpoints and reduced-motion rules remain in use.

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

## Cross-platform design contract

The web application remains the visual reference. The shared palette and font stacks live in `packages/design-system/tokens.css`. Light surfaces use white, cream and warm neutrals. Dark surfaces use the existing charcoal tokens. Coral uses `--accent-500` and `--accent-600`, with `--primary-foreground` for contrast. Use `--content-primary`, `--content-secondary`, `--stroke-primary` and `--stroke-hover` for text and borders. Status colors have separate text and surface tokens.

Newsreader supplies regular serif headings, Inter Tight supplies interface text, and Geist Mono supplies technical labels. The web loads these through Next font. Admin loads the same font families from `packages/design-system/fonts.css`. Flutter bundles matching font files under `apps/mobile/assets/fonts`. Font licenses accompany the assets.

The web type scale and responsive rules live in `apps/web/src/app/styles/tokens.css`. The desktop button variants and sizes live in `buttons.css`. Workspace form and button styles live in `console-auth-part-1.css` and related console styles. The web header, navigation, theme controls and footer retain their existing composition. Shared logo and theme selection components live in `packages/design-system/src`. The web component library lives in `apps/web/src/components`, with workspace-specific components under `workspace`.

Admin consumes the shared tokens, logo, fonts and theme selector with its own operations navigation and staff boundary. Flutter maps the same semantic colors in `apps/mobile/lib/shared/fenlow_colors.dart` and applies typography, inputs, cards, dialogs and app bars in `fenlow_theme.dart`. Native navigation and controls remain appropriate to the platform. `fenlow_brand.dart` uses the shared mark geometry.

GitHub CI checks the Flutter color mapping and font copies against the web sources. Changes to the palette or fonts must update both sides. Use the existing media assets and product illustrations for web artwork. Add context-specific artwork only when an existing asset cannot serve the screen. Browser screenshots and native device review remain necessary for visual acceptance.


The mobile Flutter check captures the actual sign-in screen in light, dark and both system brightness settings at phone and tablet widths. The GitHub artifact is named `mobile-auth-visuals`. Web and admin browser screenshots are available in the `signup-browser-screenshots` artifact. Web captures include the landing page, login, workspace, guest delivery and upload at phone and desktop widths. Review the images for contrast, clipping and visual hierarchy before accepting a design change. These checks cover representative screens and do not replace review of every screen or physical devices.

The web design matrix also captures public routes, linked product and solution pages, account security and workspace screens at phone and desktop widths in all four theme settings. It checks response status, theme resolution and horizontal overflow. Review the screenshots for visual defects and contrast in GitHub.

## Component reference

| Pattern | Web reference | Shared use |
| --- | --- | --- |
| Surfaces and text | `packages/design-system/tokens.css` | Admin imports CSS; Flutter maps values in `fenlow_colors.dart` |
| Type hierarchy | `apps/web/src/app/styles/tokens.css` | Admin imports shared fonts; Flutter applies `fenlow_theme.dart` |
| Buttons | `buttons.css` and `console-auth-part-1.css` | Admin uses workspace-sized controls and semantic states |
| Inputs and feedback | `console-auth-part-1.css` | Admin uses shared surface, stroke, text and status tokens |
| Brand and theme selection | `packages/design-system/src` | Web and admin share React components; Flutter uses `fenlow_brand.dart` |
| Authentication artwork | `apps/web/src/components/workspace/auth-brand.tsx` | Admin uses the same media artwork |

Keep the landing header, hero, editorial sections and footer composition intact. For new workspace screens, inspect the existing workspace controls and use the corresponding semantic tokens for focus, disabled, success and error states. Native controls should preserve platform accessibility and navigation conventions.

## Transactional email

The shared email template uses the web palette with email-safe tables and inline styles. Its compact wordmark header draws on the navigation gallery, the centered editorial heading on the hero gallery, and the large wordmark and link row on the footer gallery. The templates remain readable without web fonts, scripts or remote images. Mail clients may override colors in dark mode and vary in support for rounded corners.

The verification screen confirms that the request was queued and points people to their spam or junk folder. SMTP acceptance and inbox placement are separate events. Password recovery retains a generic response to protect account privacy.

The shared web wordmark and mark are implemented in `packages/design-system/src/logo.tsx`. The authentication visual panel uses `apps/web/src/components/workspace/auth-brand.tsx`. Public navigation and footer use the existing site shell and shared theme controls. Request-security views in the admin application should reuse its existing panels, form controls and shared semantic tokens.

For each new screen, review the corresponding web component and the light, dark and system states in the hosted screenshot artifacts. Check keyboard focus, narrow layouts, error feedback and contrast before accepting the visual change.

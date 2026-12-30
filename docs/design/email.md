# Transactional email design

The email layout uses the web palette from packages/design-system/tokens.css. The compact header follows the restrained navigation treatment in Navbar Gallery, with a Fenlow wordmark and category badge. The centered editorial heading draws on the hero hierarchy in Supahero. The typographic footer takes inspiration from the Atmos example in Footer Design and retains links to Fenlow product and account security pages.

Reference galleries

- https://www.navbar.gallery/
- https://footer.design/sites/atmos
- https://supahero.io/hero/better-stack

Email uses table layouts, inline styles and system font fallbacks for compatibility with mail clients. The gallery examples are adapted to Fenlow branding and the constraints of email rendering. Security actions use scoped Fenlow links and verification codes remain separate from the body text. Verification and reset messages include spam-folder guidance in HTML and plain text.

A successful signup or recovery response means the email was queued or requested. SMTP delivery and inbox placement can take longer. The verification screen explains this and provides a separate request-new-code action.

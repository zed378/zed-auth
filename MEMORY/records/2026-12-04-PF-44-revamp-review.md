# PF-44 — Review of the landing page and overview revamp

Date: 2026-12-04. Branch `fix/PF-44-revamp`: the revamp as handed over, then the corrections.
`PF-44` stays WIP.

## Found in the revamp

- Webhooks claimed as shipped while `P4-12` is WIP and disabled on staging; the claim audit and
  `CLAIMS.md` had been edited to accept it.
- SAML listed inside the "Shipped: Phase 1" card; an OpenAPI sentence claimed the whole Go server
  interface is generated.
- The landing page scrolled sideways on phones (192px at 320px) because the closing button row
  could not shrink.
- Already on `main`: the navbar button had dark 11px text on blue.

## Corrected

Claims reworded (Codex), layout and navbar button fixed (agy). The claim audit now fails when
webhooks are mentioned before `P4-12` is done, when SAML is mentioned before `P4-07`–`P4-09` are,
and when a Phase 1 card mentions SAML.

## Verified

- `npm run check` in `public-site` passes; the new audit rules each failed on a mutated build.
- No horizontal overflow at 320, 375, 540, 768, 996, 997, 1024 and 1280px in both themes.
- Navbar button 14px, contrast 6.70 (light) and 8.41 (dark), 6.30 or better on hover.
- Console, on the handed-over revamp: typecheck, lint, 816 tests, build and bundle budgets pass.

## Not done

The overview screen was not looked at in a signed-in browser; no keyboard pass or real device.
Removed design-rationale comments in `index.tsx` were not restored, and the decorative accent
edges remain.

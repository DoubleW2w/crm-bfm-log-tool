# Design TODOs

## [ ] Create DESIGN.md for the project
- **What:** Run /design-consultation to create a project-wide design system document.
- **Why:** No DESIGN.md exists. Every feature has to discover existing UI patterns by reading code. A design system doc captures Ant Design version, theme tokens, color conventions, typography scale, and component patterns in one place.
- **Pros:** Future features reference a design system instead of discovering it from code. Prevents the "raw hex colors" problem.
- **Cons:** ~30 min to create.
- **Context:** The Flow DAG design review found that existing patterns (TrackView layout, DetailDrawer, Tag colors, theme toggle) should be documented once rather than rediscovered for every new feature.
- **Priority:** Before starting the next feature after Flow DAG.

## [ ] Add custom node shapes for Flow DAG
- **What:** Implement 6 custom React Flow node shapes (rounded rect, compact rect, diamond, circle, parallelogram) for different action type categories.
- **Why:** Colorblind users can't distinguish 18+ colors. Shape encoding is the standard accessibility solution for categorical data. Also speeds up visual scanning.
- **Pros:** a11y compliance, faster visual parsing, professional look.
- **Cons:** ~60-90 min extra work (6 custom node types with clip-path CSS).
- **Context:** Plan specifies shapes in the accessibility section. Start with one node type (rounded rect) for v1, add shapes as a focused follow-up.
- **Depends on:** Flow DAG v1 implementation complete.
- **Priority:** v1.1 polish.

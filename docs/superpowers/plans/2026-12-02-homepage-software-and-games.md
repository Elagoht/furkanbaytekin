# Homepage: Software and Games Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A homepage that presents software and games at equal weight, with an image-card `projects` section.

**Architecture:** New section type `projects` following the existing pattern (view struct in `fragments/sections/`, template, stylesheet, `markdown` method, entry in `kinds` and the `view` constraint). Images are files under `static/projects/`, declared with width/height so opti-image resizes them. Content is `data/content/home.json`.

**Tech Stack:** Go, collage, html/template, plain CSS.

**Spec:** `docs/superpowers/specs/2026-12-02-homepage-software-and-games-design.md`

## Global Constraints

- Never use type `any`.
- No hotlinked images: every `src` on the homepage is a path on this site.
- Images only from public sources; nothing from folders outside this repo.
- Content in English. StatiGo is not shown.
- No client JavaScript for the cards.

## Review Focus

- A project with no image: card still renders (tinted panel + icon), Markdown writes no empty `![]()`.
- A project with no `href`: rendered as a non-link card, not `<a href="">`.
- Phone width: groups stack, no horizontal scroll.
- Dark mode: cards, badges and tags use the `:root` tokens.
- `/index.md` (home as Markdown) stays absolute-linked with the new section.

---

### Task 1: `projects` section type

**Files:**
- Create: `fragments/sections/projects.go`, `templates/fragments/sections/projects.html`, `static/sections/projects.css`
- Modify: `fragments/sections/sections.go` (kinds, view), `fragments/sections/markdown.go` (markdown method)
- Test: `fragments/sections/markdown_test.go`

**Interfaces:**
- Produces: `projectsView{Label string; Groups []projectGroup}`, `projectGroup{Title, Icon string; Featured project; Items []project}`, `project{Title, Description, Href, Role, Icon string; External bool; Image image; Tags, Badges []string}` with JSON names lower-camel as in the spec.

- [ ] Test `TestProjectsWriteAsMarkdown`: a view with one group (featured with image + badge, one item without image or href) writes `## <Label>`, `### <group>`, a bold linked title for the featured, the badge text, no `![](` for the image-less item.
- [ ] Run, see it fail; implement; run `go test ./...`, pass.
- [ ] Commit.

### Task 2: Project images

**Files:** Create `static/projects/*.{png,jpg}` (≤1200px wide).
Sources: pixabros.com game covers + logo; headless-Chrome screenshots of collage.furkanbaytekin.dev, oyunsektoruetkinlikleri.com, pixabros.com, bloggo.furkanbaytekin.dev, godotogt.com; Passenger from its repo README if it has one, else icon fallback.

- [ ] Download/screenshot, downscale with `sips`, commit.

### Task 3: Home content

**Files:** Modify `data/content/home.json`, `main_test.go` (`TestHomeRendersItsSectionsInOrder`).

- [ ] Update the test: order `hero, projects, separator, stats, separator, hobbies`; new SEO title; contains "Collage", "PixaBros", "Godot OGT", "19"; no "Game Jams" hobby card. Add `TestProjectImagesAreServedByThisSite`: every `<img class="project-image" src>` starts with `/_image/` and GETs 200.
- [ ] Run, fail; rewrite `home.json` per spec; run `go test ./...`, pass.
- [ ] Render `/` locally, screenshot desktop + phone width, light + dark; fix layout.
- [ ] Commit.

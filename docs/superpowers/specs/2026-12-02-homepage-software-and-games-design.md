# Homepage: software and games, equal weight

## Intent

The homepage today reads as "a backend developer who does game jams as a
hobby". Furkan also co-founded PixaBros (two-brother indie studio, 19 games,
two jam awards, DinoHard selling on itch.io), is system architect & product
owner of OSE (oyunsektoruetkinlikleri.com, 3,700+ game-industry events
shared since 2022), built pixabros.com, and is event coordinator at Godot OGT.
None of that is on the page. Software and games must carry **equal weight**,
and the page should look **full and rich** — real images, not just icons.

## Goals

- Hero states both identities: titles and bio rewritten, SEO title and
  description cover both.
- A new image-card section shows projects in two groups, **Software** and
  **Games**, each led by one large featured card with smaller cards below.
- Stats gain game-side numbers.
- Game jams move from Hobbies into the Games group; Hobbies keeps bass,
  books, vinyl.

## Non-goals / anti-goals

- StatiGo is not shown (Furkan's call).
- No image hotlinking: a slow or changed pixabros.com/itch.io must never
  break this page.
- No client JavaScript for the cards.

## Approaches

- **A — images are the site's own files (picked).** New `projects` section
  type; covers downloaded once, resized, committed under `static/`. Matches
  commit 0dfa40f ("the avatars are the site's own files, resized with no
  request"). Cost: a new PixaBros cover is copied here by hand.
- B — hotlink covers from pixabros.com / itch.io. Always current, but adds an
  outside dependency to the homepage. Rejected.
- C — reuse existing icon-only sections. Not "full". Rejected.

## Design

**New section type `projects`** (`fragments/sections/projects.go`,
`templates/fragments/sections/projects.html`, `static/sections/projects.css`),
registered in `kinds` and the `view` constraint, with a `markdown` method so
`/index.md` keeps working.

Data shape (in `home.json`):

```
{ "type": "projects", "data": { "label": "Work", "groups": [
  { "title": "Software", "icon": "code",
    "featured": Project, "items": [Project] },
  { "title": "Games", "icon": "device-gamepad-2",
    "featured": Project, "items": [Project] } ] } }

Project: { title, description, href, external, role?,
           image: { src, alt, width, height },
           tags: [string], badges?: [string] }
```

On wide screens the two groups sit side by side (equal width = equal
weight); on phones they stack. `badges` render as award ribbons
("Best Game Graphics — TEDU Jam 2026").

**Content (English, like the rest of the site):**

- Software — featured **Collage** (Go framework for server-rendered sites,
  45+ plugins, this site runs on it). Items: **OSE platform** (role: System
  Architect & Product Owner; 3,700+ events), **pixabros.com** (studio site +
  admin CMS), **Bloggo** (single-binary Go+React blog CMS),
  **Passenger** (self-hosted passphrase manager).
- Games — featured **PixaBros Studio** (co-founder; 19 games; both awards as
  badges). Items: **DinoHard** (1–4 player, Steam Deck, on itch.io),
  **Dungrid Tactics** (5v5 tactics on dual grids), **HAR** (Turkic Game Jam
  2026), **Godot OGT** (role: Event Coordinator; godotogt.com).
- Hero titles: Software Developer · Game Developer · PixaBros Co-founder ·
  Open Sourcerer. Bio: one sentence software, one sentence games/community,
  one sentence teaching/content, keep music & vinyl line short. Actions:
  Read the Blog · PixaBros · Get in Touch.
- Stats: 160+ Blog Posts · 90+ YouTube Videos · 19 Games · 3,700+ OSE Events
  (Languages and Udemy stay on /about).

**Images:** only from public sources — covers from pixabros.com (games,
studio logo), screenshots of oyunsektoruetkinlikleri.com,
collage.furkanbaytekin.dev and pixabros.com, Bloggo/Passenger screenshots or
repo social images. Nothing from local folders outside this repo. Resized
to ≤ 800px wide, WebP, under `static/projects/`, with explicit
width/height to avoid layout shift.

## Left to the builder

- Exact copy wording; card ordering within a group.
- Fallback for a project with no good image (a tinted panel with the
  project's icon).
- Placement: projects section goes right after the hero.

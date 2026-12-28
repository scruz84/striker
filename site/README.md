# Public website

The page at <https://scruz84.github.io/striker/> (English) and
<https://scruz84.github.io/striker/es/> (Spanish). `.github/workflows/pages.yml` publishes it when a
change to this folder reaches `main`.

```bash
node site/build.mjs                            # writes site/dist, no dependencies to install
python3 -m http.server 8080 -d site/dist       # then open http://localhost:8080
```

- `texts.mjs` - every text, in both languages. The build fails if one is missing in either.
- `match.mjs` - the match replayed at the top, with the chronicle the game wrote for it.
- `build.mjs` - the page itself. `static/` - styles, script, fonts and images.

## When to update it

In the same change that makes it out of date:

- a screen shown in a screenshot looks different: retake that screenshot;
- a feature, a command or a document the page mentions changes: update `texts.mjs`, and the main
  `README.md` if it says the same.

## Retaking the screenshots

The main `README.md` shows the English ones from `static/img/`, so replacing a file updates both.

Each screen has four files, `<name>-<en|es>-<light|dark>.webp`:

| Files | Screen | Browser window | Saved as |
| --- | --- | --- | --- |
| `dashboard`, `lineup`, `market`, `player`, `league` | `/dashboard`, `/dashboard/lineup` (scrolled to the pitch), `/transfers`, `/player/:id`, `/division/:id` | 390 x 844, touch, scale 2 | 720 x 1558 |
| `desktop-dashboard`, `desktop-match`, `desktop-league` | `/dashboard`, `/match/:id`, `/division/:id` | 1440 x 900, scale 1.5 | 1600 x 1000 |
| `admin-overview`, `admin-world`, `admin-rules`, `admin-maintenance` | `/admin?tab=...` | 1440 x 900, scale 1.5 | 1600 x 1000 |

- Use a world made for the purpose, never a real server: no real people, emails or addresses.
- Play several rounds first, so that tables, results and statistics have something to show.
- Hide the development sign-in warning at the top of the app: a real server does not have it.
- The page crops the phone screenshots (`.shot-*` in `static/style.css`). Check that no row is cut
  in half, and that the alternative texts in `texts.mjs` still describe the picture.
- `share-en.png` and `share-es.png` (1200 x 630) are the top of the page, for links shared elsewhere.

# CLAUDE.md

A flashcard quizzer with two front ends that share one set of Markdown decks: a Bubble Tea terminal app and a static web app deployed to GitHub Pages. See README.md for user-facing usage, keys, and the card format.

## Commands

```sh
go run .                         # terminal app, all decks under ./decks (shuffled)
go run . -no-shuffle decks/lang  # file order, subset of decks
go run ./cmd/buildweb            # build static site into _site/ (open _site/index.html)
go test ./...                    # all tests (CI runs exactly this)
go test ./internal/cards -run TestParse   # single package / test
go vet ./...
```

There is no JS build or JS tests; `web/` is served as-is.

## Architecture

- `internal/cards` is the shared core used by both front ends:
  - `parse.go`: `Parse`/`Load` turn `.md` files into `Card`s. A card's deck name is its path relative to the loaded root, minus `.md` (`Card.Deck()`), so the same file can yield different deck names depending on which path was passed on the command line.
  - `segment.go`: `Split` breaks card text into prose and ``` fenced code segments; `Lexer` maps fence tags to Chroma lexers (with a few extra aliases). Both renderers go through these, so fence/language handling changes belong here.
- Terminal app (package `main` at the repo root): `main.go` holds the Bubble Tea model and study keys, `menu.go` the deck picker opened with `-`, `highlight.go` ANSI rendering via Chroma (Monokai, truecolor if `COLORTERM` says so).
- Web app: `cmd/buildweb` loads decks with the same parser, pre-renders every card to HTML (prose escaped, code highlighted with Chroma's HTML formatter using CSS classes), and writes `cards.js` (`window.FLASHCARDS = {cards, decks}`, a script rather than fetched JSON so `index.html` works from `file://`) plus `chroma.css`, alongside a copy of `web/`. `web/app.js` only handles state, keys, and clicks.
- The study/menu state machine is implemented twice: in Go (`main.go`, `menu.go`) and in JS (`web/app.js`). Keybindings and behavior (reveal/next, n/p, s, `-` menu with j/k/space/o/a/enter/esc, refusing an empty selection) are meant to match; change both together and keep the README and the hint text in sync.
- Prose is shown as plain text in both front ends (no Markdown rendering), so inline backticks in decks appear literally.
- `buildweb` deletes the output directory on every build; `checkOut` refuses outputs that overlap the cwd or any input. Keep that guard if touching the build.
- `.github/workflows/pages.yml` runs tests, builds `_site`, and deploys to Pages on push to `main`.
- `web/index.html` intentionally sets `noindex` meta tags; do not add a robots.txt block for the path (see the comment there).

## Decks

Decks live under `decks/<topic>/...md`. Format: `Q:` line, then `A:` line; the answer runs until the next `Q:`. Text before the first `Q:` (title/source comments) is ignored, and `Q:`/`A:` inside code fences are plain text. A question with no answer is a parse error, so `go test ./...` will not catch it but `go run .` or `go run ./cmd/buildweb` will.

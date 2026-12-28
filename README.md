# flashcards

A terminal flashcard quizzer built with Bubble Tea.

## Usage

```sh
go run .                      # all cards under ./decks, shuffled
go run . decks/lang           # just one directory
go run . decks/a.md decks/b   # any mix of files and directories
go run . -no-shuffle          # file order
```

Keys: `space`/`enter` shows the answer, then moves to the next card.
`n`/`p` go to the next/previous card, `s` reshuffles, `q` quits.

### Choosing decks

Each `.md` file is a deck. Press `-` to open the deck menu:

- `j`/`k` (or arrows) move, `space` toggles a deck, `o` selects only the deck under the cursor
- `a` selects all decks (or clears them all if they are already selected)
- `enter` starts studying the selected decks, `esc` (or `-`) closes the menu without changes

## Card format

Cards live in `.md` files. Each card is a `Q:` line followed by an `A:` line:

````markdown
# Optional title (ignored)

Q: What does the TLB cache?
A: Recent virtual-to-physical page translations.

Q: Answers can span multiple lines
A:
```go
for k, v := range m {}
```
Everything up to the next `Q:` is part of the answer.
````

`Q:` and `A:` lines inside ``` code fences are treated as plain text.

## Syntax highlighting

Code inside ``` fences is syntax highlighted (in both questions and answers) when
the fence names a language, e.g. ```` ```python ````. Tested tags include
`python`/`py`, `go`, `rust`/`rs`, `cpp`/`c++`, `c`, `javascript`/`js`,
`typescript`/`ts`, and `bash`/`sh`/`zsh`; most other languages work as well.
A fence with no language is shown as plain text.

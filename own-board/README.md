# OwnBoard

A sprint board in the style of Jira, with reports, kept in a local JSON file.

```sh
go run ./own-board                    # window
go run ./own-board -web               # no window; open http://127.0.0.1:8199
go run ./own-board -data board.json   # another board file
```

- **Board:** drag issues between To do, In progress and Done. Create, edit and
  delete them in dialogs.
- **Assignees:** a fixed team of five made-up people, plus Unassigned. Cards show
  a square with the assignee's initials.
- **Filters:** click one or more assignees, choose a type and a priority, or
  search by key, title, label, description or name. Clear filters resets them.
- **Right-click** a card to open, move, assign or delete it.
- **Text fields:** right-click for Cut, Copy, Paste and Select All.
- **Reports:** velocity (committed against completed points, the current sprint
  as the last bar), burndown, work by assignee, and issues by status, type and
  priority. They follow the board as it changes. Issues without an estimate are
  counted in a note, since point charts cannot show them. Every chart is plain
  CSS boxes.
- **Complete sprint** records its velocity, archives the done issues and moves
  the rest to the next sprint.

A new board starts with sample issues and six finished sprints.

Keys: `C` create, `/` search, `Esc` close.

With `-web` (or `-v`) there is no window: the board is served at
`http://127.0.0.1:8199` (`-addr`, loopback only) as real HTML, so text can be
selected and fields and cursors are the browser's own. The Go program still
holds the board; the browser reports clicks, typing, the wheel and drag and
drop. Right-clicking a text field opens the browser's menu. Ctrl+C stops it.

A board saved before assignees still opens; its untouched sample issues are
given their sample assignees once.

# OwnNotes

A text editor in the style of Notepad++: menus, file tabs, a folder
tree, line numbers, syntax colouring, find and replace, go to line, and line
commands. The editor itself is drawn by the app, not a textarea.

```sh
go run ./own-notes              # sample files in the user config directory
go run ./own-notes -dir ~/code  # any folder
go run ./own-notes -web         # no window; open http://127.0.0.1:8200
```

Unsaved text is kept in `.ownnotes-session.json` in the workspace and restored
on the next launch. Files must be UTF-8 and at most 2 MB.

It highlights Go, Python, JavaScript, TypeScript, HTML, XML, CSS, JSON, SQL,
Markdown, YAML, shell, C/C++, Java, Rust and log files.

- **Open and Save As:** a file dialog with an address field and shortcuts to the
  workspace, home, recent files, and both sides of WSL (the Windows drives from
  inside WSL; the WSL distributions from Windows). Paths like `C:\Users\...`,
  `\\wsl.localhost\...` and `/mnt/c/...` can be pasted on either side.
- **Recent files:** at the bottom of the File menu and in the file dialog.
- **Folder as Workspace:** a tree that follows changes on disk. Right-click for
  New File, New Folder, Rename, Delete and Copy Path. Delete moves the item to
  `.ownnotes-trash` in the workspace; Restore Last Deleted brings it back. The panel
  moves to the folder of a file opened from elsewhere; File > Open Folder as
  Workspace picks another. Only
  empty folders can be deleted, and hidden files and symlinks are not shown.
- **Tabs:** right-click for Close, Close All, All But This, to the Left, to the
  Right and Unchanged, plus save, copy path and zoom. Unsaved files ask first.
- **Changed elsewhere:** if another program changes an open file, you are asked
  to reload it or keep your text, and saving never replaces it without asking.
  Save All writes the other files first, then asks about each changed one.
- **Editor:** right-click for undo, clipboard and line commands.

With `-web` (or `-v`) there is no window: the app is served at
`http://127.0.0.1:8200` (`-addr`, loopback only) as real HTML until Ctrl+C, and
the browser gets the same clicks, drag selection, right-click menus and typing.
Dialog fields are the browser's own inputs, with its right-click menu. The
browser keeps Ctrl+N, Ctrl+W and Ctrl+T for itself (use the menus). Cut, Copy,
Paste and Copy Path chosen from a menu use the clipboard of the machine running
the app; the Ctrl shortcuts use the browser's.

Not supported: word wrap, column selection, and search across files.

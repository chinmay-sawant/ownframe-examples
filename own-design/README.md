# OwnDesign

Run the native editor from the repository root.

```sh
go run ./own-design
go run ./own-design -project ~/Designs
go run ./own-design -project ~/Designs -file Brand/Icons/badge.html
go run ./own-design -file ./poster.html
```

## Projects and files

A project is a folder on disk. On first launch, OwnDesign creates
`~/OwnDesign/Starter` and seeds it with `Orbit.html` when the project is empty.
You can also pass a folder as the first positional argument. With only
`-file`, the file’s parent becomes the project. Opening a folder selects
its first top-level HTML file or shows the starter artwork if there is none.

1. Choose **File → Open project** to browse folders or type a path. You can
   also drop a directory onto the window. **File → New project** creates
   a folder under the selected directory.
2. The left **Explorer** lists open projects. Click a project to switch to
   it or click the active project to collapse its tree. Each keeps its
   current design, unsaved edits, zoom and undo history for this session.
   **File → Close project** closes a saved project when another is open.
3. Expand a folder to select it as the destination. **Root** returns to
   the top level. Choose **+ Folder**, **+ Design** for a blank sheet, or
   **File → Save a copy** for a new version. Enter a name in the dialog.
   These commands never replace an existing name. The copy becomes active.
4. Enter part of a relative path and click **Find** to search subfolders.
   Page through results with the arrows. **Refresh** clears the search
   and rescans. Hidden directories, node_modules and symlinks are skipped.
5. Click a file to edit it. Only the active file is watched. Switching back
   checks for external changes. Save before changing files within a project.
   **Save HTML** writes all sheets in that file. Save each project before
   quitting. The list of open projects lasts until you exit.

The drawer lists .html and .htm files. Editing requires the OwnDesign
format documented below. The browser preview (`-web` on 127.0.0.1:8196)
uses single-file mode. Folder management and file drops are native features.

## Build a design

1. Choose **+ Sheet** at the bottom for a blank artboard or **Duplicate** in
   **Layers** to copy the current design. Enter a size such as `640 x 480` and
   a CSS background color in Artboard, then click **Apply**.
2. Drag a box, circle, text or button onto the artboard. Click a tool to insert
   directly. Drop a PNG or JPEG into the window to add a centered image.
   Each image can be up to 2 MiB and 8 megapixels. The HTML limit is 8 MiB.
3. Drag a layer to move it, the square to resize it, or the dot to rotate it.
   Drag empty space to pan. Use the bottom zoom buttons or **Reset view**.
   Arrow keys move a selection by 5 px outside text fields. **Snap 10** steps
   drags by 10 px and **Ratio** preserves proportions when resizing.
4. Drag a swatch onto a shape or click it to recolor the selection. Edit text
   or CSS in the inspector. A valid edit updates the canvas. **View HTML**
   shows the selected subtree with embedded image bytes abbreviated.
5. Use **Preview** to pulse the selected layer. Pause, resume, stop or select
   **Reduce motion**. The preview is editor-only. The inserted Button is a
   visual mockup with `aria-disabled="true"` and `data-action="not-implemented"`.
   It has no application code attached.

## Organize sheets and groups

**Layers** shows the document hierarchy in the right sidebar. **+ Child** adds
a blank sheet beneath the active sheet. **To root** promotes the active sheet.
The tabs and the drawer select the same sheets. **Insert** restores the tools.

- **Group** wraps a layer and its descendants in a new div.
- **Nest** moves the selection into the preceding sibling. **Lift** moves it
  out one level. Layers use parent-relative coordinates. For example, create
  a box, create text after it and click **Nest** with the text selected.
- Raise and lower move whole subtrees between siblings. Deleting a parent
  removes its descendants. Undo restores them. History holds up to 60 edits.
- Parent offsets are included in drag calculations. Rotated ancestors and
  custom transform origins can offset handles and drop targeting.

## Edit an export with an AI or text editor

Export once, then edit the same file while OwnDesign is open. OwnFrame's
static file watcher checks for updates at 250 ms intervals. The editor keeps
the last valid design on parse failure. If local edits conflict with the
file, export is blocked. **Reload HTML** loads the disk version and keeps
the prior design in Undo. Copy the disk file first if you need both versions.

A useful instruction for an external editor is

> Edit the inline CSS and text in this OwnDesign document. Keep the HTML
> well-formed with quoted attributes and self-closing meta and img tags.
> Preserve article order, data-sheet, data-parent, and unique data-layer
> names. Use nested divs with absolute, parent-relative pixel coordinates.
> Return the complete file without scripts, external resources or markdown.

The importer supports this structured HTML format. It does not import arbitrary
web pages, external stylesheets or JavaScript. Each article is a sheet.
`data-parent` is zero for a root sheet or the one-based index of an earlier
sheet. Groups can nest up to 12 levels. A group can contain plain text before
its child layers. Images use embedded PNG or JPEG data. The exported file is
standalone and contains no editor controls.

```html
<article data-sheet="Card" data-parent="0"
         style="position:relative;width:400px;height:500px;background:white;">
  <div data-layer="Panel" data-group="true"
       style="position:absolute;left:20px;top:20px;width:300px;height:180px;background:#ede9fe;">
    <div data-layer="Heading"
         style="position:absolute;left:12px;top:16px;width:240px;height:44px;font-size:24px;">Hello</div>
  </div>
</article>
```

The inspector accepts integer px geometry, rotate in degrees, opacity from 0
to 1, typography, colors, gradients, shadows, filters, clipping, masks, blending
and image fit/position. Keep declarations separated by semicolons. For example,
try `object-fit:cover;object-position:right center;` on a photograph. Individual
effects can change replay eligibility. External CSS URLs are unsupported.

## Development

Edit `studio.html` for the editor shell. Changes to this template require
regeneration. Changes to exported designs reload directly.

```sh
go generate ./own-design
go test ./own-design
go test -bench . -benchmem ./own-design
```

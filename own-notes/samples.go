//go:build !js

package main

//nolint:gochecknoglobals // reason: read-only sample files for a new workspace.
var samples = map[string]string{
	"readme.md":   "# OwnNotes\n\nA small editor in the style of Notepad++, built with OwnFrame.\n\n## Try it\n- Open a file from the panel on the left\n- `Ctrl+F` to find, `Ctrl+H` to replace\n- `Ctrl+D` duplicates a line, `Ctrl+L` deletes it\n\n> Unsaved text is kept when you close the window.\n",
	"server.go":   "package main\n\nimport (\n\t\"fmt\"\n\t\"net/http\"\n)\n\n// greet answers every request with a short message.\nfunc greet(w http.ResponseWriter, r *http.Request) {\n\tname := r.URL.Query().Get(\"name\")\n\tif name == \"\" {\n\t\tname = \"world\"\n\t}\n\tfmt.Fprintf(w, \"Hello, %s!\\n\", name)\n}\n\nfunc main() {\n\thttp.HandleFunc(\"/\", greet)\n\t/* The port is fixed for the demo. */\n\tif err := http.ListenAndServe(\":8080\", nil); err != nil {\n\t\tfmt.Println(err)\n\t}\n}\n",
	"config.json": "{\n  \"name\": \"ownframe-demo\",\n  \"version\": 3,\n  \"window\": {\n    \"width\": 1280,\n    \"height\": 800,\n    \"resizable\": true\n  },\n  \"plugins\": [\"search\", \"syntax\"],\n  \"proxy\": null\n}\n",
	"report.py":   "\"\"\"Summarise sprint points.\"\"\"\nimport csv\n\n\ndef total(path):\n    points = 0\n    with open(path) as handle:\n        for row in csv.DictReader(handle):\n            if row[\"status\"] == \"done\":  # finished work only\n                points += int(row[\"points\"])\n    return points\n\n\nif __name__ == \"__main__\":\n    print(total(\"sprint.csv\"))\n",
	"index.html":  "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n  <meta charset=\"utf-8\">\n  <title>Sprint dashboard</title>\n  <style>\n    body { margin: 0; color: #172b4d; }\n  </style>\n</head>\n<body>\n  <!-- One card per sprint -->\n  <div id=\"root\" class=\"dashboard\">\n    <h1>Velocity</h1>\n  </div>\n  <script>\n    const points = [21, 26, 24]; // last three sprints\n  </script>\n</body>\n</html>\n",
	"styles.css":  "/* Board columns */\n.column {\n  width: 280px;\n  padding: 8px;\n  background-color: #f4f5f7;\n}\n\n.card:hover {\n  box-shadow: 0 1px 2px rgba(9, 30, 66, 0.25);\n}\n\n@media (max-width: 900px) {\n  .column { width: 100%; }\n}\n",
	"velocity.ts": "interface Sprint {\n  name: string;\n  committed: number;\n  completed: number;\n}\n\n/* Average completed points. */\nexport function velocity(sprints: Sprint[]): number {\n  const total = sprints.reduce((sum, s) => sum + s.completed, 0);\n  return sprints.length ? total / sprints.length : 0;\n}\n",
	"main.rs":     "// Count the words in a line.\nfn count(line: &str) -> usize {\n    line.split_whitespace().count()\n}\n\nfn main() {\n    let mut total = 0;\n    total += count(\"hello from OwnNotes\");\n    println!(\"{}\", total);\n}\n",
	"app.log":     "2026-12-24 09:00:01 INFO  service started on :8080\n2026-12-24 09:00:07 DEBUG cache warmed in 214ms\n2026-12-24 09:14:32 WARN  slow query took 1.8s\n2026-12-24 09:14:33 INFO  request GET /reports 200\n2026-12-24 09:21:10 ERROR database connection reset\n2026-12-24 09:21:12 INFO  reconnected\n",
	"queries.sql": "-- Open issues per status\nSELECT status, COUNT(*) AS total\nFROM issues\nWHERE deleted = 0\nGROUP BY status\nORDER BY total DESC;\n",
}

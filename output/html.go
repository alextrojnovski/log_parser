package output

import (
	"go_pet/models"
	"html/template"
	"os"
)

type HTMLOutput struct {
	file    *os.File
	entries []models.LogEntry
}

func NewHTMLOutput(filename string) (*HTMLOutput, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}

	return &HTMLOutput{
		file:    file,
		entries: []models.LogEntry{},
	}, nil
}

func (h *HTMLOutput) Write(entry models.LogEntry) error {
	h.entries = append(h.entries, entry)
	return nil
}

func (h *HTMLOutput) Close() error {
	defer h.file.Close()

	tmpl := `<!DOCTYPE html>
<html>
<head>
    <title>Log Results</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        table { border-collapse: collapse; width: 100%; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #4CAF50; color: white; }
        tr:nth-child(even) { background-color: #f2f2f2; }
        .ERROR { color: red; font-weight: bold; }
        .WARN { color: orange; }
        .INFO { color: green; }
    </style>
</head>
<body>
    <h1>Log Results</h1>
    <p>Total entries: {{.Count}}</p>
    <table>
        <thead>
            <tr>
                <th>Timestamp</th>
                <th>Level</th>
                <th>Message</th>
                <th>Source</th>
            </tr>
        </thead>
        <tbody>
        {{range .Entries}}
            <tr>
                <td>{{.Timestamp}}</td>
                <td class="{{.Level}}">{{.Level}}</td>
                <td>{{.Message}}</td>
                <td>{{.Source}}</td>
            </tr>
        {{end}}
        </tbody>
    </table>
</body>
</html>`

	t := template.Must(template.New("html").Parse(tmpl))

	data := struct {
		Entries []models.LogEntry
		Count   int
	}{
		Entries: h.entries,
		Count:   len(h.entries),
	}

	return t.Execute(h.file, data)
}

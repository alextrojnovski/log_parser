package parser

type LogEntry struct {
	Timestamp string
	Level     string
	Message   string
	Source    string
	Raw       string
	Fields    map[string]interface{}
}

type LogFormat interface {
	Parse(line string) (*LogEntry, error)
	Name() string
}

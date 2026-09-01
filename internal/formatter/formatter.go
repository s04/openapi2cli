package formatter

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Format writes the response body to w in the specified format.
func Format(body []byte, format string, w io.Writer) error {
	switch format {
	case "raw":
		_, err := w.Write(body)
		if err == nil {
			fmt.Fprintln(w)
		}
		return err
	case "yaml":
		return formatYAML(body, w)
	case "table":
		return formatTable(body, w)
	case "json", "":
		return formatJSON(body, w)
	default:
		return fmt.Errorf("unsupported output format: %s (supported: json, yaml, table, raw)", format)
	}
}

func formatJSON(body []byte, w io.Writer) error {
	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		_, err := w.Write(body)
		return err
	}

	pretty, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		_, err := w.Write(body)
		return err
	}

	_, err = fmt.Fprintln(w, string(pretty))
	return err
}

func formatYAML(body []byte, w io.Writer) error {
	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		_, err := w.Write(body)
		return err
	}

	yamlData, err := yaml.Marshal(data)
	if err != nil {
		_, err := w.Write(body)
		return err
	}

	_, err = w.Write(yamlData)
	return err
}

func formatTable(body []byte, w io.Writer) error {
	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		_, err := w.Write(body)
		return err
	}

	switch v := data.(type) {
	case []any:
		return renderArrayTable(v, w)
	case map[string]any:
		return renderObjectTable(v, w)
	default:
		_, err := fmt.Fprintln(w, string(body))
		return err
	}
}

func renderArrayTable(items []any, w io.Writer) error {
	if len(items) == 0 {
		fmt.Fprintln(w, "(empty)")
		return nil
	}

	// Collect all keys from first item
	first, ok := items[0].(map[string]any)
	if !ok {
		// Not an array of objects, just print values
		for _, item := range items {
			fmt.Fprintln(w, item)
		}
		return nil
	}

	var headers []string
	for k := range first {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	// Calculate column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	var rows [][]string
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		row := make([]string, len(headers))
		for i, h := range headers {
			val := fmt.Sprintf("%v", obj[h])
			if obj[h] == nil {
				val = ""
			}
			// Truncate long values
			if len(val) > 50 {
				val = val[:47] + "..."
			}
			row[i] = val
			if len(val) > widths[i] {
				widths[i] = len(val)
			}
		}
		rows = append(rows, row)
	}

	// Print header
	printRow(w, headers, widths)
	// Print separator
	sep := make([]string, len(headers))
	for i, width := range widths {
		sep[i] = strings.Repeat("-", width)
	}
	printRow(w, sep, widths)
	// Print rows
	for _, row := range rows {
		printRow(w, row, widths)
	}

	return nil
}

func renderObjectTable(obj map[string]any, w io.Writer) error {
	var keys []string
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	maxKeyLen := 0
	for _, k := range keys {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}

	for _, k := range keys {
		val := fmt.Sprintf("%v", obj[k])
		if len(val) > 80 {
			val = val[:77] + "..."
		}
		fmt.Fprintf(w, "%-*s  %s\n", maxKeyLen, k, val)
	}

	return nil
}

func printRow(w io.Writer, cols []string, widths []int) {
	for i, col := range cols {
		if i > 0 {
			fmt.Fprint(w, "  ")
		}
		if i == len(cols)-1 {
			// Don't pad the last column; trailing whitespace is noise.
			fmt.Fprint(w, col)
			continue
		}
		fmt.Fprintf(w, "%-*s", widths[i], col)
	}
	fmt.Fprintln(w)
}

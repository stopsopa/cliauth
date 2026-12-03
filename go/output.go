package main

import (
	"bytes"
	"encoding/json"
	"strings"
)

// jsonString encodes a string as json, without escaping of < > & (not needed outside of html)
func jsonString(value string) string {
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)

	encoder.SetEscapeHTML(false)

	// encoding of a string can't fail
	_ = encoder.Encode(value)

	return strings.TrimRight(buffer.String(), "\n")
}

// formatOutput builds what is printed to stdout, depending on the mode:
//
//	plain:         value of the only field
//	json:          {"field":"value",...}        (order of the fields as given in the command line)
//	map:           ENV='value' lines
//	map + export:  export ENV='value' lines     (for eval in the calling shell)
//
// Values of map are in single quotes with each ' replaced with '\” - nothing in the value
// is interpreted by the shell, so the lines are safe to source / eval.
func formatOutput(a Args, values []string) string {
	switch a.Mode {
	case ModeJSON:
		pairs := make([]string, len(a.Fields))

		for i, field := range a.Fields {
			pairs[i] = jsonString(field) + ":" + jsonString(values[i])
		}

		return "{" + strings.Join(pairs, ",") + "}"
	case ModeMap:
		prefix := ""

		if a.Export {
			prefix = "export "
		}

		lines := make([]string, len(a.Envs))

		for i, env := range a.Envs {
			lines[i] = prefix + env + "='" + strings.ReplaceAll(values[i], "'", `'\''`) + "'"
		}

		return strings.Join(lines, "\n")
	}

	return values[0]
}

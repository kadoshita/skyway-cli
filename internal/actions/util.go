// Package actions contains the executable core of each CLI subcommand.
// Cobra Run functions in cmd/ read flags/viper values into an Input struct
// and delegate to a function here. The wizard (cmd/interactive*.go) does the
// same after collecting values via huh forms. Keeping the logic here lets
// both entry points share code without invoking cobra recursively.
package actions

import (
	"encoding/json"
	"fmt"
	"io"
)

// WriteJSON writes v as JSON to w, using MarshalIndent when pretty is true.
// Behavior matches the previous ad-hoc formatting in cmd/*.go so existing
// output stays byte-for-byte identical.
func WriteJSON(w io.Writer, v any, pretty bool) error {
	var (
		b   []byte
		err error
	)
	if pretty {
		b, err = json.MarshalIndent(v, "", "  ")
	} else {
		b, err = json.Marshal(v)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

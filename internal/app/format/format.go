package format

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pkg/errors"

	config "github.com/breml/logstash-config"
	"github.com/breml/logstash-config/ast"
)

type Format struct {
	out           io.Writer
	writeToSource bool
}

func New(out io.Writer, writeToSource bool) Format {
	return Format{
		out:           out,
		writeToSource: writeToSource,
	}
}

func (f Format) Run(args []string) error {
	for _, filename := range args {
		stat, err := os.Stat(filename)
		if err != nil {
			return errors.Errorf("%s: %v", filename, err)
		}
		if stat.IsDir() {
			continue
		}

		input, err := os.ReadFile(filename)
		if err != nil {
			return errors.Errorf("%s: %v", filename, err)
		}

		c, err := config.Parse(filename, input)
		if err != nil {
			if errMsg, hasErr := config.GetFarthestFailure(); hasErr {
				if !strings.Contains(err.Error(), errMsg) {
					return errors.Errorf("%s: %v\n%s", filename, err, errMsg)
				}
			}
			return errors.Errorf("%s: %v", filename, err)
		}

		if f.writeToSource {
			formatted := []byte(c.(ast.Config).String())
			if bytes.Equal(input, formatted) {
				continue
			}
			if err := os.WriteFile(filename, formatted, 0o666); err != nil {
				return errors.Wrap(err, "failed to write formatted configuration")
			}
			continue
		}

		fmt.Fprint(f.out, c)
	}

	return nil
}

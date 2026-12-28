// File: "config_test.go"

package xlog

import (
	"reflect"
	"strings"
	"testing"
)

func Test_Config_NoDocTags(t *testing.T) {
	for field := range reflect.TypeFor[Config]().Fields() {
		// Проверяем и некорректно экранированные теги, которые Lookup игнорирует.
		if strings.Contains(string(field.Tag), `doc:"`) {
			t.Errorf("Config.%s has a doc tag; use a field comment instead", field.Name)
		}
	}
}

// EOF: "config_test.go"

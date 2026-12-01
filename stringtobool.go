// File: "stringtobool.go"

package xlog

import (
	"strconv"
	"strings"
)

// StringToBool преобразует строку в булево значение.
// Допустимы следующие варианты входных значений:
//
//	true:  "true", "True", "yes", "YES", "on", "1", "2", "99"
//	false: "false", "FALSE", "no", "Off", "0", "Abra-Cadabra", ""
//
// В случае ошибки (по умолчанию) возвращается false.
// Функция используется при обработке переменных окружения и флагов.
func StringToBool(s string) bool {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	switch s {
	case "true", "on", "yes":
		return true
	case "false", "off", "no", "":
		return false
	}
	i, err := strconv.Atoi(s)
	if err == nil {
		return i != 0
	}
	return false // by default
}

// StringToInt преобразует строку к целому числу.
// В случае ошибки возвращается 0.
// Функция используется при обработке переменных окружения и флагов.
func StringToInt(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return val
}

// EOF: "stringtobool.go"

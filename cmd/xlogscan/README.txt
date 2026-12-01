Command xlogscan - разбор и выборка из журналов формата xlog.

Читает text/JSON-строки журнала, фильтрует по уровню, подсистеме и полям,
умеет показывать хвост и сводку по уровням. Используется для диагностики
сервера/клиента без grep по сырому JSON.

CONSTANTS

const (
	APP_NAME         = "xlogscan"         // имя приложения
	APP_DESCRIPTION  = "X-Logger Scanner" // описание приложения
	VERSION_MAJOR    = "x"                // старший номер версии
	VERSION_MINOR    = "y"                // младший номер версии
	VERSION_BUILD    = "z"                // номер сборки
	DEBUG_CTRL_BS    = true               // Подключить обработчик сигнала на Ctrl+\
	LOGROTATE_SIGHUP = true               // Ротация журнала по SIGHUP
)

VARIABLES

var BuildTime string
var GitHash string
var Version = VERSION_MAJOR + "." + VERSION_MINOR + "." + VERSION_BUILD

TYPES

type Opt struct {
	File  string // входной файл журнала
	Chain bool   // признак обработки цепочки
}
    Опции командной строки


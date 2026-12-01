// File: "logger.go"
//go:build go1.27

package xlog

import (
	"log/slog" // go>=1.21
)

// Logger описывает полную структуру управления логгером.
type Logger struct {

	// Logger - указатель на стандартный slog-логгер.
	// Допустимо (и рекомендуется) использовать сигнатуры стандартного
	// пакета "log/slog" при организации процесса логгирования в приложениях,
	// потому именно данный указатель является основной целью функций (фабрик)
	// инициализирующих структуру Logger.
	*slog.Logger

	// Level - структура для безопасного управления уровнем логирования.
	// Для изменения уровня логирования в процессе
	// выполнения программы может использоваться её метод Set().
	// Метод Level() возвращает текущий уровень логирования.
	Level *slog.LevelVar

	// Writer - это обобщенный интерфейс писателя логов.
	// Данный интерфейс имеет метод Rotate() который может
	// использоваться для принудительной ротации логов в приложении,
	// например, по сигналу SIGHUP.
	// Метод IsRotatable() возвращает признак возможности ротации файла журнала.
	// Интерфейс содержит так же стандартный метод Write(),
	// который может использоваться для прямой записи в канал и/или
	// в файл журнала.
	// Пакет имеет фабрику для данных интерфейсов NewWriter().
	Writer
}

// Slog возвращает текущий указатель *slog.Logger
func (log *Logger) Slog() *slog.Logger { return log.Logger }

// Slog возвращает указатель *slog.Logger из текущего
// (глобального) логгера
func Slog() *slog.Logger { return Current().Logger }

// GetLevel возвращает текущий уровень логирования -
// обёртка для вызова c.Leveler.Level()
func (log *Logger) GetLevel() slog.Level { return log.Level.Level() }

// GetLevel возвращает текущий уровень логирования для глобального логгера
func GetLevel() slog.Level { return Current().GetLevel() }

// SetLevel обновляет уровень логирования -
// обёртка для вызова log.Level.Set()
func (log *Logger) SetLevel(level slog.Level) { log.Level.Set(level) }

// SetLevel обновляет уровень логирования для глобального логгера
func SetLevel(level slog.Level) { Current().SetLevel(level) }

// Rotate производит ротацию файла журнала (если это возможно) -
// обёртка для вызова c.Writer.Rotable()/c.Writer.Rotate().
// К примеру, в реальных приложениях возможна организация ротации
// логов по сигналу SIGHUP.
func (log *Logger) Rotate() error {
	if !log.Writer.IsRotatable() {
		return ErrNotRotatable // ротация не предусмотрена конфигурацией
	}
	return log.Writer.Rotate()
}

// Rotate производит ротацию файла журнала (если это возможно)
// для глобального логгера.
// К примеру, в реальных приложениях возможна организация ротации
// логов по сигналу SIGHUP.
func Rotate() error {
	return Current().Rotate()
}

// IsRotatable возвращает признак возможности ротации файла журнала
func (log *Logger) IsRotatable() bool { return log.Writer.IsRotatable() }

// IsRotatable возвращает признак возможности ротации файла журнала
// для глобального логгера
func IsRotatable() bool { return Current().IsRotatable() }

// EOF: "logger.go"

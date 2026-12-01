// File: "signal_unix_test.go"
//go:build linux || aix

package signal

import (
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/azorg/xlog"
)

// waitTimeout - предельное время ожидания реакции на сигнал/уведомление.
// Достаточно велико для медленных CI, но исключает бесконечное зависание.
const waitTimeout = 3 * time.Second

// signalCase связывает системный сигнал с каналом-приёмником.
type signalCase struct {
	name string
	sig  syscall.Signal
	ch   chan None
}

// signalCases перечисляет все штатные сигналы, которые обрабатывает
// пакет.
func signalCases() []signalCase {
	return []signalCase{
		{"SIGINT", syscall.SIGINT, CtrlC},
		{"SIGTSTP", syscall.SIGTSTP, CtrlZ},
		{"SIGQUIT", syscall.SIGQUIT, CtrlBS},
		{"SIGTERM", syscall.SIGTERM, SIGTERM},
		{"SIGHUP", syscall.SIGHUP, SIGHUP},
	}
}

// drain импортирует все накопленные значения канала.
func drain(ch chan None) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}

// drainAll опустошает все каналы пакета (изоляция между тестами).
func drainAll() {
	for _, tc := range signalCases() {
		drain(tc.ch)
	}
}

// receive ждёт значение из канала с таймаутом.
func receive(t *testing.T, what string, ch chan None) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(waitTimeout):
		t.Fatalf("%s: no notification within %s", what, waitTimeout)
	}
}

// Test_Channels_Ready проверяет, что все каналы созданы обработчиком
// сигналов (init) и имеют штатный размер буфера.
func Test_Channels_Ready(t *testing.T) {
	for _, tc := range signalCases() {
		if tc.ch == nil {
			t.Fatalf("%s: channel is nil", tc.name)
		}
		if got := cap(tc.ch); got != CHAN_SIZE {
			t.Fatalf("%s: cap = %d, want %d", tc.name, got, CHAN_SIZE)
		}
	}
}

// Test_Signal_Delivery проверяет сквозную доставку: реальный сигнал,
// посланный процессу, попадает в соответствующий канал.
func Test_Signal_Delivery(t *testing.T) {
	drainAll()
	t.Cleanup(drainAll)

	for _, tc := range signalCases() {
		t.Run(tc.name, func(t *testing.T) {
			drainAll()
			if err := syscall.Kill(os.Getpid(), tc.sig); err != nil {
				t.Fatalf("kill(%s): %v", tc.name, err)
			}
			receive(t, tc.name, tc.ch)
		})
	}
}

// Test_Wait_CtrlC_Resume проверяет, что Wait возвращает true и
// "продолжает" приложение по Ctrl+C (SIGINT).
func Test_Wait_CtrlC_Resume(t *testing.T) {
	drainAll()
	t.Cleanup(drainAll)

	done := make(chan bool, 1)
	go func() { done <- Wait() }()

	if !send(CtrlC) {
		t.Fatal("send(CtrlC) = false, want true")
	}
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("Wait() = false, want true")
		}
	case <-time.After(waitTimeout):
		t.Fatal("Wait() did not return after CtrlC")
	}
}

// Test_Wait_NoResume проверяет, что Wait возвращает false (без
// продолжения) при SIGHUP/SIGTERM.
func Test_Wait_NoResume(t *testing.T) {
	for _, tc := range []struct {
		name string
		ch   chan None
	}{
		{"SIGHUP", SIGHUP},
		{"SIGTERM", SIGTERM},
	} {
		t.Run(tc.name, func(t *testing.T) {
			drainAll()
			t.Cleanup(drainAll)

			done := make(chan bool, 1)
			go func() { done <- Wait() }()

			if !send(tc.ch) {
				t.Fatalf("send(%s) = false, want true", tc.name)
			}
			select {
			case ok := <-done:
				if ok {
					t.Fatalf("Wait() = true after %s, want false", tc.name)
				}
			case <-time.After(waitTimeout):
				t.Fatalf("Wait() did not return after %s", tc.name)
			}
		})
	}
}

// Test_Wait_CtrlBS_Abort проверяет, что Ctrl+\ приводит к вызову
// FatalFunc (аварийному завершению) и Wait возвращает false. Глобальный
// os.Exit подменяется, чтобы не убить тестовый процесс.
func Test_Wait_CtrlBS_Abort(t *testing.T) {
	old := xlog.FatalFunc
	called := make(chan int, 1)
	xlog.FatalFunc = func(code int) { called <- code }
	t.Cleanup(func() { xlog.FatalFunc = old })

	drainAll()
	t.Cleanup(drainAll)

	done := make(chan bool, 1)
	go func() { done <- Wait() }()

	if !send(CtrlBS) {
		t.Fatal("send(CtrlBS) = false, want true")
	}
	select {
	case code := <-called:
		if code != 1 {
			t.Fatalf("FatalFunc code = %d, want 1", code)
		}
	case <-time.After(waitTimeout):
		t.Fatal("FatalFunc was not called after CtrlBS")
	}

	select {
	case ok := <-done:
		if ok {
			t.Fatal("Wait() = true after CtrlBS, want false")
		}
	case <-time.After(waitTimeout):
		t.Fatal("Wait() did not return after CtrlBS")
	}
}

// EOF: "signal_unix_test.go"

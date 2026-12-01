// File: "signal_test.go"

package signal

import (
	"os"
	"testing"

	"github.com/azorg/xlog"
)

// TestMain настраивает общий логгер пакета один раз на весь прогон.
// Уровень trace, чтобы были видны сообщения обработчика сигналов.
func TestMain(m *testing.M) {
	cfg := xlog.Config{Level: "trace", Format: "tint"}
	xlog.Env(&cfg, "LOG_")
	xlog.Setup(cfg)
	os.Exit(m.Run())
}

// Test_Send_NonBlocking проверяет, что send не блокируется: значения
// кладутся в буфер, а при переполнении send возвращает false, не ожидая
// читателя.
func Test_Send_NonBlocking(t *testing.T) {
	ch := make(chan None, 1)

	if !send(ch) {
		t.Fatal("send to empty buffered channel = false, want true")
	}
	if send(ch) {
		t.Fatal("send to full buffered channel = true, want false")
	}
	if got := len(ch); got != 1 {
		t.Fatalf("len(ch) = %d, want 1", got)
	}

	<-ch
	if !send(ch) {
		t.Fatal("send after drain = false, want true")
	}
}

// Test_Send_BufferCapacity проверяет, что в буфер помещается ровно
// cap(ch) значений, а следующий send отбрасывается.
func Test_Send_BufferCapacity(t *testing.T) {
	ch := make(chan None, 3)
	for i := 0; i < cap(ch); i++ {
		if !send(ch) {
			t.Fatalf("send #%d = false, want true", i)
		}
	}
	if send(ch) {
		t.Fatal("send beyond capacity = true, want false")
	}
	if got := len(ch); got != cap(ch) {
		t.Fatalf("len(ch) = %d, want %d", got, cap(ch))
	}
}

// EOF: "signal_test.go"

# AGENT-LOG — журнал ИИ-агента (signal)

До 2026-12-13 файл назывался `signal/ChangeLog.ai` (ai-rnd D-16, playbook E); записи и порядок не менялись.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
  `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
  именем (34 файла). Код и поведение не менялись. Файлы:
  signal_wait.go.


## 2026.10.17 [СБ] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО: signal_test.go переписан - прежний TestSignal() вызывал
  Wait() без сигнала и подвешивал прогон (пакет исключался из регресса).
  Новые тесты: Test_Send_NonBlocking/Test_Send_BufferCapacity (send без
  блокировки и предел буфера), Test_Channels_Ready, Test_Signal_Delivery
  (реальные сигналы через syscall.Kill по всем SIGINT/SIGTSTP/SIGQUIT/
  SIGTERM/SIGHUP), Test_Wait_CtrlC_Resume, Test_Wait_NoResume,
  Test_Wait_CtrlBS_Abort (подмена xlog.FatalFunc вместо os.Exit). Всё
  ожидание ограничено таймаутом; пакет возвращён в make regress.

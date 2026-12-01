package serial

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/number571/hidden-lake/internal/utils/funcs"
	"go.bug.st/serial"
)

const (
	CStartByte = 0xC3
)

func OpenSerialPort(ctx context.Context, portName string, mode *serial.Mode) (serial.Port, error) {
	port, err := serial.Open(portName, mode)
	if err != nil {
		return nil, fmt.Errorf("open port %s: %w", portName, err)
	}

	// На платах ESP32 (Heltec, T-Beam) открытие порта может вызвать перезагрузку контроллера
	// из-за переключения линий DTR/RTS. Даем плате 2 секунды на старт.
	// Для nRF52 (RAK4631) явно включаем DTR, иначе плата не будет отдавать данные в USB CDC:
	_ = port.SetDTR(true)
	if err := funcs.SleepWithContext(ctx, 2*time.Second); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	// Отправляем последовательность пробуждения (32 байта 0xC3), чтобы переключить
	// Serial-интерфейс из режима текстовых логов в режим приема Protobuf-фреймов
	wakeUp := make([]byte, 32)
	for i := range wakeUp {
		wakeUp[i] = CStartByte
	}
	if _, err := port.Write(wakeUp); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	if err := funcs.SleepWithContext(ctx, 100*time.Millisecond); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	return port, nil
}

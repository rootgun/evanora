// Package sources — общий контракт источников v2: sentinel-ошибки, по
// которым Ф4 различает исходы fetch. Пакет чистый, I/O нет.
package sources

import "errors"

// ErrBlocked — страница анти-бота (маркеры Яндекса: unusual traffic,
// are you a robot, подтвердите, что вы не робот; RECON §4). Источники
// возвращают её вместо разбора страницы; вызывающий код сверяется через
// errors.Is (контракт Ф4).
var ErrBlocked = errors.New("sources: анти-бот страница")

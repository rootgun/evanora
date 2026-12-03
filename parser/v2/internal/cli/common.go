// common.go — общая инфраструктура команд CLI (Ф6, §11): открытие
// config.yaml/score.yaml/БД (openApp) и выбор прогона (resolveRun:
// -run N или последний). Все ошибки заворачиваются через %w; код
// выхода при ошибке — exitFail (1).
package cli

import (
	"fmt"
	"os"

	"evanora/parser/v2/internal/config"
	"evanora/parser/v2/internal/score"
	"evanora/parser/v2/internal/store"
)

// exitFail — код выхода при ошибке выполнения команды (§11: успех 0,
// usage 2, ошибка 1).
const exitFail = 1

// app — общее состояние реализованных команд: конфиг, спецификация
// score и открытая БД. warns — предупреждения конфига и score
// (печатаются один раз при openApp).
type app struct {
	cfg   *config.Config
	warns []string
	sc    *score.Spec
	st    *store.Store
}

// openApp читает config.yaml, печатает предупреждения конфига и score
// в stderr ОДИН РАЗ при старте (§6: не на каждый лид), загружает
// score.yaml по пути конфига (config.ScorePath уже разрешён
// относительно каталога конфига) и открывает БД.
func openApp(configPath string) (*app, error) {
	cfg, cfgWarns, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("открыть конфиг: %w", err)
	}
	sc, scoreWarns, err := score.Load(cfg.ScorePath)
	if err != nil {
		return nil, fmt.Errorf("открыть score: %w", err)
	}
	st, err := store.Open(cfg.Storage.DB)
	if err != nil {
		return nil, fmt.Errorf("открыть БД: %w", err)
	}
	a := &app{
		cfg:   cfg,
		warns: append(append([]string{}, cfgWarns...), scoreWarns...),
		sc:    sc,
		st:    st,
	}
	a.printWarns()
	return a, nil
}

// printWarns печатает накопленные предупреждения один раз в os.Stderr
// (префикс «предупреждение:» — стиль warning'ов Ф2–Ф5).
func (a *app) printWarns() {
	for _, w := range a.warns {
		fmt.Fprintf(os.Stderr, "предупреждение: %s\n", w)
	}
}

// resolveRun выбирает прогон для команды (§11): -run N > 0 — прогон по
// id; иначе — последний (LastRun). Прогона нет — ошибка «прогонов нет».
func resolveRun(a *app, flagRunID int) (*store.Run, error) {
	if flagRunID > 0 {
		run, ok, err := a.st.Run(int64(flagRunID))
		if err != nil {
			return nil, fmt.Errorf("прогон %d: %w", flagRunID, err)
		}
		if !ok {
			return nil, fmt.Errorf("прогон %d не найден", flagRunID)
		}
		return run, nil
	}
	run, ok, err := a.st.LastRun()
	if err != nil {
		return nil, fmt.Errorf("последний прогон: %w", err)
	}
	if !ok {
		return nil, fmt.Errorf("прогонов нет")
	}
	return run, nil
}

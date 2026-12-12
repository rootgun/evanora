// Тесты main нотификатора (веха M4): без -dry-run нужны
// TELEGRAM_BOT_TOKEN и TELEGRAM_CHAT_ID, с -dry-run env не требуются.
package main

import (
	"strings"
	"testing"
)

// TestSenderFromEnv — dry-run не требует env; без dry-run пустые
// переменные дают ошибку с именем переменной; заполненные — клиент с этими
// значениями.
func TestSenderFromEnv(t *testing.T) {
	env := func(vals map[string]string) func(string) string {
		return func(key string) string { return vals[key] }
	}

	if tg, err := senderFromEnv(true, env(nil)); err != nil || tg != nil {
		t.Errorf("dry-run: tg=%v err=%v, хочу nil, nil", tg, err)
	}

	_, err := senderFromEnv(false, env(nil))
	if err == nil || !strings.Contains(err.Error(), "TELEGRAM_BOT_TOKEN") {
		t.Errorf("без env ошибка про TELEGRAM_BOT_TOKEN, получено: %v", err)
	}

	_, err = senderFromEnv(false, env(map[string]string{"TELEGRAM_BOT_TOKEN": "TESTTOKEN"}))
	if err == nil || !strings.Contains(err.Error(), "TELEGRAM_CHAT_ID") {
		t.Errorf("без chat_id ошибка про TELEGRAM_CHAT_ID, получено: %v", err)
	}

	tg, err := senderFromEnv(false, env(map[string]string{
		"TELEGRAM_BOT_TOKEN": "TESTTOKEN",
		"TELEGRAM_CHAT_ID":   "12345",
	}))
	if err != nil {
		t.Fatalf("senderFromEnv: %v", err)
	}
	if tg == nil || tg.Token != "TESTTOKEN" || tg.ChatID != "12345" {
		t.Errorf("клиент = %+v, хочу token TESTTOKEN и chat_id 12345", tg)
	}
}

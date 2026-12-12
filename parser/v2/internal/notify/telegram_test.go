// Тесты Telegram-клиента (веха M4 плана «Доставка лидов в Telegram»):
// httptest.Server проверяет sendMessage (form, parse_mode=HTML),
// sendDocument (multipart с байтами zip), повтор на 429 и отсутствие
// повтора на 400. Токен в тестах — фиктивный (R9).
package notify

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// testToken — фиктивный токен тестов (R9): в ошибках его быть не должно.
const testToken = "TESTTOKEN"

// newTestTelegram — клиент на httptest.Server: HTTP-клиент сервера,
// Sleep подменён (паузы не спят по-настоящему).
func newTestTelegram(t *testing.T, srv *httptest.Server, sleeps *[]time.Duration) *Telegram {
	t.Helper()
	var mu sync.Mutex
	return &Telegram{
		BaseURL: srv.URL,
		Token:   testToken,
		ChatID:  "12345",
		HTTP:    srv.Client(),
		Sleep: func(d time.Duration) {
			mu.Lock()
			defer mu.Unlock()
			*sleeps = append(*sleeps, d)
		},
	}
}

// TestTelegramSendMessage — POST /bot<token>/sendMessage с полями chat_id,
// text и parse_mode=HTML; из ответа возвращается message_id.
func TestTelegramSendMessage(t *testing.T) {
	var gotPath, gotMethod, gotChat, gotText, gotMode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotChat = r.PostFormValue("chat_id")
		gotText = r.PostFormValue("text")
		gotMode = r.PostFormValue("parse_mode")
		io.WriteString(w, `{"ok":true,"result":{"message_id":42}}`)
	}))
	defer srv.Close()

	var sleeps []time.Duration
	tg := newTestTelegram(t, srv, &sleeps)
	id, err := tg.SendMessage(context.Background(), "<b>привет</b>")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if id != 42 {
		t.Errorf("SendMessage вернул message_id %d, хочу 42", id)
	}
	if want := "/bot" + testToken + "/sendMessage"; gotPath != want {
		t.Errorf("путь запроса = %q, хочу %q", gotPath, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("метод = %q, хочу POST", gotMethod)
	}
	if gotChat != "12345" {
		t.Errorf("chat_id = %q, хочу 12345", gotChat)
	}
	if gotText != "<b>привет</b>" {
		t.Errorf("text = %q, хочу %q", gotText, "<b>привет</b>")
	}
	if gotMode != "HTML" {
		t.Errorf("parse_mode = %q, хочу HTML", gotMode)
	}
	if len(sleeps) != 0 {
		t.Errorf("успешная отправка спала %d раз, хочу 0", len(sleeps))
	}
}

// TestTelegramSendDocument — POST multipart: поля chat_id и caption, файл
// document с байтами zip; из ответа возвращается message_id.
func TestTelegramSendDocument(t *testing.T) {
	wantBytes := testZipBytes(t)
	var gotPath, gotChat, gotCaption string
	var gotFile []byte
	var gotFilename string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
			return
		}
		gotChat = r.FormValue("chat_id")
		gotCaption = r.FormValue("caption")
		f, hdr, err := r.FormFile("document")
		if err != nil {
			t.Errorf("FormFile(document): %v", err)
			return
		}
		defer f.Close()
		gotFilename = hdr.Filename
		gotFile, _ = io.ReadAll(f)
		io.WriteString(w, `{"ok":true,"result":{"message_id":42}}`)
	}))
	defer srv.Close()

	zipPath := writeTempFile(t, "leads-test.zip", wantBytes)
	var sleeps []time.Duration
	tg := newTestTelegram(t, srv, &sleeps)
	id, err := tg.SendDocument(context.Background(), zipPath, "Партия лидов")
	if err != nil {
		t.Fatalf("SendDocument: %v", err)
	}
	if id != 42 {
		t.Errorf("SendDocument вернул message_id %d, хочу 42", id)
	}
	if want := "/bot" + testToken + "/sendDocument"; gotPath != want {
		t.Errorf("путь запроса = %q, хочу %q", gotPath, want)
	}
	if gotChat != "12345" {
		t.Errorf("chat_id = %q, хочу 12345", gotChat)
	}
	if gotCaption != "Партия лидов" {
		t.Errorf("caption = %q, хочу %q", gotCaption, "Партия лидов")
	}
	if gotFilename != "leads-test.zip" {
		t.Errorf("имя файла = %q, хочу leads-test.zip", gotFilename)
	}
	if !bytes.Equal(gotFile, wantBytes) {
		t.Errorf("байты файла в multipart (%d) не совпали с zip (%d)", len(gotFile), len(wantBytes))
	}
}

// TestTelegramRetry429 — первый ответ 429 с retry_after, второй 200:
// ровно два запроса и одна пауза.
func TestTelegramRetry429(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		if n == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			io.WriteString(w, `{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":1}}`)
			return
		}
		io.WriteString(w, `{"ok":true,"result":{"message_id":42}}`)
	}))
	defer srv.Close()

	var sleeps []time.Duration
	tg := newTestTelegram(t, srv, &sleeps)
	id, err := tg.SendMessage(context.Background(), "текст")
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if id != 42 {
		t.Errorf("message_id = %d, хочу 42", id)
	}
	mu.Lock()
	got := requests
	mu.Unlock()
	if got != 2 {
		t.Errorf("запросов = %d, хочу 2", got)
	}
	if len(sleeps) != 1 {
		t.Fatalf("пауз = %d, хочу 1 (%v)", len(sleeps), sleeps)
	}
	if sleeps[0] != time.Second {
		t.Errorf("пауза = %v, хочу retry_after 1s", sleeps[0])
	}
}

// TestTelegramNoRetry400 — 400: одна попытка, ошибка содержит description
// и не содержит токен.
func TestTelegramNoRetry400(t *testing.T) {
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`)
	}))
	defer srv.Close()

	var sleeps []time.Duration
	tg := newTestTelegram(t, srv, &sleeps)
	_, err := tg.SendMessage(context.Background(), "текст")
	if err == nil {
		t.Fatal("SendMessage: ошибка не вернулась")
	}
	if !strings.Contains(err.Error(), "Bad Request: chat not found") {
		t.Errorf("ошибка без description: %v", err)
	}
	if strings.Contains(err.Error(), testToken) {
		t.Errorf("в ошибке утёк токен: %v", err)
	}
	mu.Lock()
	got := requests
	mu.Unlock()
	if got != 1 {
		t.Errorf("запросов = %d, хочу 1 (400 без повтора)", got)
	}
	if len(sleeps) != 0 {
		t.Errorf("пауз = %d, хочу 0 (400 без повтора)", len(sleeps))
	}
}

// writeTempFile — временный файл в t.TempDir() с заданными байтами.
func writeTempFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("writeTempFile: %v", err)
	}
	return path
}

// testZipBytes — минимальный настоящий zip в памяти.
func testZipBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("summary.json")
	if err != nil {
		t.Fatalf("zip.Create: %v", err)
	}
	if _, err := io.WriteString(w, `{"batch_id":"b1"}`); err != nil {
		t.Fatalf("zip.Write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip.Close: %v", err)
	}
	return buf.Bytes()
}

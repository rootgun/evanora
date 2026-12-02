package cardjson

import (
	"strings"
	"testing"
)

// Тестовые значения - бриф Ф3 Tasks 1+2 (синтетический JSON, без сети и
// эталонной БД).

const pageHTML = `{"reviews":{"general_rating":4.8,"general_review_count":59,` +
	`"general_review_count_with_stars":3},"address":"ул. Баумана, 44",` +
	`"phones":[{"value":"+7 (917) 234-93-13"}],` +
	`"urls":["https://vk.com/x","https://foo.ru"]}`

// TestReviewsBlock - блок reviews разбирается: рейтинг и число отзывов;
// третий захват (general_review_count_with_stars) есть в регэкспе v1 и
// игнорируется (бриф §Task 2, RECON §4).
func TestReviewsBlock(t *testing.T) {
	rating, reviews, ok := ReviewsBlock(pageHTML)
	if !ok {
		t.Fatal("ReviewsBlock: ok = false, ожидается true")
	}
	if rating != 4.8 {
		t.Errorf("ReviewsBlock: rating = %v, ожидается 4.8", rating)
	}
	if reviews != 59 {
		t.Errorf("ReviewsBlock: reviews = %d, ожидается 59", reviews)
	}
}

// TestReviewsBlockNegative - строки без блока: (0, 0, false) (бриф §Task 2).
func TestReviewsBlockNegative(t *testing.T) {
	rating, reviews, ok := ReviewsBlock(`{"foo":1}`)
	if ok || rating != 0 || reviews != 0 {
		t.Errorf("ReviewsBlock без блока = (%v, %d, %v), ожидается (0, 0, false)",
			rating, reviews, ok)
	}
}

// TestAddress - адрес извлекается по регэкспу v1 (бриф §Task 2, RECON §4).
func TestAddress(t *testing.T) {
	if got := Address(pageHTML); got != "ул. Баумана, 44" {
		t.Errorf("Address = %q, ожидается %q", got, "ул. Баумана, 44")
	}
	if got := Address(`{"foo":1}`); got != "" {
		t.Errorf("Address без блока = %q, ожидается пустая строка", got)
	}
}

// TestPhonesBlock - PhonesBlock даёт внутренности массива phones целиком:
// ok==true, блок содержит объект телефона (бриф §Task 2).
func TestPhonesBlock(t *testing.T) {
	block, ok := PhonesBlock(pageHTML)
	if !ok {
		t.Fatal("PhonesBlock: ok = false, ожидается true")
	}
	want := `{"value":"+7 (917) 234-93-13"}`
	if !strings.Contains(block, want) {
		t.Errorf("PhonesBlock = %q, не содержит %q", block, want)
	}
	if _, ok := PhonesBlock(`{"foo":1}`); ok {
		t.Error("PhonesBlock без блока: ok = true, ожидается false")
	}
}

// TestURLList - ссылки из массива urls в порядке документа (бриф §Task 2).
func TestURLList(t *testing.T) {
	want := []string{"https://vk.com/x", "https://foo.ru"}
	got := URLList(pageHTML)
	if len(got) != len(want) {
		t.Fatalf("URLList = %v (%d), ожидается %v (%d)", got, len(got), want, len(want))
	}
	for i, u := range want {
		if got[i] != u {
			t.Errorf("URLList[%d] = %q, ожидается %q", i, got[i], u)
		}
	}
	if got := URLList(`{"foo":1}`); got != nil {
		t.Errorf("URLList без блока = %v, ожидается nil", got)
	}
}

// TestPhoneObjects - PhoneObjects выделяет объекты \{[^{}]*\} из блока phones.
func TestPhoneObjects(t *testing.T) {
	block, _ := PhonesBlock(pageHTML)
	objs := PhoneObjects(block)
	if len(objs) != 1 {
		t.Fatalf("PhoneObjects = %d объектов, ожидается 1", len(objs))
	}
	if objs[0] != `{"value":"+7 (917) 234-93-13"}` {
		t.Errorf("PhoneObjects[0] = %q, ожидается %q", objs[0], `{"value":"+7 (917) 234-93-13"}`)
	}
	// Негатив: пустая строка → 0 объектов (бриф §Task 2).
	if got := PhoneObjects(""); len(got) != 0 {
		t.Errorf("PhoneObjects(\"\") = %v, ожидается 0 объектов", got)
	}
}

// TestRawCaptures - захваты сырые: JSON-эскейпы (\", \uXXXX) не разворачиваются
// (выбор v2, бриф §Task 2). Адрес с \uXXXX-эскейпами вернётся как есть,
// без декодирования в кириллицу.
func TestRawCaptures(t *testing.T) {
	page := `{"address":"\u041c\u0423\u041f"}`
	want := `\u041c\u0423\u041f`
	if got := Address(page); got != want {
		t.Errorf("Address = %q, ожидается сырой захват %q", got, want)
	}
}

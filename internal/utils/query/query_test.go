package query

import (
	"net/url"
	"testing"
)

func TestGetBoolValueFromQuery(t *testing.T) {
	t.Parallel()

	// 1. Ключ отсутствует -> false, nil
	if v, err := GetBoolValueFromQuery(url.Values{}, "pub"); err != nil || v {
		t.Fatalf("expected false, nil; got %v, %v", v, err)
	}

	// 2. Ключ без значения (?pub или ?pub=) -> true, nil
	if v, err := GetBoolValueFromQuery(url.Values{"pub": []string{}}, "pub"); err != nil || !v {
		t.Fatalf("expected true, nil for empty slice; got %v, %v", v, err)
	}
	if v, err := GetBoolValueFromQuery(url.Values{"pub": []string{""}}, "pub"); err != nil || !v {
		t.Fatalf("expected true, nil for empty string; got %v, %v", v, err)
	}

	// 3. Явные false ("0", "false")
	for _, raw := range []string{"0", "false"} {
		if v, err := GetBoolValueFromQuery(url.Values{"pub": []string{raw}}, "pub"); err != nil || v {
			t.Fatalf("expected false, nil for %q; got %v, %v", raw, v, err)
		}
	}

	// 4. Явные true ("1", "true")
	for _, raw := range []string{"1", "true"} {
		if v, err := GetBoolValueFromQuery(url.Values{"pub": []string{raw}}, "pub"); err != nil || !v {
			t.Fatalf("expected true, nil for %q; got %v, %v", raw, v, err)
		}
	}

	// 5. Некорректное значение -> ошибка
	if _, err := GetBoolValueFromQuery(url.Values{"pub": []string{"invalid"}}, "pub"); err == nil {
		t.Fatal("expected error for invalid bool value")
	}
}

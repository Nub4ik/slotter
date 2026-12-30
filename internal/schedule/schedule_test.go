package schedule

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		time string
		want error
	}{
		{"новый слот", "10:00", nil},
		{"тот же слот", "10:00", ErrExists},
		{"неверный час", "25:00", ErrBadTime},
		{"неверный час (текст)", "аа:00", ErrBadTime},
		{"ошибка в минутах (текст)", "10:бб", ErrBadTime},
		{"ошибка в минутах", "10:60", ErrBadTime},
		{"без двоеточия", "1000", ErrBadTime},
	}

	s, _ := New(&MemoryStorage{})

	for _, tt := range tests {
		err := s.Add(tt.time)
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: Add(%q) = %v, ждали %v", tt.name, tt.time, err, tt.want)
		}
	}
}

func TestAddKeepsOrder(t *testing.T) {
	s, _ := New(&MemoryStorage{})

	for _, tm := range []string{"12:00", "09:30", "10:15"} {
		s.Add(tm)
	}

	got := s.List()
	want := []string{"09:30", "10:15", "12:00"}

	for i := range want {
		if got[i].Time != want[i] {
			t.Fatalf("слот %d = %s, ждали %s", i, got[i].Time, want[i])
		}
	}
}

func TestMove(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	s.Add("10:00")
	s.Add("11:00")
	s.Book("10:00", "Анна")

	if _, err := s.Move("10:00", "12:00"); !errors.Is(err, ErrNotFound) {
		t.Errorf("перенос в несуществующий слот: %v", err)
	}

	client, err := s.Move("10:00", "11:00")

	if err != nil || client != "Анна" {
		t.Fatalf("перенос: %q, %v", client, err)
	}

	if free, _ := s.Free(); free != 1 {
		t.Errorf("свободно %d, ждали 1", free)
	}
}

func TestConcurrentAdd(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	var wg sync.WaitGroup

	for h := 0; h < 20; h++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Add(fmt.Sprintf("%02d:00", h))
		}()
	}

	wg.Wait()

	if _, total := s.Free(); total != 20 {
		t.Errorf("слотов %d, ждали 20", total)
	}
}

func TestFill(t *testing.T) {
	s, _ := New(&MemoryStorage{})
	s.Add("10:00")
	s.Book("10:00", "Анна")

	if _, err := s.Fill("12:00", "09:00", "30"); !errors.Is(err, ErrBadRange) {
		t.Errorf("начало должно быть раньше конца: %v", err)
	}

	if _, err := s.Fill("09:00", "12:00", "0"); !errors.Is(err, ErrBadStep) {
		t.Errorf("неверный шаг: %v", err)
	}

	added, err := s.Fill("09:00", "11:00", "30")
	if err != nil || added != 3 {
		t.Fatalf("добавлено %d, ошибка %v; ждали 3, nil", added, err)
	}

	result := s.List()
	expected := []string{"09:00", "09:30", "10:00", "10:30"}

	if len(result) != len(expected) {
		t.Fatalf("слотов %d, ждали %d", len(result), len(expected))
	}

	for i := range expected {
		if result[i].Time != expected[i] {
			t.Fatalf("слот %d = %s, ждали %s", i, result[i].Time, expected[i])
		}
	}

	if result[2].Client != "Анна" {
		t.Errorf("клиент в 10:00 = %q, ждали Анна", result[2].Client)
	}
}

package schedule

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
)

var (
	ErrBadTime  = errors.New("неверное время")
	ErrExists   = errors.New("слот уже есть")
	ErrNotFound = errors.New("слота нет")
	ErrNoClient = errors.New("никто не записан")
	ErrTaken    = errors.New("слот уже занят")
	ErrBadRange = errors.New("начало должно быть раньше конца")
	ErrBadStep  = errors.New("неверный шаг")
)

type TimeError struct {
	Time string
	Err  error
}

func (e *TimeError) Error() string {
	return e.Err.Error() + ": " + e.Time
}

func (e *TimeError) Unwrap() error {
	return e.Err
}

type Slot struct {
	Time   string `json:"time"`
	Client string `json:"client,omitempty"`
}

type Schedule struct {
	mu    sync.Mutex
	slots []Slot
	store Storage
}

func New(store Storage) (*Schedule, error) {
	slots, err := store.Load()

	if err != nil {
		return nil, err
	}

	return &Schedule{slots: slots, store: store}, nil
}

func minutes(t string) int {
	if len(t) != 5 || t[2] != ':' {
		return -1
	}

	for i, c := range t {
		if i != 2 && (c < '0' || c > '9') {
			return -1
		}
	}

	h, err := strconv.Atoi(t[:2])
	if err != nil {
		return -1
	}

	m, err := strconv.Atoi(t[3:])
	if err != nil {
		return -1
	}

	if h > 23 || m > 59 {
		return -1
	}

	return h*60 + m
}

func checkTime(t string) error {
	if minutes(t) == -1 {
		return &TimeError{Time: t, Err: ErrBadTime}
	}
	return nil
}

func (s *Schedule) search(t string) (int, bool) {
	return slices.BinarySearchFunc(s.slots, t, func(sl Slot, time string) int {
		return minutes(sl.Time) - minutes(time)
	})
}

func (s *Schedule) Add(t string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return err
	}

	pos, found := s.search(t)
	if found {
		return &TimeError{Time: t, Err: ErrExists}
	}

	s.slots = slices.Insert(s.slots, pos, Slot{Time: t})
	return s.store.Save(s.slots)
}

func (s *Schedule) Book(t, client string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return err
	}

	pos, found := s.search(t)
	if !found {
		return &TimeError{Time: t, Err: ErrNotFound}
	}

	if s.slots[pos].Client != "" {
		return &TimeError{Time: t, Err: ErrTaken}
	}

	s.slots[pos].Client = client
	return s.store.Save(s.slots)
}

func (s *Schedule) Cancel(t string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return "", err
	}

	pos, found := s.search(t)
	if !found {
		return "", &TimeError{Time: t, Err: ErrNotFound}
	}
	client := s.slots[pos].Client
	if client == "" {
		return "", &TimeError{Time: t, Err: ErrNoClient}
	}

	s.slots[pos].Client = ""
	return client, s.store.Save(s.slots)
}

func (s *Schedule) Move(from, to string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(from); err != nil {
		return "", err
	}
	if err := checkTime(to); err != nil {
		return "", err
	}

	indexSlotFrom, found := s.search(from)
	if !found {
		return "", &TimeError{Time: from, Err: ErrNotFound}
	}
	if s.slots[indexSlotFrom].Client == "" {
		return "", &TimeError{Time: from, Err: ErrNoClient}
	}

	indexSlotTo, found := s.search(to)
	if !found {
		return "", &TimeError{Time: to, Err: ErrNotFound}
	}
	if s.slots[indexSlotTo].Client != "" {
		return "", &TimeError{Time: to, Err: ErrTaken}
	}

	s.slots[indexSlotTo].Client = s.slots[indexSlotFrom].Client
	s.slots[indexSlotFrom].Client = ""
	return s.slots[indexSlotTo].Client, s.store.Save(s.slots)
}

func (s *Schedule) List() []Slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.slots)
}

func (s *Schedule) Free() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, sl := range s.slots {
		if sl.Client == "" {
			count++
		}
	}
	return count, len(s.slots)
}

func (s *Schedule) Next(t string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkTime(t); err != nil {
		return "", err
	}

	pos, _ := s.search(t)

	for _, sl := range s.slots[pos:] {
		if sl.Client == "" {
			return sl.Time, nil
		}
	}

	return "", &TimeError{Time: t, Err: ErrNotFound}
}

func (s *Schedule) Upcoming(now, within int) []Slot {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []Slot

	for _, slot := range s.slots {
		left := minutes(slot.Time) - now
		if slot.Client != "" && left > 0 && left <= within {
			result = append(result, slot)
		}
	}

	return result
}

func (s *Schedule) Fill(from, to, step string) (int, error) {
	if err := checkTime(from); err != nil {
		return 0, err
	}

	if err := checkTime(to); err != nil {
		return 0, err
	}

	if minutes(from) >= minutes(to) {
		return 0, &TimeError{Time: step, Err: ErrBadRange}
	}

	stepInt, err := strconv.Atoi(step)
	if err != nil || stepInt <= 0 {
		return 0, &TimeError{Time: step, Err: ErrBadStep}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	addCnt := 0
	for cur := minutes(from); cur < minutes(to); cur += stepInt {
		t := fmt.Sprintf("%02d:%02d", cur/60, cur%60)
		pos, found := s.search(t)
		if !found {
			s.slots = slices.Insert(s.slots, pos, Slot{Time: t})
			addCnt++
		}
	}

	if addCnt > 0 {
		if err := s.store.Save(s.slots); err != nil {
			return 0, err
		}
	}

	return addCnt, nil
}

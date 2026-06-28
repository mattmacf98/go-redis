package store

import (
	"fmt"
	"strconv"
	"time"
)

type StoreEntry struct {
	Value        string
	ExpireTimeMS int64
}
type Store struct {
	Data map[string]StoreEntry
}

func NewStore() *Store {
	return &Store{Data: make(map[string]StoreEntry)}
}

func (d *Store) Set(key string, value string, expireTimeMS int64) {
	if expireTimeMS > 0 {
		expireTimeMS = time.Now().UnixMilli() + expireTimeMS
	} else {
		expireTimeMS = -1
	}
	d.Data[key] = StoreEntry{Value: value, ExpireTimeMS: expireTimeMS}
}

func (d *Store) Get(key string) (*StoreEntry, error) {
	value, ok := d.Data[key]
	if !ok {
		return nil, fmt.Errorf("key not found")
	}

	if value.ExpireTimeMS > 0 && time.Now().UnixMilli() > value.ExpireTimeMS {
		delete(d.Data, key)
		return nil, nil
	}
	return &value, nil
}

func (d *Store) Delete(key string) int {
	if _, ok := d.Data[key]; !ok {
		return 0
	}
	delete(d.Data, key)
	return 1
}

func (d *Store) Incr(key string) (int, error) {
	return d.applyDelta(key, 1)
}

func (d *Store) Decr(key string) (int, error) {
	return d.applyDelta(key, -1)
}

func (d *Store) applyDelta(key string, delta int) (int, error) {
	entry, ok := d.Data[key]
	expired := ok && entry.ExpireTimeMS > 0 && time.Now().UnixMilli() > entry.ExpireTimeMS

	if !ok || expired {
		d.Data[key] = StoreEntry{Value: strconv.Itoa(delta), ExpireTimeMS: -1}
		return delta, nil
	}

	currentValue, err := strconv.Atoi(entry.Value)
	if err != nil {
		return 0, fmt.Errorf("value is not an integer or out of range")
	}
	newValue := currentValue + delta
	d.Data[key] = StoreEntry{Value: strconv.Itoa(newValue), ExpireTimeMS: entry.ExpireTimeMS}
	return newValue, nil
}

package store

import (
	"fmt"
	"sync"
	"time"
)

type StoreEntry struct {
	Value        string
	ExpireTimeMS int64
}
type Store struct {
	Data  map[string]StoreEntry
	Mutex sync.Mutex
}

func NewStore() *Store {
	return &Store{Data: make(map[string]StoreEntry), Mutex: sync.Mutex{}}
}

func (d *Store) Set(key string, value string, expireTimeMS int64) {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	if expireTimeMS > 0 {
		expireTimeMS = time.Now().UnixMilli() + expireTimeMS
	} else {
		expireTimeMS = -1
	}
	d.Data[key] = StoreEntry{Value: value, ExpireTimeMS: expireTimeMS}
}

func (d *Store) Get(key string) (*StoreEntry, error) {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()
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
	d.Mutex.Lock()
	defer d.Mutex.Unlock()
	if _, ok := d.Data[key]; !ok {
		return 0
	}
	delete(d.Data, key)
	return 1
}

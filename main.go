// How can I safely store key-value data persistently?
// For this question, this file created.

package main

import (
	"encoding/gob"
	"fmt"
	"os"
)

type KV struct {
	data map[string]string
	file *os.File
}

// NewKV opens the persistent file and loads data.
func NewKV(filename string) (*KV, error) {
	f, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	kv := &KV{data: make(map[string]string), file: f}
	if err := kv.load(); err != nil {
		return nil, err
	}
	return kv, nil
}

// Put sets a key and persists to disk.
func (kv *KV) Put(key, val string) error {
	kv.data[key] = val
	return kv.save()
}

// Get retrieves a key.
func (kv *KV) Get(key string) (string, bool) {
	v, ok := kv.data[key]
	return v, ok
}

func (kv *KV) save() error {
	if _, err := kv.file.Seek(0, 0); err != nil {
		return err
	}
	enc := gob.NewEncoder(kv.file)
	return enc.Encode(kv.data)
}

func (kv *KV) load() error {
	stat, _ := kv.file.Stat()
	if stat.Size() == 0 {
		return nil
	}
	dec := gob.NewDecoder(kv.file)
	return dec.Decode(&kv.data)
}

// main function
/* func main() {
	store, _ := NewKV("store.db")
	_ = store.Put("foo", "bar")
	val, _ := store.Get("foo")
	fmt.Println("foo =", val)
}
*/

func main() {
    store, _ := NewKV("store.db")

    val, ok := store.Get("foo")
    if ok {
        fmt.Println("Restored foo =", val)
    } else {
        fmt.Println("No data found! Inserting new foo=bar")
        _ = store.Put("foo", "bar")
    }
}

// This shows the true persistence mechanism in action.
/*
* 1. Run first time → No data found! Inserting new foo=bar
* 2. Run second time → Restored foo = bar
* 3. Delete store.db and run again → No data found! Inserting new foo=bar
*/

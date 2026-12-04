// Package store is a tiny in-memory item store shared by several Go routes.
//
// In production, `next build` compiles every route.go into ONE executable,
// so this package initializes once and its state is shared by all routes.
// In `next dev`, each route compiles on its own, so each route sees its own
// copy. Use a real database for anything you need to keep.
package store

import (
	"slices"
	"strconv"
	"sync"
	"time"
)

type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

var (
	mu     sync.RWMutex
	nextID = 1
	items  = map[string]Item{}
)

func Create(name string) Item {
	mu.Lock()
	defer mu.Unlock()
	item := Item{ID: strconv.Itoa(nextID), Name: name, CreatedAt: time.Now().UTC()}
	nextID++
	items[item.ID] = item
	return item
}

func Get(id string) (Item, bool) {
	mu.RLock()
	defer mu.RUnlock()
	item, ok := items[id]
	return item, ok
}

func List() []Item {
	mu.RLock()
	defer mu.RUnlock()
	list := make([]Item, 0, len(items))
	for _, item := range items {
		list = append(list, item)
	}
	slices.SortFunc(list, func(a, b Item) int {
		ai, _ := strconv.Atoi(a.ID)
		bi, _ := strconv.Atoi(b.ID)
		return ai - bi
	})
	return list
}

func Delete(id string) bool {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := items[id]; !ok {
		return false
	}
	delete(items, id)
	return true
}

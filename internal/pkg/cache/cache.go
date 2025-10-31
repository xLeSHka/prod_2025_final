package cache

import (
	"github.com/xLeSHka/prod_2025_final/internal/models"
	"gorm.io/gorm"
	"sync"
)

type Cache struct {
	date int
	mu   *sync.RWMutex
}

func New() *Cache {
	return &Cache{
		date: 0,
		mu:   &sync.RWMutex{},
	}
}
func (c *Cache) Get() (date int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	date = c.date
	return
}
func (c *Cache) Set(date int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.date = date
}
func (c *Cache) Restart(db *gorm.DB) error {
	var curDay models.Day
	result := db.Where(&models.Day{ID: 1}).Attrs(&models.Day{CurrentDate: 0}).FirstOrCreate(&curDay)
	if result.Error != nil {
		return result.Error
	}
	result = db.Updates(&models.Day{ID: 1, CurrentDate: 0})
	if result.Error != nil {
		return result.Error
	}

	c.Set(0)
	return nil
}
func InitCache(cache *Cache, db *gorm.DB) (*Cache, error) {
	var curDay models.Day
	result := db.Where(&models.Day{ID: 1}).Attrs(&models.Day{CurrentDate: 0}).FirstOrCreate(&curDay)
	if result.Error != nil {
		return nil, result.Error
	}
	cache.Set(curDay.CurrentDate)
	return cache, nil
}

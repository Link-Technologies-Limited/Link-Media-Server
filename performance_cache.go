package main

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type DirectoryCacheEntry struct {
	Items    []FileInfo
	DirMod   time.Time
	CachedAt time.Time
}

type DirectoryCache struct {
	mu      sync.RWMutex
	entries map[string]DirectoryCacheEntry
	ttl     time.Duration
}

type MetadataCacheEntry struct {
	Size     int64
	ModTime  time.Time
	Metadata *Metadata
}

type MetadataCache struct {
	mu         sync.RWMutex
	entries    map[string]MetadataCacheEntry
	maxEntries int
	order      []string
}

var directoryCache = &DirectoryCache{
	entries: make(map[string]DirectoryCacheEntry),
	ttl:     30 * time.Second,
}

var metadataCache = &MetadataCache{
	entries:    make(map[string]MetadataCacheEntry),
	order:      []string{},
	maxEntries: 20000,
}

func initCachesFromConfig(config *Config) {
	if config == nil {
		return
	}
	if config.ListCacheTTLSeconds > 0 {
		directoryCache.ttl = time.Duration(config.ListCacheTTLSeconds) * time.Second
	}
	if config.MetadataCacheMaxEntries > 0 {
		metadataCache.maxEntries = config.MetadataCacheMaxEntries
	}
}

func (dc *DirectoryCache) Get(key string, dirMod time.Time) ([]FileInfo, bool) {
	dc.mu.RLock()
	entry, ok := dc.entries[key]
	dc.mu.RUnlock()
	if !ok {
		return nil, false
	}

	if dc.ttl > 0 && time.Since(entry.CachedAt) > dc.ttl {
		return nil, false
	}

	if !entry.DirMod.IsZero() && entry.DirMod != dirMod {
		return nil, false
	}

	return cloneFileInfos(entry.Items), true
}

func (dc *DirectoryCache) Set(key string, dirMod time.Time, items []FileInfo) {
	dc.mu.Lock()
	dc.entries[key] = DirectoryCacheEntry{
		Items:    cloneFileInfos(items),
		DirMod:   dirMod,
		CachedAt: time.Now(),
	}
	dc.mu.Unlock()
}

func (dc *DirectoryCache) Clear() {
	dc.mu.Lock()
	dc.entries = make(map[string]DirectoryCacheEntry)
	dc.mu.Unlock()
}

func (mc *MetadataCache) Get(path string, size int64, mod time.Time) (*Metadata, bool) {
	mc.mu.RLock()
	entry, ok := mc.entries[path]
	mc.mu.RUnlock()
	if !ok {
		return nil, false
	}

	if entry.Size != size || !entry.ModTime.Equal(mod) {
		return nil, false
	}

	return copyMetadata(entry.Metadata), true
}

func (mc *MetadataCache) Set(path string, size int64, mod time.Time, metadata *Metadata) {
	mc.mu.Lock()
	if _, exists := mc.entries[path]; !exists {
		mc.order = append(mc.order, path)
	}
	mc.entries[path] = MetadataCacheEntry{
		Size:     size,
		ModTime:  mod,
		Metadata: copyMetadata(metadata),
	}
	mc.enforceLimit()
	mc.mu.Unlock()
}

func (mc *MetadataCache) Clear() {
	mc.mu.Lock()
	mc.entries = make(map[string]MetadataCacheEntry)
	mc.order = []string{}
	mc.mu.Unlock()
}

func (mc *MetadataCache) InvalidatePath(path string) {
	mc.mu.Lock()
	delete(mc.entries, path)
	mc.mu.Unlock()
}

func (mc *MetadataCache) InvalidatePrefix(prefix string) {
	clean := filepath.Clean(prefix)
	mc.mu.Lock()
	for key := range mc.entries {
		if key == clean || strings.HasPrefix(key, clean+string(filepath.Separator)) {
			delete(mc.entries, key)
		}
	}
	mc.mu.Unlock()
}

func (mc *MetadataCache) enforceLimit() {
	if mc.maxEntries <= 0 || len(mc.entries) <= mc.maxEntries {
		return
	}

	over := len(mc.entries) - mc.maxEntries
	if over <= 0 {
		return
	}

	if over > len(mc.order) {
		over = len(mc.order)
	}

	for i := 0; i < over; i++ {
		key := mc.order[i]
		delete(mc.entries, key)
	}
	mc.order = mc.order[over:]
}

func cacheKey(location, relativePath string) string {
	if relativePath == "" {
		return location + ":/"
	}
	return location + ":" + normalizeRelativePath(relativePath)
}

func cloneFileInfos(items []FileInfo) []FileInfo {
	clone := make([]FileInfo, len(items))
	for i := range items {
		clone[i] = items[i]
		if items[i].Metadata != nil {
			clone[i].Metadata = copyMetadata(items[i].Metadata)
		}
	}
	return clone
}

func invalidateCaches() {
	directoryCache.Clear()
	metadataCache.Clear()
}

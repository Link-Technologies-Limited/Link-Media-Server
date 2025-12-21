package main

import (
	"encoding/json"
	"log"
	"os"
	"path"
	"strings"
	"sync"
)

const metadataStoreFile = "metadata_overrides.json"

type MetadataOverride struct {
	Metadata Metadata `json:"metadata"`
	Fields   []string `json:"fields"`
}

type MetadataStore struct {
	filePath string
	mu       sync.RWMutex
	data     map[string]map[string]*MetadataOverride
}

var metadataStore = newMetadataStore(metadataStoreFile)

func newMetadataStore(filePath string) *MetadataStore {
	store := &MetadataStore{
		filePath: filePath,
		data:     make(map[string]map[string]*MetadataOverride),
	}

	if err := store.load(); err != nil && !os.IsNotExist(err) {
		log.Printf("failed to load metadata overrides: %v", err)
	}

	return store
}

func (s *MetadataStore) load() error {
	bytes, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}

	if len(bytes) == 0 {
		return nil
	}

	return json.Unmarshal(bytes, &s.data)
}

func (s *MetadataStore) save() error {
	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, bytes, 0644)
}

func (s *MetadataStore) ensureLocation(location string) map[string]*MetadataOverride {
	if _, ok := s.data[location]; !ok {
		s.data[location] = make(map[string]*MetadataOverride)
	}
	return s.data[location]
}

func (s *MetadataStore) Get(location, relPath string) *MetadataOverride {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if loc, ok := s.data[location]; ok {
		if meta, ok := loc[relPath]; ok {
			return cloneMetadataOverride(meta)
		}
	}

	return nil
}

func (s *MetadataStore) Set(location, relPath string, override *MetadataOverride) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	loc := s.ensureLocation(location)

	if override == nil {
		delete(loc, relPath)
	} else {
		loc[relPath] = cloneMetadataOverride(override)
	}

	return s.save()
}

func (s *MetadataStore) Delete(location string, targets []string) error {
	if len(targets) == 0 {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	loc := s.data[location]
	if loc == nil {
		return nil
	}

	for _, target := range targets {
		removeMetadataForPrefix(loc, target)
	}

	return s.save()
}

func (s *MetadataStore) Move(location, from, to string) error {
	return s.repath(location, from, to, false)
}

func (s *MetadataStore) Copy(location, from, to string) error {
	return s.repath(location, from, to, true)
}

func (s *MetadataStore) repath(location, from, to string, copyOnly bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	loc := s.data[location]
	if loc == nil {
		return nil
	}

	matches := collectMatchingPaths(loc, from)
	if len(matches) == 0 {
		return nil
	}

	for _, original := range matches {
		meta := loc[original]
		if meta == nil {
			continue
		}

		suffix := strings.TrimPrefix(original, from)
		suffix = strings.TrimPrefix(suffix, "/")

		var target string
		if to == "" {
			target = suffix
		} else if suffix == "" {
			target = to
		} else {
			target = path.Join(to, suffix)
		}

		if copyOnly {
			loc[target] = cloneMetadataOverride(meta)
		} else {
			loc[target] = meta
			if target != original {
				delete(loc, original)
			}
		}
	}

	return s.save()
}

func cloneMetadataOverride(src *MetadataOverride) *MetadataOverride {
	if src == nil {
		return nil
	}

	fields := make([]string, len(src.Fields))
	copy(fields, src.Fields)

	clone := *copyMetadata(&src.Metadata)
	return &MetadataOverride{Metadata: clone, Fields: fields}
}

func removeMetadataForPrefix(data map[string]*MetadataOverride, prefix string) {
	if prefix == "" {
		for key := range data {
			delete(data, key)
		}
		return
	}

	cleanPrefix := strings.TrimSuffix(prefix, "/")
	prefixWithSlash := cleanPrefix + "/"

	for key := range data {
		if key == cleanPrefix || strings.HasPrefix(key, prefixWithSlash) {
			delete(data, key)
		}
	}
}

func collectMatchingPaths(data map[string]*MetadataOverride, prefix string) []string {
	if prefix == "" {
		paths := make([]string, 0, len(data))
		for key := range data {
			paths = append(paths, key)
		}
		return paths
	}

	cleanPrefix := strings.TrimSuffix(prefix, "/")
	prefixWithSlash := cleanPrefix + "/"
	var matches []string

	for key := range data {
		if key == cleanPrefix || strings.HasPrefix(key, prefixWithSlash) {
			matches = append(matches, key)
		}
	}

	return matches
}

func mergeMetadata(base *Metadata, override *MetadataOverride) *Metadata {
	if base == nil && override == nil {
		return nil
	}

	result := copyMetadata(base)
	if result == nil {
		result = &Metadata{}
	}

	if override == nil {
		return result
	}

	fieldSet := make(map[string]struct{})
	for _, field := range override.Fields {
		fieldSet[strings.ToLower(field)] = struct{}{}
	}

	for field := range fieldSet {
		switch field {
		case "title":
			result.Title = override.Metadata.Title
		case "artist":
			result.Artist = override.Metadata.Artist
		case "album":
			result.Album = override.Metadata.Album
		case "genre":
			result.Genre = override.Metadata.Genre
		case "year":
			result.Year = override.Metadata.Year
		case "camera":
			result.Camera = override.Metadata.Camera
		case "datetaken":
			result.DateTaken = override.Metadata.DateTaken
		case "exposure":
			result.Exposure = override.Metadata.Exposure
		case "focallength":
			result.FocalLength = override.Metadata.FocalLength
		case "iso":
			result.ISO = override.Metadata.ISO
		}
	}

	return result
}

func copyMetadata(src *Metadata) *Metadata {
	if src == nil {
		return nil
	}
	clone := *src
	return &clone
}

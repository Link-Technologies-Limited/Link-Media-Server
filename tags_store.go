package main

import (
	"encoding/json"
	"os"
	"sync"
)

type FileTags struct {
	Location string   `json:"location"`
	Path     string   `json:"path"`
	Tags     []string `json:"tags"`
}

type TagsStore struct {
	mu   sync.RWMutex
	data map[string]FileTags // key: "location:path"
	file string
}

var tagsStore *TagsStore

func initTagsStore() error {
	tagsStore = &TagsStore{
		data: make(map[string]FileTags),
		file: "tags.json",
	}
	return tagsStore.load()
}

func (ts *TagsStore) load() error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	data, err := os.ReadFile(ts.file)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var tags []FileTags
	if err := json.Unmarshal(data, &tags); err != nil {
		return err
	}

	for _, ft := range tags {
		key := ft.Location + ":" + ft.Path
		ts.data[key] = ft
	}

	return nil
}

func (ts *TagsStore) save() error {
	tags := make([]FileTags, 0, len(ts.data))
	for _, ft := range ts.data {
		tags = append(tags, ft)
	}

	data, err := json.MarshalIndent(tags, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(ts.file, data, 0600)
}

func (ts *TagsStore) AddTags(location, path string, tags []string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	key := location + ":" + path
	ft, exists := ts.data[key]
	if !exists {
		ft = FileTags{
			Location: location,
			Path:     path,
			Tags:     []string{},
		}
	}

	// Add unique tags
	for _, tag := range tags {
		found := false
		for _, existing := range ft.Tags {
			if existing == tag {
				found = true
				break
			}
		}
		if !found {
			ft.Tags = append(ft.Tags, tag)
		}
	}

	ts.data[key] = ft
	return ts.save()
}

func (ts *TagsStore) GetTags(location, path string) []string {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	key := location + ":" + path
	if ft, exists := ts.data[key]; exists {
		return ft.Tags
	}
	return []string{}
}

func (ts *TagsStore) RemoveTags(location, path string, tags []string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	key := location + ":" + path
	ft, exists := ts.data[key]
	if !exists {
		return nil
	}

	// Remove tags
	newTags := []string{}
	for _, existing := range ft.Tags {
		remove := false
		for _, tag := range tags {
			if existing == tag {
				remove = true
				break
			}
		}
		if !remove {
			newTags = append(newTags, existing)
		}
	}

	ft.Tags = newTags
	ts.data[key] = ft
	return ts.save()
}

func (ts *TagsStore) SearchByTag(tag string) []FileTags {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	results := []FileTags{}
	for _, ft := range ts.data {
		for _, t := range ft.Tags {
			if t == tag {
				results = append(results, ft)
				break
			}
		}
	}
	return results
}

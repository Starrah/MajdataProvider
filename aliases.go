package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
)

type musicAliasEntry struct {
	Artist  string
	Aliases []string
}

type musicAliasIndex map[string][]musicAliasEntry

func loadMusicAliases(path string) (musicAliasIndex, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		log.Printf("未找到曲目别名数据库文件：%s。将不会为曲目添加别名。", path)
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	index, err := parseMusicAliases(data)
	if err != nil {
		return nil, err
	}
	log.Printf("aliases file=%s status=loaded titles=%d", path, len(index))
	return index, nil
}

func parseMusicAliases(data []byte) (musicAliasIndex, error) {
	var document struct {
		MusicData []struct {
			Name    string   `json:"name"`
			Artist  string   `json:"artist"`
			Aliases []string `json:"aliases"`
		} `json:"musicData"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	index := make(musicAliasIndex, len(document.MusicData))
	for _, music := range document.MusicData {
		index[music.Name] = append(index[music.Name], musicAliasEntry{
			Artist:  music.Artist,
			Aliases: music.Aliases,
		})
	}
	return index, nil
}

func (index musicAliasIndex) lookup(title, artist string) []string {
	entries := index[title]
	if len(entries) == 0 && strings.HasPrefix(title, "[") {
		if end := strings.Index(title, "]"); end >= 0 {
			entries = index[title[end+1:]]
		}
	}
	if len(entries) == 1 {
		return append([]string{}, entries[0].Aliases...)
	}
	for _, entry := range entries {
		if entry.Artist == artist {
			return append([]string{}, entry.Aliases...)
		}
	}
	return []string{}
}

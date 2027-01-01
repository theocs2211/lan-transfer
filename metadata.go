package main

type FileMetadata struct {
	Name         string `json:"name"`
	FileSize     uint64 `json:"fileSize"`
	RelativePath string `json:"relativePath"`
}

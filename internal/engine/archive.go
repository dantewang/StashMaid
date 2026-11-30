package engine

import (
	"bufio"
	"encoding/binary"
	"os"
	"path/filepath"
	"stashmaid/internal/model"
	"strings"
)

// ArchiveFilePath returns the archive file path for either yt-dlp (.txt)
// or gallery-dl (.sqlite) under archiveDir.
func ArchiveFilePath(archiveDir, scope string, engine model.EngineKind, sourceKey string) string {
	if archiveDir == "" {
		archiveDir = ".archives"
	}
	ext := ".txt"
	prefix := "yt_"
	if engine == model.EngineGalleryDL {
		ext = ".sqlite"
		prefix = "gdl_"
	}
	if scope == "global" || sourceKey == "" {
		return filepath.Join(archiveDir, prefix+"global"+ext)
	}
	return filepath.Join(archiveDir, prefix+sourceKey+ext)
}

// CountArchive returns the number of recorded IDs in a yt-dlp text archive
// or a gallery-dl SQLite archive (pure Go, no CGO required).
func CountArchive(path string, engine model.EngineKind) int {
	if path == "" {
		return 0
	}
	if engine == model.EngineGalleryDL {
		return countSQLiteArchive(path)
	}
	return countTextArchive(path)
}

func countTextArchive(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	count := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			count++
		}
	}
	return count
}

// countSQLiteArchive reads SQLite B-tree page headers directly in pure Go.
// gallery-dl creates a single `archive (entry TEXT PRIMARY KEY) WITHOUT ROWID`
// table (or rowid fallback), whose pages occupy pages 2..N.
func countSQLiteArchive(path string) int {
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 100 {
		return 0
	}
	if string(data[:16]) != "SQLite format 3\x00" {
		return 0
	}
	pageSize := int(binary.BigEndian.Uint16(data[16:18]))
	if pageSize == 1 {
		pageSize = 65536
	}
	if pageSize < 512 || len(data) < pageSize*2 {
		return 0
	}

	indexCount := 0
	tableLeafCount := 0
	for off := pageSize; off+8 <= len(data); off += pageSize {
		pageType := data[off]
		cells := int(binary.BigEndian.Uint16(data[off+3 : off+5]))
		switch pageType {
		case 0x02, 0x0a:
			// Index B-tree (WITHOUT ROWID): both interior (0x02) and leaf (0x0a) hold rows.
			indexCount += cells
		case 0x0d:
			// Rowid table B-tree leaf page fallback.
			tableLeafCount += cells
		}
	}
	if indexCount > 0 {
		return indexCount
	}
	return tableLeafCount
}

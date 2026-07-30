// Package scanner provides functionality to scan macOS Messages.app attachments
// from the filesystem and cross-reference them with conversation metadata from chat.db.
package scanner

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Attachment represents a media file found in ~/Library/Messages/Attachments
// with optional conversation metadata from chat.db.
type Attachment struct {
	// Filesystem info
	Path     string    // Full path to the attachment file
	Filename string    // Just the filename (e.g. "IMG1234.jpg")
	Size     int64     // File size in bytes
	ModTime  time.Time // File modification time

	// Conversation metadata (from chat.db, may be empty if not found)
	ChatIdentifier string    // Contact phone/email or group ID (e.g. "+15551234567")
	MessageDate    time.Time // When the message containing this attachment was sent
	ExistsOnDisk   bool      // Whether the file actually exists at Path
}

// ScanResult holds the outcome of a full scan operation.
type ScanResult struct {
	Attachments []Attachment
	TotalSize   int64  // Sum of all attachment sizes on disk
	TotalCount  int    // Number of attachments found on disk
	DBCount     int    // Number of attachment records in chat.db
	Error       error  // Non-fatal error encountered during scan (e.g. DB inaccessible)
}

// mediaExtensions defines the file extensions we consider as media attachments.
// Based on the dzogrim script's fileFormats list, filtered to images/videos/audio.
var mediaExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".heic": true,
	".gif":  true,
	".mov":  true,
	".m4v":  true,
	".mp4":  true,
	".3gp":  true,
	".m4a":  true,
	".mp3":  true,
	".amr":  true,
	".caf":  true,
	".m4r":  true,
}

// DefaultAttachmentsDir returns the default path to Messages attachments.
func DefaultAttachmentsDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Messages", "Attachments")
}

// DefaultChatDBPath returns the default path to the Messages chat.db.
func DefaultChatDBPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Messages", "chat.db")
}

// Scanner performs the attachment scanning and DB cross-referencing.
type Scanner struct {
	attachmentsDir string
	chatDBPath     string
}

// New creates a new Scanner with the given paths.
// If either path is empty, the default macOS paths are used.
func New(attachmentsDir, chatDBPath string) *Scanner {
	if attachmentsDir == "" {
		attachmentsDir = DefaultAttachmentsDir()
	}
	if chatDBPath == "" {
		chatDBPath = DefaultChatDBPath()
	}
	return &Scanner{
		attachmentsDir: attachmentsDir,
		chatDBPath:     chatDBPath,
	}
}

// Scan performs the full scan: walks the attachments directory for media files,
// then queries chat.db to enrich them with conversation metadata.
func (s *Scanner) Scan() (*ScanResult, error) {
	result := &ScanResult{}

	// Step 1: Walk the filesystem to find media attachments
	diskFiles, err := s.scanFilesystem()
	if err != nil {
		return nil, fmt.Errorf("scanning attachments directory: %w", err)
	}

	// Step 2: Query chat.db for attachment metadata
	dbRecords, dbErr := s.queryDatabase()
	if dbErr != nil {
		// DB errors are non-fatal — we still have filesystem results
		result.Error = fmt.Errorf("querying chat.db: %w", dbErr)
	}

	// Step 3: Cross-reference filesystem files with DB records.
	// Build a lookup map from attachment filename path -> DB record.
	// The DB stores paths like "~/Library/Messages/Attachments/0e/14/UUID/file.jpg"
	dbByPath := make(map[string]dbAttachmentRecord, len(dbRecords))
	for _, rec := range dbRecords {
		// Normalize the DB path: replace ~ with actual home dir
		normalizedPath := expandTilde(rec.FilePath)
		dbByPath[normalizedPath] = rec
	}

	result.DBCount = len(dbRecords)

	// For each file found on disk, try to find its DB metadata
	for _, diskFile := range diskFiles {
		att := Attachment{
			Path:        diskFile.path,
			Filename:    filepath.Base(diskFile.path),
			Size:        diskFile.size,
			ModTime:     diskFile.modTime,
			ExistsOnDisk: true,
		}

		// Try to match by full path
		if rec, ok := dbByPath[diskFile.path]; ok {
			att.ChatIdentifier = rec.ChatIdentifier
			att.MessageDate = rec.MessageDate
			// Mark this DB record as matched so we don't duplicate it
			delete(dbByPath, diskFile.path)
		}

		result.Attachments = append(result.Attachments, att)
		result.TotalSize += diskFile.size
		result.TotalCount++
	}

	// Remaining DB records are attachments referenced in chat.db but missing on disk
	// (previously deleted, not downloaded, or iCloud-only)
	for path, rec := range dbByPath {
		// Only include media-type attachments that would match our extensions filter
		ext := strings.ToLower(filepath.Ext(path))
		if !mediaExtensions[ext] {
			continue
		}

		att := Attachment{
			Path:           path,
			Filename:       filepath.Base(path),
			Size:           0, // Not on disk
			ChatIdentifier: rec.ChatIdentifier,
			MessageDate:    rec.MessageDate,
			ExistsOnDisk:   false,
		}
		result.Attachments = append(result.Attachments, att)
	}

	return result, nil
}

// diskFile represents a file found during filesystem walk.
type diskFile struct {
	path    string
	size    int64
	modTime time.Time
}

// scanFilesystem walks the attachments directory and collects media files.
func (s *Scanner) scanFilesystem() ([]diskFile, error) {
	var files []diskFile

	// Check if the directory exists
	info, err := os.Stat(s.attachmentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("attachments directory does not exist: %s", s.attachmentsDir)
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", s.attachmentsDir)
	}

	err = filepath.WalkDir(s.attachmentsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			// Skip files/dirs we can't access
			return nil
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Check if the file extension matches our media filter
		ext := strings.ToLower(filepath.Ext(path))
		if !mediaExtensions[ext] {
			return nil
		}

		// Get file info for size and mod time
		fi, err := d.Info()
		if err != nil {
			return nil
		}

		files = append(files, diskFile{
			path:    path,
			size:    fi.Size(),
			modTime: fi.ModTime(),
		})

		return nil
	})

	return files, err
}

// dbAttachmentRecord holds a row from the chat.db query.
type dbAttachmentRecord struct {
	FilePath       string
	ChatIdentifier string
	MessageDate    time.Time
}

// queryDatabase opens chat.db (read-only) and queries for attachment metadata.
// Uses the same JOIN pattern as the rmtbb reference script:
//   message -> chat_message_join -> chat (for contact)
//   message -> message_attachment_join -> attachment (for file path)
//
// Apple stores message.date as nanoseconds since 2001-01-01 (Cocoa epoch).
func (s *Scanner) queryDatabase() ([]dbAttachmentRecord, error) {
	// Open in read-only mode with immutable flag to avoid WAL locking issues
	dsn := fmt.Sprintf("file:%s?mode=ro&immutable=1", s.chatDBPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening chat.db: %w", err)
	}
	defer db.Close()

	// Test the connection — may fail if Full Disk Access is not granted
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("accessing chat.db (Full Disk Access may be required): %w", err)
	}

	// Query joining message -> chat (via chat_message_join) and
	// message -> attachment (via message_attachment_join).
	// Apple's Cocoa epoch is 2001-01-01 00:00:00 UTC = Unix 978307200.
	// message.date is in nanoseconds since Cocoa epoch.
	const query = `
		SELECT
			attachment.filename,
			chat.chat_identifier,
			message.date
		FROM
			message
		JOIN
			chat_message_join ON message.ROWID = chat_message_join.message_id
		JOIN
			chat ON chat_message_join.chat_id = chat.ROWID
		JOIN
			message_attachment_join ON message.ROWID = message_attachment_join.message_id
		JOIN
			attachment ON message_attachment_join.attachment_id = attachment.ROWID
		WHERE
			attachment.filename IS NOT NULL
			AND attachment.filename != ''
		ORDER BY
			chat.chat_identifier, message.date
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("querying attachments: %w", err)
	}
	defer rows.Close()

	// Cocoa epoch offset: seconds between Unix epoch (1970-01-01) and Cocoa epoch (2001-01-01)
	const cocoaEpochOffset int64 = 978307200

	var records []dbAttachmentRecord
	for rows.Next() {
		var (
			filename       sql.NullString
			chatIdentifier sql.NullString
			dateNano       sql.NullInt64
		)

		if err := rows.Scan(&filename, &chatIdentifier, &dateNano); err != nil {
			continue // Skip malformed rows
		}

		if !filename.Valid || filename.String == "" {
			continue
		}

		rec := dbAttachmentRecord{
			FilePath:       filename.String,
			ChatIdentifier: chatIdentifier.String,
		}

		// Convert Apple's nanosecond Cocoa timestamp to Go time
		if dateNano.Valid && dateNano.Int64 > 0 {
			unixSeconds := (dateNano.Int64 / 1_000_000_000) + cocoaEpochOffset
			rec.MessageDate = time.Unix(unixSeconds, 0)
		}

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating results: %w", err)
	}

	return records, nil
}

// expandTilde replaces a leading "~/" with the user's home directory.
func expandTilde(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}

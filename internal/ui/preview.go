package ui

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type FileType int

const (
	FileTypeUnknown FileType = iota
	FileTypeText
	FileTypeBinary
	FileTypeImage
)

func (ft FileType) String() string {
	switch ft { //nolint:exhaustive
	case FileTypeText:
		return "Text"
	case FileTypeBinary:
		return "Binary"
	case FileTypeImage:
		return "Image"
	default:
		return "Unknown"
	}
}

type PreviewInfo struct {
	Path     string
	Size     int64
	ModTime  time.Time
	FileType FileType
	MimeType string
	Content  string
}

type extInfo struct {
	fileType FileType
	friendly string
}

var knownExtensions = map[string]extInfo{
	".ts":      {FileTypeText, "TypeScript"},
	".tsx":     {FileTypeText, "TSX"},
	".jsx":     {FileTypeText, "JSX"},
	".rs":      {FileTypeText, "Rust source"},
	".ex":      {FileTypeText, "Elixir source"},
	".exs":     {FileTypeText, "Elixir script"},
	".nix":     {FileTypeText, "Nix expression"},
	".tf":      {FileTypeText, "Terraform"},
	".vue":     {FileTypeText, "Vue component"},
	".svelte":  {FileTypeText, "Svelte component"},
	".zig":     {FileTypeText, "Zig source"},
	".v":       {FileTypeText, "V source"},
	".nim":     {FileTypeText, "Nim source"},
	".cr":      {FileTypeText, "Crystal source"},
	".gleam":   {FileTypeText, "Gleam source"},
	".purs":    {FileTypeText, "PureScript"},
	".dhall":   {FileTypeText, "Dhall"},
	".hcl":     {FileTypeText, "HCL"},
	".prisma":  {FileTypeText, "Prisma schema"},
	".graphql": {FileTypeText, "GraphQL"},
	".gql":     {FileTypeText, "GraphQL"},
	".proto":   {FileTypeText, "Protocol Buffers"},
	".thrift":  {FileTypeText, "Thrift"},
	".astro":   {FileTypeText, "Astro component"},
	".mdx":     {FileTypeText, "MDX"},
	".ipynb":   {FileTypeText, "Jupyter notebook"},
	".lock":    {FileTypeText, "Lock file"},
	".sum":     {FileTypeText, "Checksum file"},
	".mod":     {FileTypeText, "Go module"},
	".work":    {FileTypeText, "Go workspace"},
	".heic":    {FileTypeImage, "HEIC image"},
	".heif":    {FileTypeImage, "HEIF image"},
	".avif":    {FileTypeImage, "AVIF image"},
	".jxl":     {FileTypeImage, "JPEG XL image"},
	".raw":     {FileTypeImage, "RAW image"},
	".psd":     {FileTypeImage, "Photoshop document"},
	".ai":      {FileTypeImage, "Illustrator document"},
	".eps":     {FileTypeImage, "EPS image"},
	".wasm":    {FileTypeBinary, "WebAssembly"},
	".pyc":     {FileTypeBinary, "Python bytecode"},
	".pyo":     {FileTypeBinary, "Python bytecode"},
	".class":   {FileTypeBinary, "Java class"},
	".o":       {FileTypeBinary, "Object file"},
	".obj":     {FileTypeBinary, "Object file"},
	".a":       {FileTypeBinary, "Static library"},
	".so":      {FileTypeBinary, "Shared object"},
	".dylib":   {FileTypeBinary, "macOS library"},
	".dll":     {FileTypeBinary, "Windows library"},
	".exe":     {FileTypeBinary, "Windows executable"},
	".dmg":     {FileTypeBinary, "macOS disk image"},
	".deb":     {FileTypeBinary, "Debian package"},
	".rpm":     {FileTypeBinary, "RPM package"},
	".apk":     {FileTypeBinary, "Android package"},
	".ipa":     {FileTypeBinary, "iOS app"},
	".sqlite":  {FileTypeBinary, "SQLite database"},
	".db":      {FileTypeBinary, "Database"},
}

var friendlyNames = map[string]string{
	".md":       "Markdown",
	".markdown": "Markdown",
	".go":       "Go source",
	".py":       "Python source",
	".js":       "JavaScript",
	".json":     "JSON",
	".yaml":     "YAML",
	".yml":      "YAML",
	".toml":     "TOML",
	".java":     "Java source",
	".rb":       "Ruby source",
	".php":      "PHP source",
	".swift":    "Swift source",
	".kt":       "Kotlin source",
	".scala":    "Scala source",
	".cs":       "C# source",
	".erl":      "Erlang source",
	".hs":       "Haskell source",
	".clj":      "Clojure source",
	".sql":      "SQL",
}

var knownTextMimeTypes = map[string]bool{
	"application/json":                  true,
	"application/xml":                   true,
	"application/javascript":            true,
	"application/x-javascript":          true,
	"application/ecmascript":            true,
	"application/x-sh":                  true,
	"application/x-csh":                 true,
	"application/x-perl":                true,
	"application/x-python":              true,
	"application/x-ruby":                true,
	"application/x-php":                 true,
	"application/x-httpd-php":           true,
	"application/x-latex":               true,
	"application/x-tex":                 true,
	"application/rtf":                   true,
	"application/xhtml+xml":             true,
	"application/atom+xml":              true,
	"application/rss+xml":               true,
	"application/soap+xml":              true,
	"application/mathml+xml":            true,
	"application/x-yaml":                true,
	"application/toml":                  true,
	"application/x-ndjson":              true,
	"application/ld+json":               true,
	"application/graphql":               true,
	"application/sql":                   true,
	"application/x-sql":                 true,
	"application/typescript":            true,
	"application/x-typescript":          true,
	"application/x-www-form-urlencoded": true,
}

var knownImageMimeTypes = map[string]bool{
	"image/jpeg":               true,
	"image/png":                true,
	"image/gif":                true,
	"image/webp":               true,
	"image/svg+xml":            true,
	"image/bmp":                true,
	"image/tiff":               true,
	"image/x-icon":             true,
	"image/vnd.microsoft.icon": true,
	"image/heic":               true,
	"image/heif":               true,
	"image/avif":               true,
	"image/apng":               true,
	"image/jxl":                true,
}

var specialFilenames = map[string]string{
	"dockerfile":    "Dockerfile",
	"makefile":      "Makefile",
	"gemfile":       "Gemfile",
	"rakefile":      "Rakefile",
	"vagrantfile":   "Vagrantfile",
	"procfile":      "Procfile",
	"brewfile":      "Brewfile",
	"justfile":      "Justfile",
	"taskfile":      "Taskfile",
	".gitignore":    "Git ignore",
	".dockerignore": "Docker ignore",
	".editorconfig": "EditorConfig",
	".prettierrc":   "Prettier config",
	".eslintrc":     "ESLint config",
	".babelrc":      "Babel config",
	".npmrc":        "npm config",
	".yarnrc":       "Yarn config",
	".env":          "Environment file",
	".envrc":        "direnv config",
}

const maxPreviewFileSize = 10 * 1024 * 1024

func GeneratePreview(path string, maxLines int, maxBytes int64) (*PreviewInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	preview := &PreviewInfo{
		Path:    path,
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}

	if !info.Mode().IsRegular() {
		preview.FileType = FileTypeBinary
		preview.MimeType = "Special file"
		preview.Content = "[Not a regular file]"
		return preview, nil
	}

	if info.Size() > maxPreviewFileSize {
		preview.FileType, preview.MimeType = detectFileType(path)
		preview.Content = fmt.Sprintf("[File too large for preview: %s]", humanizeBytes(info.Size()))
		return preview, nil
	}

	preview.FileType, preview.MimeType = detectFileType(path)

	switch preview.FileType { //nolint:exhaustive
	case FileTypeText:
		content, err := readTextPreview(path, maxLines)
		if err != nil {
			preview.Content = fmt.Sprintf("Error reading file: %v", err)
		} else {
			preview.Content = content
		}
	case FileTypeImage:
		preview.Content = fmt.Sprintf("[Image: %s]", preview.MimeType)
	default:
		content, err := readHexPreview(path, maxBytes)
		if err != nil {
			preview.Content = fmt.Sprintf("Error reading file: %v", err)
		} else {
			preview.Content = content
		}
	}

	return preview, nil
}

func humanizeBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

func detectFileType(path string) (FileType, string) {
	ext := strings.ToLower(filepath.Ext(path))
	base := strings.ToLower(filepath.Base(path))

	if friendly, ok := specialFilenames[base]; ok {
		return FileTypeText, friendly
	}

	if info, ok := knownExtensions[ext]; ok {
		return info.fileType, info.friendly
	}

	mimeType := mime.TypeByExtension(ext)
	if mimeType != "" {
		baseMime := strings.Split(mimeType, ";")[0]
		baseMime = strings.TrimSpace(baseMime)

		fileType, typeName := classifyMimeType(baseMime, ext)
		if fileType != FileTypeUnknown {
			return fileType, typeName
		}
	}

	contentMime := detectByContent(path)
	if contentMime != "" {
		baseMime := strings.Split(contentMime, ";")[0]
		baseMime = strings.TrimSpace(baseMime)

		fileType, typeName := classifyMimeType(baseMime, ext)
		if fileType != FileTypeUnknown {
			return fileType, typeName
		}
	}

	if isLikelyText(path) {
		return FileTypeText, "Text file"
	}

	return FileTypeBinary, "Binary file"
}

func classifyMimeType(mimeType string, ext string) (FileType, string) {
	if strings.HasPrefix(mimeType, "text/") {
		return FileTypeText, friendlyNameFor(ext, mimeType)
	}

	if strings.HasPrefix(mimeType, "image/") || knownImageMimeTypes[mimeType] {
		return FileTypeImage, friendlyNameFor(ext, mimeType)
	}

	if knownTextMimeTypes[mimeType] {
		return FileTypeText, friendlyNameFor(ext, mimeType)
	}

	if strings.HasSuffix(mimeType, "+xml") || strings.HasSuffix(mimeType, "+json") {
		return FileTypeText, friendlyNameFor(ext, mimeType)
	}

	if strings.HasPrefix(mimeType, "audio/") ||
		strings.HasPrefix(mimeType, "video/") ||
		strings.HasPrefix(mimeType, "font/") {
		return FileTypeBinary, friendlyNameFor(ext, mimeType)
	}

	if strings.HasPrefix(mimeType, "application/") {
		if isKnownBinaryApplication(mimeType) {
			return FileTypeBinary, friendlyNameFor(ext, mimeType)
		}
	}

	return FileTypeUnknown, ""
}

func isKnownBinaryApplication(mimeType string) bool {
	binaryApplications := []string{
		"application/octet-stream",
		"application/zip",
		"application/gzip",
		"application/x-gzip",
		"application/x-tar",
		"application/x-bzip",
		"application/x-bzip2",
		"application/x-xz",
		"application/x-7z-compressed",
		"application/x-rar-compressed",
		"application/vnd.rar",
		"application/pdf",
		"application/msword",
		"application/vnd.ms-excel",
		"application/vnd.ms-powerpoint",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/java-archive",
		"application/x-shockwave-flash",
		"application/x-executable",
		"application/x-mach-binary",
		"application/x-dosexec",
		"application/wasm",
		"application/x-sqlite3",
		"application/vnd.sqlite3",
	}

	for _, b := range binaryApplications {
		if mimeType == b {
			return true
		}
	}
	return false
}

func friendlyNameFor(ext string, mimeType string) string {
	if name, ok := friendlyNames[ext]; ok {
		return name
	}

	mimeToFriendly := map[string]string{
		"text/plain":                    "Plain text",
		"text/html":                     "HTML",
		"text/css":                      "CSS",
		"text/xml":                      "XML",
		"text/csv":                      "CSV",
		"text/markdown":                 "Markdown",
		"text/x-python":                 "Python source",
		"text/x-java":                   "Java source",
		"text/x-c":                      "C source",
		"text/x-c++":                    "C++ source",
		"text/x-go":                     "Go source",
		"text/x-rust":                   "Rust source",
		"text/x-ruby":                   "Ruby source",
		"text/x-perl":                   "Perl source",
		"text/x-shellscript":            "Shell script",
		"application/json":              "JSON",
		"application/xml":               "XML",
		"application/javascript":        "JavaScript",
		"application/typescript":        "TypeScript",
		"application/pdf":               "PDF document",
		"application/zip":               "ZIP archive",
		"application/gzip":              "Gzip archive",
		"application/x-tar":             "TAR archive",
		"application/x-7z-compressed":   "7-Zip archive",
		"application/x-rar-compressed":  "RAR archive",
		"application/vnd.rar":           "RAR archive",
		"application/java-archive":      "Java archive",
		"application/wasm":              "WebAssembly",
		"image/jpeg":                    "JPEG image",
		"image/png":                     "PNG image",
		"image/gif":                     "GIF image",
		"image/webp":                    "WebP image",
		"image/svg+xml":                 "SVG image",
		"image/bmp":                     "BMP image",
		"image/tiff":                    "TIFF image",
		"image/x-icon":                  "Icon",
		"image/vnd.microsoft.icon":      "Icon",
		"image/heic":                    "HEIC image",
		"image/heif":                    "HEIF image",
		"image/avif":                    "AVIF image",
		"audio/mpeg":                    "MP3 audio",
		"audio/wav":                     "WAV audio",
		"audio/ogg":                     "Ogg audio",
		"audio/flac":                    "FLAC audio",
		"audio/aac":                     "AAC audio",
		"audio/mp4":                     "M4A audio",
		"video/mp4":                     "MP4 video",
		"video/webm":                    "WebM video",
		"video/x-msvideo":               "AVI video",
		"video/x-matroska":              "Matroska video",
		"video/quicktime":               "QuickTime video",
		"font/ttf":                      "TrueType font",
		"font/otf":                      "OpenType font",
		"font/woff":                     "Web font",
		"font/woff2":                    "Web font",
		"application/msword":            "Word document",
		"application/vnd.ms-excel":      "Excel spreadsheet",
		"application/vnd.ms-powerpoint": "PowerPoint",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   "Word document",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         "Excel spreadsheet",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation": "PowerPoint",
		"application/x-sqlite3":   "SQLite database",
		"application/vnd.sqlite3": "SQLite database",
	}

	if name, ok := mimeToFriendly[mimeType]; ok {
		return name
	}

	if idx := strings.LastIndex(mimeType, "/"); idx != -1 {
		subtype := mimeType[idx+1:]
		subtype = strings.TrimPrefix(subtype, "x-")
		subtype = strings.TrimPrefix(subtype, "vnd.")
		if len(subtype) > 0 {
			return strings.ToUpper(subtype[:1]) + subtype[1:]
		}
	}

	return mimeType
}

func detectByContent(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return ""
	}
	if n == 0 {
		return "text/plain"
	}

	return http.DetectContentType(buf[:n])
}

func isLikelyText(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	if n == 0 {
		return true
	}
	buf = buf[:n]

	if bytes.HasPrefix(buf, []byte{0xEF, 0xBB, 0xBF}) {
		return true
	}
	if bytes.HasPrefix(buf, []byte{0xFE, 0xFF}) || bytes.HasPrefix(buf, []byte{0xFF, 0xFE}) {
		return true
	}

	if bytes.Contains(buf, []byte{0}) {
		return false
	}

	printable := 0
	for _, b := range buf {
		if b >= 32 && b < 127 || b == '\n' || b == '\r' || b == '\t' {
			printable++
		}
	}

	if !utf8.Valid(buf) {
		return float64(printable)/float64(len(buf)) > 0.8
	}

	return float64(printable)/float64(len(buf)) > 0.7
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func readTextPreview(path string, maxLines int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	var lines []string
	scanner := bufio.NewScanner(f)
	lineCount := 0

	for scanner.Scan() && lineCount < maxLines {
		line := stripANSI(scanner.Text())
		if len(line) > 80 {
			line = line[:77] + "..."
		}
		lines = append(lines, line)
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

func readHexPreview(path string, maxBytes int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, maxBytes)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if n == 0 {
		return "[Empty file]", nil
	}
	buf = buf[:n]

	var sb strings.Builder
	for i := 0; i < n; i += 16 {
		sb.WriteString(fmt.Sprintf("%08x  ", i))

		for j := 0; j < 16; j++ {
			if i+j < n {
				sb.WriteString(fmt.Sprintf("%02x ", buf[i+j]))
			} else {
				sb.WriteString("   ")
			}
			if j == 7 {
				sb.WriteString(" ")
			}
		}

		sb.WriteString(" |")
		for j := 0; j < 16 && i+j < n; j++ {
			b := buf[i+j]
			if b >= 32 && b < 127 {
				sb.WriteByte(b)
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteString("|\n")
	}

	return sb.String(), nil
}

package statement

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Manager — файловый менеджер поверх директорий выписок: обход входящих
// файлов/архивов, рекурсивная распаковка zip и перемещение результата в
// archive/err с разрешением коллизий имён подпапкой текущей даты. Не знает
// про конкретные банки.
type Manager struct {
	IncomingDir string
	ArchiveDir  string
	ErrDir      string
}

func NewManager(incomingDir, archiveDir, errDir string) *Manager {
	return &Manager{IncomingDir: incomingDir, ArchiveDir: archiveDir, ErrDir: errDir}
}

// ScanEntries возвращает пути xlsx/zip верхнего уровня IncomingDir,
// отсортированные по имени для детерминированного порядка обработки.
func (m *Manager) ScanEntries() ([]string, error) {
	entries, err := os.ReadDir(m.IncomingDir)
	if err != nil {
		return nil, fmt.Errorf("read incoming dir: %w", err)
	}

	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".xlsx", ".zip":
			paths = append(paths, filepath.Join(m.IncomingDir, e.Name()))
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// ExtractArchive рекурсивно распаковывает zip-архив (включая вложенные
// архивы, которые разбираются в памяти и на диск не записываются),
// записывая итоговые xlsx-файлы напрямую в IncomingDir, и возвращает их
// пути. При ошибке чтения архива уже записанные к этому моменту xlsx-файлы
// остаются на месте — вызывающий отвечает за перемещение самого архива в err.
func (m *Manager) ExtractArchive(archivePath string) ([]string, error) {
	data, err := os.ReadFile(archivePath)
	if err != nil {
		return nil, fmt.Errorf("read archive: %w", err)
	}
	return m.extractZipBytes(data)
}

func (m *Manager) extractZipBytes(data []byte) ([]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}

	var extracted []string
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(f.Name)) {
		case ".zip":
			content, err := readZipEntry(f)
			if err != nil {
				return extracted, fmt.Errorf("read nested archive %s: %w", f.Name, err)
			}
			nested, err := m.extractZipBytes(content)
			extracted = append(extracted, nested...)
			if err != nil {
				return extracted, fmt.Errorf("extract nested archive %s: %w", f.Name, err)
			}
		case ".xlsx":
			content, err := readZipEntry(f)
			if err != nil {
				return extracted, fmt.Errorf("read %s: %w", f.Name, err)
			}
			dest := m.uniqueDestPath(m.IncomingDir, filepath.Base(f.Name))
			if err := os.WriteFile(dest, content, 0o644); err != nil {
				return extracted, fmt.Errorf("write %s: %w", f.Name, err)
			}
			extracted = append(extracted, dest)
		}
	}
	return extracted, nil
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// uniqueDestPath возвращает путь в dir с именем name; при коллизии добавляет
// числовой суффикс перед расширением, чтобы никогда не перезаписать
// существующий файл.
func (m *Manager) uniqueDestPath(dir, name string) string {
	dest := filepath.Join(dir, name)
	if _, err := os.Stat(dest); err != nil {
		return dest
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, i, ext))
		if _, err := os.Stat(candidate); err != nil {
			return candidate
		}
	}
}

// MoveToArchive перемещает файл в ArchiveDir, разрешая коллизию имени
// подпапкой текущей даты.
func (m *Manager) MoveToArchive(path string) error {
	return m.moveTo(m.ArchiveDir, path)
}

// MoveToErr перемещает файл в ErrDir, разрешая коллизию имени подпапкой
// текущей даты.
func (m *Manager) MoveToErr(path string) error {
	return m.moveTo(m.ErrDir, path)
}

func (m *Manager) moveTo(baseDir, path string) error {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return fmt.Errorf("create target dir: %w", err)
	}

	name := filepath.Base(path)
	dest := filepath.Join(baseDir, name)
	if _, err := os.Stat(dest); err == nil {
		dateDir := filepath.Join(baseDir, time.Now().Format("2006-01-02"))
		if err := os.MkdirAll(dateDir, 0o755); err != nil {
			return fmt.Errorf("create date subfolder: %w", err)
		}
		dest = m.uniqueDestPath(dateDir, name)
	}

	if err := os.Rename(path, dest); err != nil {
		return fmt.Errorf("move %s to %s: %w", path, dest, err)
	}
	return nil
}

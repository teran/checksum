package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/pkg/errors"
)

// DataObject is a file object in JSON database
type DataObject struct {
	Length   int64     `json:"length"`
	SHA1     string    `json:"sha1"`
	SHA256   string    `json:"sha256"`
	Modified time.Time `json:"modified"`
}

// Schema is a container for file objects
type Schema struct {
	Data     map[string]*DataObject `json:"data"`
	Modified time.Time              `json:"modified"`
}

// Database object struct
type Database struct {
	Path      string
	Schema    Schema
	IsChanged bool

	mu sync.Mutex
}

// atomicWriteFile writes data to path atomically and with the given
// permissions. It writes to a temporary file in the same directory, fsyncs it,
// closes it, and then renames it over the target. On POSIX systems rename(2) is
// atomic, so a concurrent reader never observes a partially written file, and an
// interrupted write cannot corrupt an existing inventory.
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)

	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// cloneDataObject returns a deep copy of in, or nil if in is nil. The returned
// object is fully independent: mutating it never affects the stored schema.
func cloneDataObject(in *DataObject) *DataObject {
	if in == nil {
		return nil
	}
	c := *in
	return &c
}

// NewDatabase creates new Database object
func NewDatabase(path string) (*Database, error) {
	fmt.Printf("%s Opening database at %s\n", color.CyanString("[INFO]"), path)
	database := Database{
		Path:      path,
		IsChanged: false,
	}

	if database.Schema.Modified.IsZero() {
		database.IsChanged = true
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("%s Database at %s doesn't exist. Creating a new one\n", color.YellowString("[WARN]"), path)
		js, err := json.Marshal(Schema{
			Data: make(map[string]*DataObject),
		})
		if err != nil {
			return nil, errors.Errorf("Error marshaling initial JSON: %s", err)
		}

		err = atomicWriteFile(path, js, 0600)
		if err != nil {
			return nil, errors.Errorf("Error creating schema: %s", err)
		}
	}

	fp, err := os.Open(path)
	if err != nil {
		return nil, errors.Errorf("Error opening file: %s", err)
	}
	defer fp.Close()

	decoder := json.NewDecoder(fp)
	err = decoder.Decode(&database.Schema)
	if err != nil {
		return nil, errors.Errorf("Error decoding JSON data: %s", err)
	}

	return &database, nil
}

// ReadOne reads Data entry for specific file
func (d *Database) ReadOne(path string) (*DataObject, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	data, ok := d.Schema.Data[path]
	return data, ok
}

// WriteOne writes Data entry for specific file
func (d *Database) WriteOne(path string, data *DataObject) (*DataObject, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Schema.Data[path] = data
	d.IsChanged = true

	_, ok := d.Schema.Data[path]
	return data, ok
}

// DeleteOne deletes Data entry for specified path
func (d *Database) DeleteOne(path string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, ok := d.Schema.Data[path]; !ok {
		return false
	}

	delete(d.Schema.Data, path)
	return true
}

// Count returns count of elements in database
func (d *Database) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()

	return len(d.Schema.Data)
}

// ListPaths returns list of files present in database
func (d *Database) ListPaths() []string {
	keys := make([]string, 0, d.Count())

	d.mu.Lock()
	defer d.mu.Unlock()
	for k := range d.Schema.Data {
		keys = append(keys, k)
	}

	return keys
}

// MapObjects returns a deep copy of the objects map. The returned map and its
// DataObject values are isolated from the database: mutating them does not affect
// the stored schema, and concurrent WriteOne/DeleteOne do not race with readers
// of the returned copy.
func (d *Database) MapObjects() map[string]*DataObject {
	d.mu.Lock()
	defer d.mu.Unlock()

	result := make(map[string]*DataObject, len(d.Schema.Data))
	for k, v := range d.Schema.Data {
		result[k] = cloneDataObject(v)
	}
	return result
}

// Commit writes all the in-mem changes to disk
func (d *Database) Commit() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.IsChanged {
		return nil
	}

	d.Schema.Modified = time.Now().UTC()

	js, err := json.Marshal(d.Schema)
	if err != nil {
		return err
	}

	return atomicWriteFile(d.Path, js, 0600)
}

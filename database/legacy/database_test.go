package legacy

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type DatabaseTestSuite struct {
	suite.Suite

	tmpfile *os.File
	db      *Database
}

func (s *DatabaseTestSuite) SetupTest() {
	var err error
	s.tmpfile, err = ioutil.TempFile("", "database")
	s.Require().NoError(err)

	// We need file path only
	os.Remove(s.tmpfile.Name())

	s.db, err = NewDatabase(s.tmpfile.Name())
	s.Require().NoError(err)
}

func (s *DatabaseTestSuite) TestAll() {
	dataObject := &DataObject{
		Modified: time.Now(),
		Length:   10,
		SHA1:     "deadbeaf",
		SHA256:   "deadbeaf",
	}

	cnt := s.db.Count()
	s.Require().Equal(0, cnt)

	res, ok := s.db.WriteOne("test-path", dataObject)
	s.Require().True(ok)
	s.Require().NotNil(res)
	s.Require().Equal(dataObject, res)

	res, ok = s.db.WriteOne("test-path", dataObject)
	s.Require().True(ok)
	s.Require().NotNil(res)
	s.Require().Equal(dataObject, res)

	res, ok = s.db.ReadOne("not-existent-path")
	s.Require().False(ok)
	s.Require().Nil(res)

	res, ok = s.db.ReadOne("test-path")
	s.Require().True(ok)
	s.Require().NotNil(res)
	s.Require().Equal(dataObject, res)

	resMap := s.db.MapObjects()
	s.Require().NotNil(resMap)
	s.Require().Equal(map[string]*DataObject{
		"test-path": dataObject,
	}, resMap)

	resKeys := s.db.ListPaths()
	s.Require().NotNil(resKeys)
	s.Require().Len(resKeys, 1)
	s.Require().Equal([]string{"test-path"}, resKeys)

	cnt = s.db.Count()
	s.Require().Equal(1, cnt)

	ok = s.db.DeleteOne("not-existent-path")
	s.Require().False(ok)

	ok = s.db.DeleteOne("test-path")
	s.Require().True(ok)

	res, ok = s.db.ReadOne("not-existent-path")
	s.Require().False(ok)
	s.Require().Nil(res)

	err := s.db.Commit()
	s.Require().NoError(err)
}

// TestMapObjectsReturnsIsolatedCopy proves MapObjects returns a deep copy:
// mutating either the returned map or its *DataObject values must NOT affect the
// stored schema, and vice versa. (Fails if a shallow copy is reintroduced.)
func (s *DatabaseTestSuite) TestMapObjectsReturnsIsolatedCopy() {
	original := &DataObject{
		Modified: time.Now(),
		Length:   10,
		SHA1:     "deadbeaf",
		SHA256:   "deadbeaf",
	}
	_, ok := s.db.WriteOne("test-path", original)
	s.Require().True(ok)

	m := s.db.MapObjects()
	s.Require().Len(m, 1)

	got := m["test-path"]
	s.Require().NotNil(got)
	// Must be an independent instance, not the stored pointer.
	s.Require().NotSame(original, got)
	// But a faithful copy of the value.
	s.Require().Equal(*original, *got)

	// Mutating the returned object must not touch the stored schema.
	got.Length = 999
	got.SHA1 = "mutated"

	stored, ok := s.db.ReadOne("test-path")
	s.Require().True(ok)
	s.Require().Equal(int64(10), stored.Length)
	s.Require().Equal("deadbeaf", stored.SHA1)

	// Mutating the returned map (delete + add keys) must not touch the schema.
	delete(m, "test-path")
	m["ghost"] = &DataObject{Length: 1}
	s.Require().Equal(1, s.db.Count())
	_, ok = s.db.ReadOne("test-path")
	s.Require().True(ok)
	_, ok = s.db.ReadOne("ghost")
	s.Require().False(ok)
}

// TestConcurrentMapObjectsAndWriteOne exercises MapObjects (map read) against
// WriteOne/DeleteOne (map write) from many goroutines. Run with `go test -race`:
// with the old live-map return this triggers "concurrent map read and map write";
// the deep-copy fix makes it pass cleanly.
func (s *DatabaseTestSuite) TestConcurrentMapObjectsAndWriteOne() {
	const (
		readers = 8
		writers = 8
		iter    = 200
	)

	for i := 0; i < 16; i++ {
		_, _ = s.db.WriteOne(fmt.Sprintf("seed-%d", i), &DataObject{
			Length:   int64(i),
			Modified: time.Now(),
		})
	}

	var wg sync.WaitGroup

	for w := 0; w < readers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iter; i++ {
				m := s.db.MapObjects()
				for _, v := range m {
					_ = v.Length
				}
			}
		}()
	}

	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < iter; i++ {
				path := fmt.Sprintf("w-%d-%d", w, i%4)
				_, _ = s.db.WriteOne(path, &DataObject{
					Length:   int64(i),
					Modified: time.Now(),
				})
				_ = s.db.DeleteOne(path)
			}
		}(w)
	}

	wg.Wait()

	// Sanity: the DB is still consistent after the storm.
	s.Require().NotNil(s.db.MapObjects())
}

// TestNewDatabaseCreatesFileWith0600 proves the initial create writes mode 0600.
func (s *DatabaseTestSuite) TestNewDatabaseCreatesFileWith0600() {
	fi, err := os.Stat(s.tmpfile.Name())
	s.Require().NoError(err)
	s.Require().Equal(os.FileMode(0600), fi.Mode().Perm())
}

// TestCommitWritesAtomicFileWith0600 proves Commit produces a complete, valid
// file (atomic write) with mode 0600.
func (s *DatabaseTestSuite) TestCommitWritesAtomicFileWith0600() {
	for i := 0; i < 50; i++ {
		_, _ = s.db.WriteOne(fmt.Sprintf("f-%d", i), &DataObject{
			Length:   int64(i) * 1024,
			SHA1:     "sha1",
			SHA256:   "sha256",
			Modified: time.Now(),
		})
	}
	s.Require().NoError(s.db.Commit())

	// The committed file must parse as complete, valid JSON matching the schema.
	js, err := os.ReadFile(s.tmpfile.Name())
	s.Require().NoError(err)

	var got Schema
	s.Require().NoError(json.Unmarshal(js, &got))
	s.Require().Len(got.Data, 50)
	s.Require().Equal(int64(0)*1024, got.Data["f-0"].Length)
	s.Require().Equal("sha256", got.Data["f-49"].SHA256)

	// Permission must be 0600.
	fi, err := os.Stat(s.tmpfile.Name())
	s.Require().NoError(err)
	s.Require().Equal(os.FileMode(0600), fi.Mode().Perm())
}

// TestConcurrentReadDuringCommit proves a reader never observes a partial file
// while Commit rewrites it (atomic rename). With the old in-place WriteFile a
// concurrent reader could catch a truncated/partial file that fails to parse.
func (s *DatabaseTestSuite) TestConcurrentReadDuringCommit() {
	for i := 0; i < 100; i++ {
		_, _ = s.db.WriteOne(fmt.Sprintf("f-%d", i), &DataObject{
			Length:   int64(i),
			Modified: time.Now(),
		})
	}

	var (
		wg      sync.WaitGroup
		stop    = make(chan struct{})
		mu      sync.Mutex
		readErr error
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			js, err := os.ReadFile(s.tmpfile.Name())
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				mu.Lock()
				readErr = err
				mu.Unlock()
				return
			}
			var schema Schema
			if err := json.Unmarshal(js, &schema); err != nil {
				mu.Lock()
				readErr = fmt.Errorf("observed partial/corrupt file during commit: %w", err)
				mu.Unlock()
				return
			}
		}
	}()

	for i := 0; i < 50; i++ {
		_, _ = s.db.WriteOne(fmt.Sprintf("extra-%d", i), &DataObject{
			Length:   int64(i),
			Modified: time.Now(),
		})
		s.Require().NoError(s.db.Commit())
	}

	close(stop)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	s.Require().NoError(readErr)
}

func (s *DatabaseTestSuite) TearDownTest() {
	os.Remove(s.tmpfile.Name())
}

func TestDatabaseTestSuite(t *testing.T) {
	suite.Run(t, &DatabaseTestSuite{})
}

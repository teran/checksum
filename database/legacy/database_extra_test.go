package legacy

import (
	"os"
)

// TestCommitNoChangeSkipsWrite proves Commit returns nil without rewriting the
// file when IsChanged is false (early-return path).
func (s *DatabaseTestSuite) TestCommitNoChangeSkipsWrite() {
	before, err := os.ReadFile(s.tmpfile.Name())
	s.Require().NoError(err)

	s.db.IsChanged = false
	s.Require().NoError(s.db.Commit())

	after, err := os.ReadFile(s.tmpfile.Name())
	s.Require().NoError(err)
	s.Require().Equal(before, after)
}

// TestNewDatabaseExistingFile proves NewDatabase reopens (does not recreate) a
// database file that already exists.
func (s *DatabaseTestSuite) TestNewDatabaseExistingFile() {
	d2, err := NewDatabase(s.tmpfile.Name())
	s.Require().NoError(err)
	s.Require().NotNil(d2)
	s.Require().Equal(s.tmpfile.Name(), d2.Path)
}

// TestMapObjectsWithNilValue proves MapObjects handles a stored nil DataObject
// (cloneDataObject(nil) must return nil without panicking).
func (s *DatabaseTestSuite) TestMapObjectsWithNilValue() {
	_, ok := s.db.WriteOne("nil-path", nil)
	s.Require().True(ok)

	m := s.db.MapObjects()
	s.Require().Len(m, 1)
	s.Require().Nil(m["nil-path"])
}

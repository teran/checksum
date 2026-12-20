package concurrent

import (
	"context"
	"errors"
)

// failingWriter always returns an error from Write.
type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("boom")
}

// shortWriter returns a short write (n < len(p)).
type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) {
	return len(p) - 1, nil
}

func (s *concurrentWriterTestSuite) TestWriteWriterError() {
	w, err := NewConcurrentMultiWriter(context.TODO(), failingWriter{})
	s.Require().NoError(err)

	_, err = w.Write([]byte("data"))
	s.Require().Error(err)
}

func (s *concurrentWriterTestSuite) TestWriteShortWrite() {
	w, err := NewConcurrentMultiWriter(context.TODO(), shortWriter{})
	s.Require().NoError(err)

	_, err = w.Write([]byte("data"))
	s.Require().Error(err)
}

func (s *concurrentWriterTestSuite) TestWriteNoWriters() {
	w, err := NewConcurrentMultiWriter(context.TODO())
	s.Require().NoError(err)

	n, err := w.Write([]byte("data"))
	s.Require().NoError(err)
	s.Require().Equal(len("data"), n)
}

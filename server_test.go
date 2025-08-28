package main

import (
	"bytes"
	"io"
	"testing"
	"time"
)

// helper to quickly spin up a server
func makeTestServer(t *testing.T, addr string, bootstrap ...string) *FileServer {
	s := makeServer(addr, bootstrap...)
	go func() {
		if err := s.Start(); err != nil {
			t.Errorf("server %s failed: %v", addr, err)
		}
	}()
	return s
}

func TestFileReplicationAndRetrieval(t *testing.T) {
	// Start three servers
	makeTestServer(t, ":3000")
	time.Sleep(200 * time.Millisecond)
	makeTestServer(t, ":7000")
	time.Sleep(200 * time.Millisecond)
	s3 := makeTestServer(t, ":5000", ":3000", ":7000")

	time.Sleep(2 * time.Second) // let them connect

	// Step 1: Store file in s3
	key := "testfile.txt"
	content := []byte("This is replicated content!")
	if err := s3.Store(key, bytes.NewReader(content)); err != nil {
		t.Fatalf("failed to store file on s3: %v", err)
	}

	// wait for broadcast + replication
	time.Sleep(1 * time.Second)

	// Step 2: Delete from s3 only
	if err := s3.store.Delete(s3.ID, key); err != nil {
		t.Fatalf("failed to delete local copy from s3: %v", err)
	}

	// Step 3: Retrieve from peers
	r, err := s3.Get(key)
	if err != nil {
		t.Fatalf("s3 failed to retrieve file from peers: %v", err)
	}
	b, _ := io.ReadAll(r)

	// Assert file content is same as original
	if !bytes.Equal(b, content) {
		t.Fatalf("retrieved file does not match original: got %s, want %s", string(b), string(content))
	}
}

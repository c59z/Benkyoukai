package server

import (
	"sync"
	"testing"
)

func TestInstance(t *testing.T) {
	want := Instance()
	if want == nil {
		t.Fatal("singleton is nil")
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := Instance(); got != want {
				t.Error("Instance returned a different Server")
			}
		}()
	}
	wg.Wait()
}

func TestCloseUninitializedServer(t *testing.T) {
	s := &Server{}
	s.Close()
	s.Close()
}

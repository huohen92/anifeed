package webui

import (
	"path/filepath"
	"testing"

	"github.com/huohen92/anifeed/config"
	"github.com/huohen92/anifeed/p115"
	"github.com/huohen92/anifeed/store"
)

func TestCloseAgentKeepsInFlightStoreUsable(t *testing.T) {
	s, _ := newTestServer(t)
	st, err := store.NewWithPath(filepath.Join(t.TempDir(), "agent.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s.agent = &p115.Agent{StoreInstance: st}
	s.closeAgent()
	if s.agent != nil {
		t.Fatal("agent was not cleared")
	}
	if err := st.DBInstance.Ping(); err != nil {
		t.Fatalf("in-flight store was closed: %v", err)
	}
	if len(s.retiredStores) != 1 {
		t.Fatalf("retired stores = %d", len(s.retiredStores))
	}
}

func TestAgentStoreIsSharedAcrossGenerations(t *testing.T) {
	s, _ := newTestServer(t)
	defer s.close()
	cfg := &config.Config{Database: config.DatabaseConfig{Path: filepath.Join(t.TempDir(), "a.sqlite")}}
	s.agentMu.Lock()
	first, err := s.ensureAgentStoreLocked(cfg)
	if err != nil {
		s.agentMu.Unlock()
		t.Fatal(err)
	}
	second, err := s.ensureAgentStoreLocked(cfg)
	s.agentMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("same database path created two stores")
	}

	cfg.Database.Path = filepath.Join(t.TempDir(), "b.sqlite")
	s.agentMu.Lock()
	third, err := s.ensureAgentStoreLocked(cfg)
	s.agentMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if third == first {
		t.Fatal("database path change reused the old store")
	}
	if err := first.DBInstance.Ping(); err != nil {
		t.Fatalf("old store was closed while still reachable: %v", err)
	}
}

func TestCloseAgentKeepsSharedStoreUsable(t *testing.T) {
	s, _ := newTestServer(t)
	st, err := store.NewWithPath(filepath.Join(t.TempDir(), "shared.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s.sharedStore = st
	s.sharedStorePath = "shared.sqlite"
	s.agent = &p115.Agent{StoreInstance: st}
	s.closeAgent()
	if err := st.DBInstance.Ping(); err != nil {
		t.Fatalf("shared store was closed: %v", err)
	}
	if len(s.retiredStores) != 0 {
		t.Fatalf("shared store was unnecessarily retired")
	}
}

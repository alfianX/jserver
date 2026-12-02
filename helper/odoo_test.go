package helper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCheckCodeTrxJournalCachesOdooRecords(t *testing.T) {
	trxJournalCache.Lock()
	previousRecords := trxJournalCache.records
	trxJournalCache.records = make(map[string]string)
	trxJournalCache.Unlock()
	defer func() {
		trxJournalCache.Lock()
		trxJournalCache.records = previousRecords
		trxJournalCache.Unlock()
	}()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("request method = %q, want %q", r.Method, http.MethodGet)
		}

		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if payload["model"] != "iid.transaction.journal" {
			t.Errorf("request model = %v, want iid.transaction.journal", payload["model"])
		}
		if !reflect.DeepEqual(payload["fields"], []interface{}{"code", "name"}) {
			t.Errorf("request fields = %v, want [code name]", payload["fields"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":null,"result":[{"status":"success","records":[{"id":40,"code":"011","name":"Bayarind QRIS Static - 011"}]},200]}`))
	}))

	result, err := CheckCodeTrxJournal("011", server.URL)
	if err != nil {
		t.Fatalf("CheckCodeTrxJournal returned error: %v", err)
	}
	if result != "ok" {
		t.Fatalf("CheckCodeTrxJournal result = %q, want ok", result)
	}
	trxJournalCache.RLock()
	cachedName := trxJournalCache.records["011"]
	trxJournalCache.RUnlock()
	if cachedName != "Bayarind QRIS Static - 011" {
		t.Fatalf("cached name = %q, want Bayarind QRIS Static - 011", cachedName)
	}

	server.Close()

	result, err = CheckCodeTrxJournal("011", server.URL)
	if err != nil {
		t.Fatalf("cached lookup returned error while Odoo was unavailable: %v", err)
	}
	if result != "ok" {
		t.Fatalf("cached lookup result = %q, want ok", result)
	}

	result, err = CheckNameTrxJournal("Bayarind QRIS Static - 011", server.URL)
	if err != nil {
		t.Fatalf("cached name lookup returned error while Odoo was unavailable: %v", err)
	}
	if result != "011" {
		t.Fatalf("cached name lookup result = %q, want 011", result)
	}
}

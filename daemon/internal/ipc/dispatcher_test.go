package ipc

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

func newTestDispatcher(service *fakeService) *Dispatcher {
	tokens := NewTokens(time.Now, rand.Reader)
	return NewDispatcher(service, tokens, func() int { return apiv1.DefaultAppPort }, discardLogger())
}

func TestDispatcherErrors(t *testing.T) {
	tests := []struct {
		name    string
		channel apiv1.Channel
		body    string
		code    int
		withID  bool
		reason  string
	}{
		{"not json", apiv1.ChannelAdmin, `{"jsonrpc":`, apiv1.CodeParseError, false, ""},
		{"empty body", apiv1.ChannelAdmin, ``, apiv1.CodeParseError, false, ""},
		{"batch", apiv1.ChannelApp, `[{"jsonrpc":"2.0","id":1,"method":"daemon.status"}]`, apiv1.CodeInvalidRequest, false, "batches"},
		{"not an object", apiv1.ChannelApp, `"daemon.status"`, apiv1.CodeInvalidRequest, false, ""},
		{"missing id", apiv1.ChannelApp, `{"jsonrpc":"2.0","method":"daemon.status"}`, apiv1.CodeInvalidRequest, false, "id"},
		{"string id", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":"1","method":"daemon.status"}`, apiv1.CodeInvalidRequest, false, "id"},
		{"fractional id", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":1.5,"method":"daemon.status"}`, apiv1.CodeInvalidRequest, false, "id"},
		{"wrong version", apiv1.ChannelApp, `{"jsonrpc":"1.0","id":4,"method":"daemon.status"}`, apiv1.CodeInvalidRequest, true, "jsonrpc"},
		{"unknown member", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"daemon.status","extra":1}`, apiv1.CodeInvalidRequest, false, "extra"},
		{"unknown method", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"proxy.explode"}`, apiv1.CodeMethodNotFound, true, ""},
		{"auth on the app channel", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"auth.revoke_all"}`, apiv1.CodeForbidden, true, ""},
		{"extra params field", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"profiles.get","params":{"id":"home","name":"x"}}`, apiv1.CodeInvalidParams, true, `unknown field "name"`},
		{"missing params", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"profiles.get"}`, apiv1.CodeInvalidParams, true, "required"},
		{"params on a method without", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"daemon.status","params":{"x":1}}`, apiv1.CodeInvalidParams, true, "no params"},
		{"wrong param type", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"logs.tail","params":{"source":"daemon","limit":"10"}}`, apiv1.CodeInvalidParams, true, "limit"},
		{"schema check", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"logs.tail","params":{"source":"daemon","limit":0}}`, apiv1.CodeInvalidParams, true, "limit"},
		{"bad profile id", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"profiles.delete","params":{"id":"../x"}}`, apiv1.CodeInvalidParams, true, "id"},
		{"bad report", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"network.report","params":{"interface":"wlan0","dns_servers":["fe80::1%wlan0"],"private_dns":{"mode":"off","hostname":""}}}`, apiv1.CodeInvalidParams, true, "dns_servers[0]"},
		{"bad settings", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"settings.update","params":{"settings":{"revision":1,"mode":"vpn"}}}`, apiv1.CodeInvalidParams, true, "settings.mode"},
		{"bad age key", apiv1.ChannelAdmin, `{"jsonrpc":"2.0","id":4,"method":"secrets.set_age_key","params":{"key":"nope"}}`, apiv1.CodeInvalidParams, true, "key"},
		{"package injection", apiv1.ChannelAdmin, `{"jsonrpc":"2.0","id":4,"method":"auth.issue","params":{"package":"a.b;id"}}`, apiv1.CodeInvalidParams, true, "package"},
		{"system package", apiv1.ChannelAdmin, `{"jsonrpc":"2.0","id":4,"method":"auth.issue","params":{"package":"com.android.phone"}}`, apiv1.CodeNotFound, true, ""},
		{"not installed", apiv1.ChannelAdmin, `{"jsonrpc":"2.0","id":4,"method":"auth.issue","params":{"package":"org.example.missing"}}`, apiv1.CodeNotFound, true, ""},
		{"service contract error", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"proxy.stop"}`, apiv1.CodeBusy, true, "transition"},
		{"service internal error", apiv1.ChannelApp, `{"jsonrpc":"2.0","id":4,"method":"proxy.restart"}`, apiv1.CodeInternalError, true, ""},
	}
	d := newTestDispatcher(newFakeService())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := d.Handle(context.Background(), tt.channel, []byte(tt.body))
			if resp.Error == nil || resp.Error.Code != tt.code {
				t.Fatalf("response %+v, want code %d", resp, tt.code)
			}
			if (resp.ID != nil) != tt.withID {
				t.Fatalf("id %v, want present=%v", resp.ID, tt.withID)
			}
			if tt.reason != "" && (resp.Error.Data == nil || !strings.Contains(resp.Error.Data.Reason, tt.reason)) {
				t.Fatalf("reason %+v, want it to name %q", resp.Error.Data, tt.reason)
			}
			if resp.Result != nil {
				t.Fatal("an error response carries a result")
			}
		})
	}
}

func TestDispatcherRecoversPanics(t *testing.T) {
	service := newFakeService()
	service.panicking.Store(true)
	resp := newTestDispatcher(service).Handle(context.Background(), apiv1.ChannelAdmin, []byte(`{"jsonrpc":"2.0","id":9,"method":"guard.status"}`))
	if resp.Error == nil || resp.Error.Code != apiv1.CodeInternalError || *resp.ID != 9 {
		t.Fatalf("response %+v", resp)
	}
	if strings.Contains(resp.Error.Error(), "secret") {
		t.Fatal("the panic value reached the client")
	}
}

func TestDispatcherResults(t *testing.T) {
	service := newFakeService()
	d := newTestDispatcher(service)
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"daemon.status"}`,
		`{"jsonrpc":"2.0","id":1,"method":"daemon.status","params":null}`,
		`{"jsonrpc":"2.0","id":1,"method":"daemon.status","params":{ }}`,
	} {
		if resp := d.Handle(context.Background(), apiv1.ChannelApp, []byte(body)); resp.Error != nil {
			t.Fatalf("%s: %+v", body, resp.Error)
		}
	}
	report := `{"jsonrpc":"2.0","id":2,"method":"network.report","params":{"interface":"wlan0","dns_servers":["192.168.1.1"],"private_dns":{"mode":"off","hostname":""}}}`
	resp := d.Handle(context.Background(), apiv1.ChannelApp, []byte(report))
	if resp.Error != nil || string(resp.Result) != `{"ok":true}` || len(service.reports) != 1 {
		t.Fatalf("report: %+v %s", resp.Error, resp.Result)
	}
	settings, err := json.Marshal(apiv1.SettingsUpdateParams{Settings: apiv1.DefaultSettings()})
	if err != nil {
		t.Fatal(err)
	}
	update := `{"jsonrpc":"2.0","id":3,"method":"settings.update","params":` + string(settings) + `}`
	if resp := d.Handle(context.Background(), apiv1.ChannelApp, []byte(update)); resp.Error != nil {
		t.Fatalf("settings.update: %+v", resp.Error)
	}
}

func TestEveryContractMethodIsRegistered(t *testing.T) {
	methods := registry()
	for _, name := range apiv1.Methods {
		if _, ok := methods[name]; !ok {
			t.Errorf("%s has no handler", name)
		}
	}
	if len(methods) != len(apiv1.Methods) {
		t.Errorf("registry has %d methods, the contract %d", len(methods), len(apiv1.Methods))
	}
}

func TestTokens(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	tokens := NewTokens(clock, rand.Reader)
	var issued []string
	for range maxTokensPerApp + 1 {
		token, expires, err := tokens.Issue(10321)
		if err != nil {
			t.Fatal(err)
		}
		if !apiv1.TokenRE.MatchString(token) || !expires.Equal(now.Add(TokenTTL)) {
			t.Fatalf("token %q expires %v", token, expires)
		}
		issued = append(issued, token)
		now = now.Add(time.Second)
	}
	if _, ok := tokens.Verify(issued[0]); ok {
		t.Fatal("the oldest token must be evicted after 8")
	}
	if app, ok := tokens.Verify(issued[len(issued)-1]); !ok || app != 10321 {
		t.Fatalf("newest token: %d %v", app, ok)
	}
	if _, ok := tokens.Verify("not a token"); ok {
		t.Fatal("a malformed token verified")
	}
	now = now.Add(TokenTTL)
	if _, ok := tokens.Verify(issued[len(issued)-1]); ok {
		t.Fatal("an expired token verified")
	}
	other, _, err := tokens.Issue(10400)
	if err != nil {
		t.Fatal(err)
	}
	tokens.RevokeAll()
	if _, ok := tokens.Verify(other); ok {
		t.Fatal("a token survived revoke_all")
	}
}

package whatsapp

import (
	"testing"
)

func TestExtractEchoes(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"WABA1","changes":[{"field":"smb_message_echoes","value":{
		"messaging_product":"whatsapp",
		"metadata":{"display_phone_number":"5545999990000","phone_number_id":"PN1"},
		"contacts":[{"wa_id":"5545988887777","user_id":"BR.123"}],
		"message_echoes":[
			{"from":"5545999990000","to":"5545988887777","to_user_id":"BR.123","id":"wamid.E1","timestamp":"1765000000","type":"text","text":{"body":"Oi, tudo bem?"}},
			{"from":"5545999990000","to":"5545988887777","id":"wamid.E2","timestamp":"1765000001","type":"image","image":{"id":"MEDIA1","mime_type":"image/jpeg","caption":"foto"}},
			{"from":"5545999990000","to":"5545988887777","id":"wamid.E3","timestamp":"1765000002","type":"revoke","revoke":{"original_message_id":"wamid.E1"}}
		]}}]}]}`
	p, err := ParsePayload([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if got := p.ExtractMessages(); len(got) != 0 {
		t.Fatalf("echoes must not be read as inbound messages, got %d", len(got))
	}
	echoes := p.ExtractEchoes()
	if len(echoes) != 3 {
		t.Fatalf("want 3 echoes, got %d", len(echoes))
	}
	e := echoes[0]
	if e.From != "5545988887777" || !e.Outgoing || e.Source != MessageSourceEcho || e.Text != "Oi, tudo bem?" || e.PhoneNumberID != "PN1" || e.ContactUserID != "BR.123" {
		t.Fatalf("unexpected echo: %+v", e)
	}
	if e.Timestamp.Unix() != 1765000000 {
		t.Fatalf("unexpected timestamp %v", e.Timestamp)
	}
	if echoes[1].MediaID != "MEDIA1" || echoes[1].Caption != "foto" {
		t.Fatalf("unexpected media echo: %+v", echoes[1])
	}
	if echoes[2].RevokeOfID != "wamid.E1" {
		t.Fatalf("unexpected revoke echo: %+v", echoes[2])
	}
}

func TestExtractHistory(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"WABA1","changes":[{"field":"history","value":{
		"messaging_product":"whatsapp",
		"metadata":{"display_phone_number":"5545999990000","phone_number_id":"PN1"},
		"history":[{"metadata":{"phase":1,"chunk_order":2,"progress":55},"threads":[{"id":"5545988887777","context":{"wa_id":"5545988887777","user_id":"BR.123"},"messages":[
			{"from":"5545988887777","from_user_id":"BR.123","id":"wamid.H1","timestamp":"1760000000","type":"text","text":{"body":"Bom dia"},"history_context":{"status":"READ"}},
			{"from":"5545999990000","id":"wamid.H2","timestamp":"1760000060","type":"text","text":{"body":"Bom dia! Como posso ajudar?"},"history_context":{"status":"DELIVERED"}},
			{"from":"5545988887777","from_user_id":"BR.123","id":"wamid.H3","timestamp":"1760000120","type":"media_placeholder"}
		]}]}]}}]}]}`
	p, err := ParsePayload([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	msgs, errs := p.ExtractHistory()
	if len(errs) != 0 {
		t.Fatalf("unexpected errors %+v", errs)
	}
	if len(msgs) != 3 {
		t.Fatalf("want 3 history messages, got %d", len(msgs))
	}
	if msgs[0].Outgoing || msgs[0].From != "5545988887777" || msgs[0].Text != "Bom dia" || msgs[0].Source != MessageSourceHistory {
		t.Fatalf("unexpected inbound history message: %+v", msgs[0])
	}
	if !msgs[1].Outgoing || msgs[1].From != "5545988887777" {
		t.Fatalf("business message must be outgoing with the contact in From: %+v", msgs[1])
	}
	if msgs[2].Type != "media_placeholder" || msgs[2].Outgoing {
		t.Fatalf("unexpected placeholder: %+v", msgs[2])
	}
}

func TestExtractHistorySharingOff(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"WABA1","changes":[{"field":"history","value":{
		"messaging_product":"whatsapp",
		"metadata":{"display_phone_number":"5545999990000","phone_number_id":"PN1"},
		"history":[{"errors":[{"code":2593109,"title":"History sync is turned off by the business from the WhatsApp Business App"}]}]}}]}]}`
	p, err := ParsePayload([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	msgs, errs := p.ExtractHistory()
	if len(msgs) != 0 || len(errs) != 1 || errs[0].Code != 2593109 || errs[0].PhoneNumberID != "PN1" {
		t.Fatalf("unexpected result: %+v %+v", msgs, errs)
	}
}

func TestExtractContactSyncs(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"WABA1","changes":[{"field":"smb_app_state_sync","value":{
		"messaging_product":"whatsapp",
		"metadata":{"display_phone_number":"5545999990000","phone_number_id":"PN1"},
		"state_sync":[
			{"type":"contact","contact":{"full_name":"Maria Souza","first_name":"Maria","phone_number":"+55 45 98888-7777","user_id":"BR.123"},"action":"add","metadata":{"timestamp":"1765000000"}},
			{"type":"contact","contact":{"phone_number":"5545911112222"},"action":"remove","metadata":{"timestamp":"1765000001"}}
		]}}]}]}`
	p, err := ParsePayload([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	got := p.ExtractContactSyncs()
	if len(got) != 2 {
		t.Fatalf("want 2 contacts, got %d", len(got))
	}
	if got[0].FullName != "Maria Souza" || got[0].Phone != "+55 45 98888-7777" || got[0].Action != "add" || got[0].PhoneNumberID != "PN1" {
		t.Fatalf("unexpected contact: %+v", got[0])
	}
	if got[1].Action != "remove" {
		t.Fatalf("unexpected removal: %+v", got[1])
	}
}

func TestExtractAccountUpdates(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"WABA1","changes":[{"field":"account_update","value":{"event":"PARTNER_REMOVED"}}]}]}`
	p, err := ParsePayload([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	got := p.ExtractAccountUpdates()
	if len(got) != 1 || got[0].Event != "PARTNER_REMOVED" || got[0].WABAID != "WABA1" {
		t.Fatalf("unexpected updates: %+v", got)
	}
}

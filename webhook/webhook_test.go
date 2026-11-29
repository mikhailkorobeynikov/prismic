package webhook

import "testing"

func TestVerify(t *testing.T) {
	body := []byte(`{"type":"api-update","secret":"s3cr3t","masterRef":"abc"}`)
	if !Verify(body, "s3cr3t") {
		t.Fatal("expected valid secret to pass")
	}
	if Verify(body, "wrong") {
		t.Fatal("expected wrong secret to fail")
	}
	if Verify(body, "") {
		t.Fatal("empty expected secret must fail")
	}
	if Verify([]byte(`{`), "s3cr3t") {
		t.Fatal("invalid JSON must fail")
	}
}

func TestParse(t *testing.T) {
	body := []byte(`{"type":"test-trigger","masterRef":"ref1","documents":["d1"]}`)
	p, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != TypeTest {
		t.Fatalf("type: %q", p.Type)
	}
	if p.MasterRef != "ref1" {
		t.Fatalf("masterRef: %q", p.MasterRef)
	}
}

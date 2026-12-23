package security

import "testing"

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct horse battery" {
		t.Fatal("plaintext password returned")
	}
	if !VerifyPassword("correct horse battery", hash) {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword("wrong password", hash) {
		t.Fatal("wrong password accepted")
	}
}

func TestCookieValuePreservesSessionToken(t *testing.T) {
	token := "j54I7y7RCqm1GYvqxesPrmQm-Q9yhlkIWhfBhEJwjgg"
	if got := CookieValue("perf=1; examprep_session="+token, "examprep_session"); got != token {
		t.Fatalf("expected session token to remain unchanged, got %q", got)
	}
}
func TestTokenHashing(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if HashToken(token) == token {
		t.Fatal("session token was not hashed")
	}
}

package security

import "testing"

func TestPasswordHashing(t *testing.T) { hash, err := HashPassword("correct horse battery"); if err != nil { t.Fatal(err) }; if hash == "correct horse battery" { t.Fatal("plaintext password returned") }; if !VerifyPassword("correct horse battery", hash) { t.Fatal("valid password rejected") }; if VerifyPassword("wrong password", hash) { t.Fatal("wrong password accepted") } }
func TestTokenHashing(t *testing.T) { token, err := NewToken(); if err != nil { t.Fatal(err) }; if HashToken(token) == token { t.Fatal("session token was not hashed") } }

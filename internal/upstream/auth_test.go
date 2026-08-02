package upstream

import "testing"

func TestAuthorizedSourcetable(t *testing.T) {
	body := []byte("STR;BASE1;Base;CMRx;;2;GPS;;USA;40;-105;0;0;;;B;N;500;none\r\nENDSOURCETABLE\r\n")
	cred := Credentials{Username: "user", Password: "pass"}

	if AuthorizedSourcetable(body, cred) != true {
		t.Fatal("expected authorized")
	}
	if AuthorizedSourcetable(body, Credentials{}) {
		t.Fatal("no credentials should not authorize")
	}
	if AuthorizedSourcetable([]byte("ENDSOURCETABLE\r\n"), cred) {
		t.Fatal("empty streams should not authorize")
	}
}

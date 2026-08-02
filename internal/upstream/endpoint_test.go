package upstream

import "testing"

func TestResolveEndpointSourcetable(t *testing.T) {
	c := &Client{BaseURL: "http://ibss.trimbleos.com:2101"}
	ep, err := c.resolveEndpoint("/")
	if err != nil {
		t.Fatal(err)
	}
	if ep.DialAddr != "ibss.trimbleos.com:2101" {
		t.Fatalf("dial addr: %s", ep.DialAddr)
	}
	if ep.HostHeader != "ibss.trimbleos.com:2101" {
		t.Fatalf("host header: %s", ep.HostHeader)
	}
	if ep.RequestURI != "/" {
		t.Fatalf("request uri: %s", ep.RequestURI)
	}
}

func TestResolveEndpointMountpoint(t *testing.T) {
	c := &Client{BaseURL: "http://ibss.trimbleos.com:2101"}
	ep, err := c.resolveEndpoint("/BASE01")
	if err != nil {
		t.Fatal(err)
	}
	if ep.RequestURI != "/BASE01" {
		t.Fatalf("request uri: %s", ep.RequestURI)
	}
}

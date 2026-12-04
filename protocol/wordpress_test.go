package protocol

import "testing"

func TestWordPressJSON(t *testing.T) {
	value := WordPress{FQDN: "blog.example.test", PublicHost: "blog.example.test", Port: 8040}
	assertWireJSON(t, value, &WordPress{}, `{"fqdn":"blog.example.test","public_host":"blog.example.test","port":8040}`)
}

package glitch

import (
	"testing"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
)

func TestTtl_Do(t *testing.T) {
	// Create a Ttl glitch with a specific TTL value
	ttlGlitch := Ttl{TTL: 10}

	// Create a sample DNS request and response
	req := &dns.Msg{
		Question: []dns.Question{{Name: "example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}},
	}
	res := &dns.Msg{
		Answer: []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: "example.com.", Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 3600}, A: []byte{192, 0, 2, 1}}},
	}

	// Apply the TTL glitch to the response
	ttlGlitch.Do(req, res)

	// Verify that the TTL of the answer has been updated
	assert.Equal(t, uint32(10), res.Answer[0].Header().Ttl, "TTL should be updated to 10")
}

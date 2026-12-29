package ftp

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBogusDataIP(t *testing.T) {
	for _, tC := range []struct {
		cmd, data net.IP
		bogus     bool
	}{
		{net.IPv4(192, 168, 1, 1), net.IPv4(192, 168, 1, 1), false},
		{net.IPv4(192, 168, 1, 1), net.IPv4(1, 1, 1, 1), true},
		{net.IPv4(10, 65, 1, 1), net.IPv4(1, 1, 1, 1), true},
		{net.IPv4(10, 65, 25, 1), net.IPv4(10, 65, 8, 1), false},
		{net.IPv4(1, 2, 3, 4), net.IPv4(0, 0, 0, 0), true},
	} {
		if got, want := isBogusDataIP(tC.cmd, tC.data), tC.bogus; got != want {
			t.Errorf("%s,%s got %t, wanted %t", tC.cmd, tC.data, got, want)
		}
	}
}

func TestEPSV_Parse_Valid(t *testing.T) {
	port, err := parseEPSV("Entering Extended Passive Mode (|||4242|)")
	assert.NoError(t, err)
	assert.Equal(t, 4242, port)
}

func TestEPSV_Parse_MissingTrailingPipe_ShouldError(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("epsv() panicked, want graceful error: %v", r)
		}
	}()
	_, err := parseEPSV("Entering Extended Passive Mode (|||4242)")
	if err == nil {
		t.Fatalf("expected error for malformed EPSV response, got nil")
	}
}

func TestEPSV_Parse_MissingPortBetweenPipes_ShouldError(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("epsv() panicked, want graceful error: %v", r)
		}
	}()
	_, err := parseEPSV("Entering Extended Passive Mode (||||)")
	if err == nil {
		t.Fatalf("expected error for malformed EPSV response, got nil")
	}
}

func TestNoCommandInjection(t *testing.T) {
	testCases := []string{"foo\r\nDELETE bar", "foo\rDELETE bar", "foo\nDELETE bar"}
	for _, testCase := range testCases {
		err := checkForCommandInjection("TEST %s", testCase)
		assert.Equal(t, ErrInvalidCommand, err)
	}
}

func TestEPSV_Parse_OutOfRangePort_ShouldError(t *testing.T) {
	for _, line := range []string{
		"Entering Extended Passive Mode (|||0|)",
		"Entering Extended Passive Mode (|||-1|)",
		"Entering Extended Passive Mode (|||65536|)",
	} {
		if port, err := parseEPSV(line); err == nil {
			t.Errorf("parseEPSV(%q) = %d, want error", line, port)
		}
	}
}

func TestPASV_Parse(t *testing.T) {
	host, port, err := parsePASV("Entering Passive Mode (127,0,0,1,4,1).")
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1", host)
	assert.Equal(t, 1025, port)
}

func TestPASV_Parse_Malformed_ShouldError(t *testing.T) {
	for _, line := range []string{
		// Closing parenthesis before the opening one used to panic
		// with a slice bounds error.
		"Entering Passive Mode ) (127,0,0,1,4,1",
		"Entering Passive Mode (127,0,0,1,4).",
		"Entering Passive Mode (127,0,0,256,4,1).",
		"Entering Passive Mode (127,0,0,1,256,1).",
		"Entering Passive Mode (127,0,0,1,-1,1).",
		"Entering Passive Mode (a,b,c,d,e,f).",
	} {
		if _, _, err := parsePASV(line); err == nil {
			t.Errorf("parsePASV(%q): expected error, got nil", line)
		}
	}
}

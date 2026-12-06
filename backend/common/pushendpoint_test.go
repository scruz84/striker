package common

import "testing"

func TestValidatePushEndpoint(t *testing.T) {
	t.Setenv("PUSH_ALLOWED_HOSTS", "")

	valid := []string{
		"https://fcm.googleapis.com/fcm/send/abc:def",
		"https://updates.push.services.mozilla.com/wpush/v2/gAAAA",
		"https://web.push.apple.com/QGxx",
		"https://wns2-par02p.notify.windows.com/w/?token=abc",
		"https://FCM.GoogleAPIs.com/fcm/send/abc",
	}
	for _, u := range valid {
		if err := ValidatePushEndpoint(u); err != nil {
			t.Errorf("expected %q to be accepted, got %v", u, err)
		}
	}

	invalid := []string{
		"",
		"http://fcm.googleapis.com/fcm/send/abc", // not https
		"https://127.0.0.1/hook",                 // IP literal
		"https://[::1]/hook",                     // IPv6 literal
		"https://169.254.169.254/latest/meta-data",           // cloud metadata
		"https://localhost/hook",                             // not a push service
		"https://postgres:5432/",                             // internal docker host
		"https://fcm.googleapis.com:8443/fcm/send/abc",       // non-default port
		"https://user:pw@fcm.googleapis.com/fcm/send/abc",    // credentials
		"https://fcm.googleapis.com.evil.example/fcm/send/a", // suffix trick
		"https://evilfcm.googleapis.com.example/x",           // look-alike
		"https://notpush.apple.com.attacker.io/x",            // look-alike
		"https://evil.example/https://fcm.googleapis.com/",   // allowed host only in the path
		"https://evil.example#@fcm.googleapis.com/",          // allowed host only in the fragment
		"file:///etc/passwd",
		"gopher://fcm.googleapis.com/",
	}
	for _, u := range invalid {
		if err := ValidatePushEndpoint(u); err == nil {
			t.Errorf("expected %q to be rejected", u)
		}
	}
}

func TestValidatePushEndpoint_ConfiguredExtraHosts(t *testing.T) {
	t.Setenv("PUSH_ALLOWED_HOSTS", "push.example.com, .gateway.example.net")

	for _, u := range []string{"https://push.example.com/x", "https://a.gateway.example.net/x"} {
		if err := ValidatePushEndpoint(u); err != nil {
			t.Errorf("expected %q to be accepted, got %v", u, err)
		}
	}
	if err := ValidatePushEndpoint("https://other.example.com/x"); err == nil {
		t.Error("expected an unlisted host to stay rejected")
	}
}

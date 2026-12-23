package common

import "testing"

func TestIsBlockedEmailDomain(t *testing.T) {
	if !IsBlockedEmailDomain("nassaw9nrw7w9t0@mailto.plus") {
		t.Fatal("mailto.plus must be blocked")
	}
	if !IsBlockedEmailDomain("user0_abc@moemail.app") {
		t.Fatal("moemail.app must be blocked")
	}
	if !IsBlockedEmailDomain("probe@uberip.com") {
		t.Fatal("uberip.com must be blocked")
	}
	if !IsBlockedEmailDomain("jv44yjajyrr@maildrop.cc") {
		t.Fatal("maildrop.cc must be blocked")
	}
	if !IsBlockedEmailDomain("nassatestebd2ce8fe3@emalupe.com") {
		t.Fatal("emalupe.com must be blocked")
	}
	if !IsBlockedEmailDomain("nsifqb1iu5@catchmail.io") {
		t.Fatal("catchmail.io must be blocked")
	}
	if !IsBlockedEmailDomain("  nassa@Mailto.Plus  ") {
		t.Fatal("mailto.plus must be blocked case-insensitively")
	}
	if IsBlockedEmailDomain("user@gmail.com") {
		t.Fatal("gmail must not be blocked")
	}
	if IsBlockedEmailDomain("not-an-email") {
		t.Fatal("invalid email should not match blacklist")
	}
	if !IsBlockedEmailDomain("xcmgtnth@guerrillamailblock.com") {
		t.Fatal("guerrillamailblock.com must be blocked")
	}
	if !IsBlockedEmailDomain("marylynnecd166@hc.auroracovia.com") {
		t.Fatal("auroracovia.com subdomains must be blocked")
	}
	if !IsBlockedEmailDomain("annoracd64a@0e.guidemaxima.com") {
		t.Fatal("guidemaxima.com subdomains must be blocked")
	}
	if IsBlockedEmailDomain("user@notauroracovia.com") {
		t.Fatal("suffix match must not block unrelated domains")
	}
}

func TestIsGmailPlusAlias(t *testing.T) {
	if !IsGmailPlusAlias("andy121603y+j2w51d5i@gmail.com") {
		t.Fatal("gmail plus alias must be blocked")
	}
	if !IsGmailPlusAlias("  MelaneYesYes+tag@GoogleMail.com  ") {
		t.Fatal("googlemail plus alias must be blocked case-insensitively")
	}
	if IsGmailPlusAlias("user@gmail.com") {
		t.Fatal("plain gmail must be allowed")
	}
	if IsGmailPlusAlias("first.last@gmail.com") {
		t.Fatal("gmail dots must be allowed")
	}
	if IsGmailPlusAlias("user+tag@outlook.com") {
		t.Fatal("non-gmail plus aliases are not this check")
	}
	if IsGmailPlusAlias("not-an-email") {
		t.Fatal("invalid email should not match")
	}
}

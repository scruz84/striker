package common

import "testing"

// Both tests need STRIKER_TEST_DB_DSN (see openspec/specs/notifications "Offers and challenges
// from other managers").

func (r *counterRig) link(userId int64, key string) string {
	r.t.Helper()
	var link string
	if err := r.db.QueryRow(`SELECT COALESCE(link, '') FROM notifications WHERE user_id = $1 AND message_key = $2`, userId, key).Scan(&link); err != nil {
		r.t.Fatalf("reading the %s notification: %s", key, err)
	}
	return link
}

func TestMakeTransferOffer_TellsTheSellerOnlyWhenTheOfferIsMade(t *testing.T) {
	const key = "notifications.messages.cpuOfferReceived"
	r := newCounterRig(t)
	player, err := GetPlayerById(r.dbCtx, r.player)
	if err != nil {
		t.Fatal(err)
	}
	wage, years, err := PlayerTermsExpectation(r.dbCtx, *player, TermsTransfer)
	if err != nil {
		t.Fatal(err)
	}

	// The player turns the terms down: there is no offer, so nothing to tell the seller.
	if result, err := MakeTransferOffer(r.dbCtx, r.player, r.buyer, 800000, wage-1, years); err != nil || result.Accepted {
		t.Fatalf("offer below the expected wage = %+v (%v), want it declined", result, err)
	}
	if n := r.notifications(r.sellerUser, key); n != 0 {
		t.Errorf("seller notifications after a declined offer = %d, want 0", n)
	}

	if result, err := MakeTransferOffer(r.dbCtx, r.player, r.buyer, 800000, wage, years); err != nil || !result.Accepted {
		t.Fatalf("offer at the expected terms = %+v (%v), want it made", result, err)
	}
	if n := r.notifications(r.sellerUser, key); n != 1 {
		t.Fatalf("seller notifications = %d, want 1", n)
	}
	if link := r.link(r.sellerUser, key); link != "/transfers?tab=offers" {
		t.Errorf("link %q, want the offers tab", link)
	}
	if n := r.notifications(r.buyerUser, key); n != 0 {
		t.Errorf("buyer notifications = %d, want 0", n)
	}
}

func TestChallengeToFriendly_TellsTheChallengedOwner(t *testing.T) {
	const key = "notifications.messages.friendlyChallenge"
	r := newCounterRig(t)
	if err := ChallengeToFriendly(r.dbCtx, r.buyer, r.seller, nil, true); err != nil {
		t.Fatalf("ChallengeToFriendly: %s", err)
	}
	if n := r.notifications(r.sellerUser, key); n != 1 {
		t.Fatalf("notifications of the challenged owner = %d, want 1", n)
	}
	if link := r.link(r.sellerUser, key); link != "/friendlies" {
		t.Errorf("link %q, want the friendlies page", link)
	}
	if n := r.notifications(r.buyerUser, key); n != 0 {
		t.Errorf("challenger notifications = %d, want 0", n)
	}
	// A repeated challenge is refused and announces nothing.
	if err := ChallengeToFriendly(r.dbCtx, r.buyer, r.seller, nil, true); err != ErrFriendlyChallengeAlreadyExists {
		t.Fatalf("second challenge: %v, want ErrFriendlyChallengeAlreadyExists", err)
	}
	if n := r.notifications(r.sellerUser, key); n != 1 {
		t.Errorf("notifications after a repeated challenge = %d, want 1", n)
	}
}

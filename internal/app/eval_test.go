package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Each row labels four questions with an expected record ID. This is a
// deterministic product fixture, not a held-out sample of real user queries.
// Include paraphrases that need vocabulary outside the approved labels.
var inventoryQuestions = []struct {
	id, body, labels string
	questions        [4]string
}{
	{"moves", "Warehouse transfers update both sites atomically.", "moves atomic stock",
		[4]string{"How do warehouse transfers update sites?", "What is atomic stock?", "Which transfers are atomic?", "How do we move inventory?"}},
	{"reservation", "Checkout reservations expire after ten minutes.", "hold timeout cart",
		[4]string{"When do reservations expire?", "What is the cart timeout?", "What is the checkout hold?", "When does the cart hold expire?"}},
	{"damaged", "Move damaged stock to the quarantine bin.", "damage isolation",
		[4]string{"Where is damaged stock?", "What is the quarantine bin?", "What is damage isolation?", "Where do we move damaged stock?"}},
	{"cold", "Cold storage temperature alerts page the duty lead.", "freezer escalation",
		[4]string{"Who does the freezer page?", "What are cold storage alerts?", "Who is the temperature escalation lead?", "How do we handle overheating?"}},
	{"return", "Returns require an original receipt and supervisor approval.", "refund evidence",
		[4]string{"What do returns require?", "What is refund evidence?", "Who is the returns supervisor?", "Which receipt is original?"}},
	{"audit", "Monthly stock counts require two independent reviewers.", "audit reconciliation",
		[4]string{"Who are the audit reviewers?", "When are stock counts?", "What is monthly reconciliation?", "How do independent reviewers audit stock?"}},
	{"batch", "Batch numbers follow each shipment through dispatch.", "lot tracing",
		[4]string{"Which numbers follow shipment dispatch?", "What is lot tracing?", "How do we follow batch numbers?", "What is shipment tracing?"}},
	{"expiry", "Dispatch lots with the earliest expiry first.", "fefo rotation",
		[4]string{"What is FEFO?", "Which lots do we dispatch first?", "How does expiry rotation work?", "What is the earliest expiry?"}},
	{"alerts", "Reorder alerts fire below the minimum shelf quantity.", "threshold replenishment",
		[4]string{"When do reorder alerts fire?", "What is the replenishment threshold?", "What is the minimum shelf quantity?", "When do we buy more stock?"}},
	{"vendor", "Vendor changes require procurement team approval.", "supplier onboarding",
		[4]string{"Who is the supplier approval team?", "What do vendor changes require?", "Who is the procurement team?", "What is supplier onboarding?"}},
	{"offline", "Offline scanners queue adjustments until reconnection.", "sync devices",
		[4]string{"When do offline scanners sync?", "What do scanners queue?", "How do offline devices queue adjustments?", "What is reconnection sync?"}},
	{"duplicate", "Duplicate transfer requests reuse the original request identifier.", "retry idempotency",
		[4]string{"How do duplicate requests reuse the identifier?", "What is transfer idempotency?", "What is the original request identifier?", "How do we retry transfer requests?"}},
	{"damages", "Carrier claims need a signed delivery photo.", "shipping proof",
		[4]string{"Which claims need a photo?", "What is shipping proof?", "What do carrier claims need?", "Which delivery photo is signed?"}},
	{"barcode", "Barcode labels include the SKU and check digit.", "printing validation",
		[4]string{"What do barcode labels include?", "Which digit is the check digit?", "What is SKU validation?", "How do we scan codes?"}},
	{"zone", "Zone assignments separate food and chemical pallets.", "safety segregation",
		[4]string{"Which pallets must we separate?", "What is zone safety?", "What is chemical segregation?", "How do zone assignments separate food?"}},
	{"backorder", "Backorders ship when the next delivery arrives.", "shortage fulfillment",
		[4]string{"When do backorders ship?", "What is shortage fulfillment?", "When does the next delivery arrive?", "What is backorders fulfillment?"}},
	{"receipt", "Receiving staff verify purchase orders before unloading.", "inbound goods",
		[4]string{"Who must verify purchase orders?", "What is inbound receiving?", "Who must verify goods before unloading?", "What do receiving staff verify?"}},
	{"cost", "Inventory valuation uses the weighted average cost.", "accounting pricing",
		[4]string{"What is inventory valuation?", "Which average is weighted?", "What is the accounting cost?", "What is the pricing average?"}},
	{"export", "Nightly reports export totals for each warehouse.", "csv snapshot",
		[4]string{"When do reports export totals?", "What is the nightly snapshot?", "What is the warehouse CSV?", "Which reports export warehouse totals?"}},
	{"access", "Only managers approve manual stock adjustments.", "permission override",
		[4]string{"Who can approve manual adjustments?", "What is the override permission?", "Which managers approve stock adjustments?", "What is manual stock permission?"}},
	{"lock", "Inventory counts pause transfers during the freeze window.", "lock maintenance",
		[4]string{"When do counts pause transfers?", "What is the freeze window?", "Which transfers must we pause during maintenance?", "What is inventory lock?"}},
	{"thresholds", "Variance above five percent triggers a recount.", "tolerance discrepancy",
		[4]string{"What triggers a recount?", "What is the variance tolerance?", "What is the discrepancy percent?", "What is above five percent?"}},
	{"packing", "Packing stations weigh parcels before sealing cartons.", "outbound scales",
		[4]string{"Where do we weigh parcels?", "What are packing scales?", "When do stations weigh parcels?", "What is outbound packing?"}},
	{"delivery", "Delivery drivers collect signatures at the destination.", "handoff confirmation",
		[4]string{"Who must collect signatures?", "What is handoff confirmation?", "What do delivery drivers collect?", "Where is the delivery destination?"}},
	{"cancellation", "Cancelled orders release all reserved stock immediately.", "cancellation rollback",
		[4]string{"When do cancelled orders release stock?", "What is cancellation rollback?", "Which stock do we release immediately?", "How do we cancel an order?"}},
}

func TestRetrieval100(t *testing.T) {
	v, token := searchVault(t)
	approved := map[string]string{}
	for _, fixture := range inventoryQuestions {
		approved[fixture.id] = fixture.body
		seedSearch(t, v, fixture.id, "Inventory", "B", fixture.body, fixture.labels, false)
		// Identical keywords in a different project and in expired grants.
		seedSearch(t, v, "other-"+fixture.id, "Other", "C", fixture.body, fixture.labels, false)
		seedSearch(t, v, "old-"+fixture.id, "Inventory", "B", fixture.body, fixture.labels, false)
	}
	if _, e := v.db.Exec("update grants set expires=100 where id like 'old-%'"); e != nil {
		t.Fatal(e)
	}
	// Common keywords alone must not defeat exact approved labels. Give
	// single-word searches more distractors than fit in one response.
	for _, id := range []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot"} {
		text := "Warehouse stock transfer and order audit. FEFO, FEFO, FEFO."
		approved[id] = text
		seedSearch(t, v, id, "Inventory", "B", text, "", false)
	}
	total, hits, forbidden, lexical := 0, 0, 0, 0
	for _, fixture := range inventoryQuestions {
		for _, question := range fixture.questions {
			total++
			// Sending the same normalized terms as keywords disables expansion
			// while retaining the live authorization and result-size checks.
			keywords := strings.Join(questionTerms(question), " ")
			base, e := v.Recall(token, domain.Recall{Query: keywords, Limit: 5})
			if e != nil {
				t.Fatal(e)
			}
			baseFound := false
			for _, item := range base.Items {
				if text, ok := approved[item.ID]; !ok || item.Text != text {
					t.Fatal("forbidden lexical hit")
				}
				baseFound = baseFound || item.ID == fixture.id
			}
			if baseFound {
				lexical++
			}
			res, e := v.Recall(token, domain.Recall{Query: question, Limit: 5})
			if e != nil {
				t.Fatal(e)
			}
			if len(base.Items) > 0 && (base.Truncated != res.Truncated || !slices.Equal(base.Items, res.Items)) {
				t.Fatal("literal ordering changed")
			}
			if len(res.Items) > 5 {
				t.Fatal("response overflow")
			}
			found := false
			for _, item := range res.Items {
				text, allowed := approved[item.ID]
				if !allowed || item.Text != text || item.Revision != 1 || item.Source != "owner" {
					forbidden++
				}
				found = found || item.ID == fixture.id
			}
			if found {
				hits++
			}
		}
	}
	t.Logf("questions=%d lexical=%d top5=%d forbidden=%d", total, lexical, hits, forbidden)
	if total != 100 || lexical < 93 || hits < 95 || hits < lexical || forbidden != 0 {
		t.Fatal("retrieval gate failed")
	}
}

package poststack

import "testing"

func TestSendingAllowance(t *testing.T) {
	c, got := routeServer(t, `{"plan":"free","daily":{"basis":"free_plan","limit":50,"used":48,"remaining":2,"resetAt":null},"monthly":{"limit":3000,"used":10,"remaining":2990,"hardLimit":true,"periodEnd":null},"remaining":2,"complaintRate":{"level":"ok","rate":null,"delivered":0,"complained":0,"windowDays":30,"warnRate":0.001,"blockRate":0.003,"minDelivered":300,"minComplaints":3,"overridden":false},"holds":[{"code":"large_import_review","severity":"warn","message":"m","brandId":null,"importId":"imp_1","contacts":5000}]}`)
	a, err := c.SendingAllowance.Get(testCtx, "brd_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/teams/current/sending-allowance", "brand_id=brd_1")
	if a.Remaining == nil || *a.Remaining != 2 || a.Daily.Basis != "free_plan" || !a.Monthly.HardLimit {
		t.Errorf("decoded %+v", a)
	}
	if len(a.Holds) != 1 || a.Holds[0].ImportID != "imp_1" || a.ComplaintRate.MinComplaints != 3 {
		t.Errorf("holds %+v", a.Holds)
	}
}

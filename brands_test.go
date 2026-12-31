package poststack

import "testing"

func TestBrandsGet(t *testing.T) {
	c, got := routeServer(t, `{"brand":{"id":3,"publicId":"brd_1","teamId":1,"name":"Acme","createdAt":"x","updatedAt":"y"}}`)
	res, err := c.Brands.Get(testCtx, "brd_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/brands/brd_1", "")
	if res.Brand == nil || res.Brand.PublicID != "brd_1" || res.Brand.Name != "Acme" {
		t.Errorf("decoded %+v", res.Brand)
	}
}

func TestSuppressionsImport(t *testing.T) {
	c, got := routeServer(t, `{"added":1,"skipped":0,"invalid":["x"]}`)
	res, err := c.Suppressions.Import(testCtx, []SuppressionImportEntry{{Email: "a@b.c", Reason: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/suppressions/import", "")
	if res.Added != 1 || len(res.Invalid) != 1 {
		t.Errorf("decoded %+v", res)
	}
}

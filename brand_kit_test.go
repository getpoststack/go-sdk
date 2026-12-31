package poststack

import "testing"

func TestBrandKitAndAssets(t *testing.T) {
	c, got := routeServer(t, `{"brandKit":{"source":"team","primaryColor":"#111111"},"asset":{"id":"ast_1"},"assets":[{"id":"ast_1"}],"total":1}`)
	kit, err := c.BrandKit.Get(testCtx, "brd_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/brand-kit", "brand_id=brd_1")
	if kit.Source != "team" || kit.PrimaryColor != "#111111" {
		t.Errorf("decoded %+v", kit)
	}
	color := "#223344"
	if _, err := c.BrandKit.Update(testCtx, &UpdateBrandKitInput{PrimaryColor: &color, Clear: []string{"logo_asset_id"}}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PUT", "/brand-kit", "")
	body := got.bodyMap(t)
	if v, ok := body["logo_asset_id"]; !ok || v != nil || body["primary_color"] != color {
		t.Errorf("body = %v", got.body)
	}
	if _, err := c.Assets.List(testCtx, &ListAssetsParams{BrandID: "none", Limit: 10}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/assets", "brand_id=none&limit=10")
	if _, err := c.Assets.Upload(testCtx, &UploadAssetInput{File: []byte("\x89PNG"), FileName: "logo.png"}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/assets", "")
	if err := c.Assets.Delete(testCtx, "ast_1", true); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/assets/ast_1", "force=true")
}

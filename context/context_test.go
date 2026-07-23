package context_test

import (
	"testing"

	vctx "github.com/vormialabs/vormia-go-core/v2/context"
)

func TestWithValue(t *testing.T) {
	ctx := vctx.Background()
	ctx = vctx.WithValue(ctx, vctx.Key("user_id"), "42")
	if vctx.Value(ctx, vctx.Key("user_id")) != "42" {
		t.Fatal("Value mismatch")
	}
	if vctx.Value(ctx, vctx.Key("missing")) != nil {
		t.Fatal("missing should be nil")
	}
}

func TestValueBag(t *testing.T) {
	bag := vctx.NewValueBag()
	bag.Set("role", "admin")
	if bag.Get("role") != "admin" {
		t.Fatal("Get")
	}
	if bag.GetString("role", "") != "admin" {
		t.Fatal("GetString")
	}
	if bag.GetString("nope", "guest") != "guest" {
		t.Fatal("GetString default")
	}
	bag.Delete("role")
	if bag.Get("role") != nil {
		t.Fatal("Delete")
	}
}

func TestBagOnContext(t *testing.T) {
	bag := vctx.NewValueBag()
	bag.Set("request_id", "abc")
	ctx := vctx.WithBag(vctx.Background(), bag)

	got := vctx.BagFrom(ctx)
	if got == nil {
		t.Fatal("BagFrom nil")
	}
	if got.GetString("request_id", "") != "abc" {
		t.Fatal("request_id")
	}

	if vctx.BagFrom(vctx.Background()) != nil {
		t.Fatal("empty ctx should have no bag")
	}
}

func TestTODO(t *testing.T) {
	if vctx.TODO() == nil {
		t.Fatal("TODO")
	}
}

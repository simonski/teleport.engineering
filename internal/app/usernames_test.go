package app_test

import (
	"context"
	"testing"

	"teleport/internal/app"
	"teleport/internal/model"
)

func TestStoredUsernamesNormalizeAndSignInIgnoresCase(t *testing.T) {
	svc, token, db := fixtureWithStore(t)
	ctx := context.Background()
	if err := db.Update(ctx, func(st *model.State) (bool, error) {
		hash := st.Accounts["admin"].PasswordHash
		st.Accounts["canonical"] = model.Account{ID: "canonical", Username: "alice", PasswordHash: hash}
		st.Accounts["legacy"] = model.Account{ID: "legacy", Username: "Alice", PasswordHash: hash}
		st.Accounts["suffix"] = model.Account{ID: "suffix", Username: "alice-2", PasswordHash: hash}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.NormalizeStoredUsernames(ctx, db); err != nil {
		t.Fatal(err)
	}
	first, err := db.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.NormalizeStoredUsernames(ctx, db); err != nil {
		t.Fatal(err)
	}
	repeated, err := db.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first.Revision != repeated.Revision || repeated.Accounts["legacy"].Username != "alice-3" {
		t.Fatal("username normalization was not stable across retries")
	}
	for _, tc := range []struct{ input, id, username string }{
		{"ADMIN", "admin", "admin"},
		{"ALIce", "canonical", "alice"},
		{"Alice-2", "suffix", "alice-2"},
		{"ALICE-3", "legacy", "alice-3"},
	} {
		result := call(t, svc, "", "login", map[string]string{"username": tc.input, "password": "password"}).(app.LoginResult)
		if result.Account.ID != tc.id || result.Account.Username != tc.username {
			t.Fatalf("sign-in with %q returned the wrong identity", tc.input)
		}
	}
	account := call(t, svc, token, "getSession", struct{}{}).(map[string]any)["account"].(model.Account)
	if account.ID != "admin" || !account.Administrator {
		t.Fatal("normalization changed an existing session's authority")
	}
}

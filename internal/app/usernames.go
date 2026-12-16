package app

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/cases"
	"teleport/internal/model"
	"teleport/internal/store"
)

// NormalizeStoredUsernames upgrades display names without changing account IDs.
func NormalizeStoredUsernames(ctx context.Context, db *store.Store) error {
	return db.Update(ctx, func(st *model.State) (bool, error) {
		return normalizeUsernames(st), nil
	})
}

func normalizeUsernames(st *model.State) bool {
	fold := cases.Fold()
	ids := make([]string, 0, len(st.Accounts))
	for id := range st.Accounts {
		ids = append(ids, id)
	}
	// Reserve existing lowercase names first, including existing suffixes.
	sort.Slice(ids, func(i, j int) bool {
		a, b := st.Accounts[ids[i]].Username, st.Accounts[ids[j]].Username
		aLower, bLower := strings.ToLower(a) == a, strings.ToLower(b) == b
		if aLower != bLower {
			return aLower
		}
		return ids[i] < ids[j]
	})
	used := make(map[string]bool, len(ids))
	changed := false
	for _, id := range ids {
		account := st.Accounts[id]
		name := availableUsername(account.Username, used, fold)
		used[fold.String(name)] = true
		if name != account.Username {
			account.Username = name
			st.Accounts[id] = account
			changed = true
		}
	}
	return changed
}

func availableUsername(base string, used map[string]bool, fold cases.Caser) string {
	base = strings.ToLower(base)
	name := base
	for suffix := 2; used[fold.String(name)]; suffix++ {
		name = base + "-" + strconv.Itoa(suffix)
	}
	return name
}

func passwordAccount(st *model.State, username string) (model.Account, bool) {
	fold := cases.Fold()
	key := fold.String(username)
	var match model.Account
	for _, account := range st.Accounts {
		if account.PasswordHash != "" && fold.String(account.Username) == key {
			if match.ID != "" {
				return model.Account{}, false
			}
			match = account
		}
	}
	return match, match.ID != ""
}

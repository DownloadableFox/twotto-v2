package permissions

import (
	"context"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestService(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(&Permission{}); err != nil {
		t.Fatal(err)
	}

	s := NewPermissionService(NewPermissionRepository(db))
	ctx := context.Background()

	const guild, role = "111111111111111111", "222222222222222222"

	check := func(perm string, want bool) {
		t.Helper()
		got, err := s.Has(ctx, guild, []string{role}, perm)
		if err != nil || got != want {
			t.Errorf("Has(%q) = %v, %v", perm, got, err)
		}
	}

	grant := func() {
		t.Helper()
		if err := s.Grant(ctx, guild, role, "a.*"); err != nil {
			t.Fatal(err)
		}
	}

	grant()
	grant() // duplicate is fine
	check("a.b.c", true)
	check("a", false)
	check("ab.c", false)
	check("*", false)

	if err := s.Revoke(ctx, guild, role, "A.*"); err != nil {
		t.Fatal(err)
	}

	check("a.b", false)
	grant() // re-grant after revoke
	check("a.b", true)

	if s.Grant(ctx, guild, role, "a..b") == nil {
		t.Error("invalid permission accepted")
	}
}

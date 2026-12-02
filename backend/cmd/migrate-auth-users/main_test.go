package main

import "testing"

func TestBuildPlanPreservesIDsAndBuildsReferralPaths(t *testing.T) {
	legacy := []legacyUser{
		{ID: 10, OpenID: "openid-10", Status: "active"},
		{ID: 11, OpenID: "openid-11", ParentID: 10, Status: "active"},
	}
	plan, err := buildPlan(legacy, nil, map[int64]string{}, map[int64]bool{}, 123)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.users) != 2 || plan.users[0].ID != 10 || plan.users[1].ID != 11 {
		t.Fatalf("unexpected users to insert: %+v", plan.users)
	}
	if len(plan.distributions) != 2 || plan.distributions[0].Path != "10" || plan.distributions[1].Path != "10/11" {
		t.Fatalf("unexpected distributions: %+v", plan.distributions)
	}
	if plan.users[0].ReferralCode != "La" || plan.users[1].ReferralCode != "Lb" {
		t.Fatalf("fallback referral codes=%q,%q", plan.users[0].ReferralCode, plan.users[1].ReferralCode)
	}
	if len(plan.walletUserIDs) != 2 {
		t.Fatalf("wallet users=%v", plan.walletUserIDs)
	}
}

func TestBuildPlanRejectsIdentityConflicts(t *testing.T) {
	cases := []struct {
		name      string
		legacy    []legacyUser
		canonical []canonicalUser
	}{
		{
			name:      "id owned by another openid",
			legacy:    []legacyUser{{ID: 1, OpenID: "legacy"}},
			canonical: []canonicalUser{{ID: 1, OpenID: "different"}},
		},
		{
			name:      "openid maps to another id",
			legacy:    []legacyUser{{ID: 1, OpenID: "same"}},
			canonical: []canonicalUser{{ID: 2, OpenID: "same"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := buildPlan(tc.legacy, tc.canonical, nil, nil, 100); err == nil {
				t.Fatal("expected identity conflict")
			}
		})
	}
}

func TestBuildPlanRejectsReferralCycleAndConflicts(t *testing.T) {
	cycle := []legacyUser{
		{ID: 1, OpenID: "one", ParentID: 2},
		{ID: 2, OpenID: "two", ParentID: 1},
	}
	if _, err := buildPlan(cycle, nil, nil, nil, 100); err == nil {
		t.Fatal("expected referral cycle to fail preflight")
	}

	legacy := []legacyUser{{ID: 5, OpenID: "five", ReferralCode: "taken"}}
	canonical := []canonicalUser{{ID: 8, OpenID: "eight", ReferralCode: "taken"}}
	if _, err := buildPlan(legacy, canonical, nil, nil, 100); err == nil {
		t.Fatal("expected duplicate referral code to fail preflight")
	}
}

func TestBuildPlanUsesExistingCanonicalParentChain(t *testing.T) {
	legacy := []legacyUser{{ID: 8, OpenID: "legacy-child", ParentID: 7, Status: "active"}}
	canonical := []canonicalUser{{ID: 6, OpenID: "root"}, {ID: 7, OpenID: "parent", ParentID: 6}}
	plan, err := buildPlan(legacy, canonical, map[int64]string{}, map[int64]bool{}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.distributions) != 1 || plan.distributions[0].Path != "6/7/8" || plan.distributions[0].Referrer != 7 {
		t.Fatalf("distribution=%+v", plan.distributions)
	}
}

func TestBuildPlanRejectsMissingParent(t *testing.T) {
	legacy := []legacyUser{{ID: 8, OpenID: "orphan", ParentID: 7}}
	if _, err := buildPlan(legacy, nil, nil, nil, 100); err == nil {
		t.Fatal("expected missing parent to fail preflight")
	}
}

func TestBuildPlanLeavesExistingCanonicalRowsUnchanged(t *testing.T) {
	legacy := []legacyUser{{ID: 3, OpenID: "same", ParentID: 0, Status: "active"}}
	canonical := []canonicalUser{{ID: 3, OpenID: "same", ReferralCode: "existing"}}
	plan, err := buildPlan(legacy, canonical, map[int64]string{3: "3"}, map[int64]bool{3: true}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.users)+len(plan.distributions)+len(plan.walletUserIDs) != 0 {
		t.Fatalf("existing canonical data should be preserved: %+v", plan)
	}
}

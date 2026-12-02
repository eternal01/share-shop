// Command migrate-auth-users aligns legacy auth_users identities into the
// user-service tables. It defaults to a read-only dry run; use --apply and
// --confirm-schema=share_shop only after reviewing the report and backing up DB.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type legacyUser struct {
	ID           int64
	OpenID       string
	Mobile       string
	Nickname     string
	ParentID     int64
	Level        int
	ReferralCode string
	Status       string
	CreatedAt    int64
	UpdatedAt    int64
	DeletedAt    int64
}

type canonicalUser struct {
	ID           int64
	OpenID       string
	ParentID     int64
	ReferralCode string
}

type distribution struct {
	UserID    int64
	Referrer  int64
	Level     int
	Path      string
	CreatedAt int64
	UpdatedAt int64
	DeletedAt int64
}

type migrationPlan struct {
	users         []legacyUser
	distributions []distribution
	walletUserIDs []int64
}

func main() {
	dsn := flag.String("dsn", os.Getenv("MYSQL_DSN"), "MySQL DSN (defaults to MYSQL_DSN)")
	apply := flag.Bool("apply", false, "apply the planned data changes; default is read-only dry run")
	confirmSchema := flag.String("confirm-schema", "", "required with --apply; must match the connected schema name")
	timeoutValue := flag.String("timeout", "30m", "database operation timeout")
	flag.Parse()
	if strings.TrimSpace(*dsn) == "" {
		log.Fatal("provide --dsn or MYSQL_DSN")
	}

	timeout, err := time.ParseDuration(*timeoutValue)
	if err != nil || timeout <= 0 {
		log.Fatalf("invalid --timeout %q", *timeoutValue)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	var schema string
	if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&schema); err != nil {
		log.Fatalf("read current schema: %v", err)
	}
	if *apply && (*confirmSchema == "" || *confirmSchema != schema) {
		log.Fatalf("refusing --apply: --confirm-schema must exactly match current schema %q", schema)
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: !*apply})
	if err != nil {
		log.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback()

	authUsers, err := loadLegacyUsers(ctx, tx, "auth_users")
	if err != nil {
		log.Fatalf("load auth users: %v", err)
	}
	users, err := loadCanonicalUsers(ctx, tx)
	if err != nil {
		log.Fatalf("load business users: %v", err)
	}
	distributionPaths, err := loadDistributionPaths(ctx, tx)
	if err != nil {
		log.Fatalf("load distribution paths: %v", err)
	}
	wallets, err := loadWalletIDs(ctx, tx)
	if err != nil {
		log.Fatalf("load wallets: %v", err)
	}
	plan, err := buildPlan(authUsers, users, distributionPaths, wallets, time.Now().Unix())
	if err != nil {
		log.Fatalf("preflight failed; no changes applied: %v", err)
	}
	fmt.Printf("schema=%s legacy_users=%d users_to_insert=%d distributions_to_insert=%d wallets_to_create=%d\n",
		schema, len(authUsers), len(plan.users), len(plan.distributions), len(plan.walletUserIDs))
	if !*apply {
		fmt.Println("dry run only; no changes applied. Review report, back up the database, then rerun with --apply --confirm-schema=<schema>.")
		return
	}
	if err := applyPlan(ctx, tx, plan); err != nil {
		log.Fatalf("migration failed and transaction rolled back: %v", err)
	}
	if err := tx.Commit(); err != nil {
		log.Fatalf("commit migration: %v", err)
	}
	fmt.Println("legacy auth identities aligned successfully")
}

func loadLegacyUsers(ctx context.Context, tx *sql.Tx, table string) ([]legacyUser, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at FROM "+table+" ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []legacyUser
	for rows.Next() {
		var u legacyUser
		if err := rows.Scan(&u.ID, &u.OpenID, &u.Mobile, &u.Nickname, &u.ParentID, &u.Level, &u.ReferralCode, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func loadCanonicalUsers(ctx context.Context, tx *sql.Tx) ([]canonicalUser, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, openid, parent_id, referral_code FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []canonicalUser
	for rows.Next() {
		var u canonicalUser
		if err := rows.Scan(&u.ID, &u.OpenID, &u.ParentID, &u.ReferralCode); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func loadDistributionPaths(ctx context.Context, tx *sql.Tx) (map[int64]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT user_id, path FROM user_distributions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]string)
	for rows.Next() {
		var id int64
		var path string
		if err := rows.Scan(&id, &path); err != nil {
			return nil, err
		}
		out[id] = path
	}
	return out, rows.Err()
}

func loadWalletIDs(ctx context.Context, tx *sql.Tx) (map[int64]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT user_id FROM user_wallets")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func buildPlan(legacy []legacyUser, canonical []canonicalUser, paths map[int64]string, wallets map[int64]bool, now int64) (migrationPlan, error) {
	plan := migrationPlan{}
	legacyByID := make(map[int64]legacyUser, len(legacy))
	legacyByOpenID := make(map[string]int64, len(legacy))
	canonicalByID := make(map[int64]canonicalUser, len(canonical))
	canonicalByOpenID := make(map[string]canonicalUser, len(canonical))
	canonicalReferral := make(map[string]int64, len(canonical))
	for _, u := range legacy {
		if u.ID <= 0 || strings.TrimSpace(u.OpenID) == "" {
			return plan, fmt.Errorf("legacy user has invalid id/openid (id=%d)", u.ID)
		}
		if _, ok := legacyByID[u.ID]; ok {
			return plan, fmt.Errorf("duplicate legacy user id %d", u.ID)
		}
		normalizedOpenID := strings.ToLower(u.OpenID)
		if priorID, ok := legacyByOpenID[normalizedOpenID]; ok {
			return plan, fmt.Errorf("legacy users %d and %d have collation-equivalent OpenIDs", priorID, u.ID)
		}
		legacyByOpenID[normalizedOpenID] = u.ID
		legacyByID[u.ID] = u
	}
	for _, u := range canonical {
		canonicalByID[u.ID] = u
		normalizedOpenID := strings.ToLower(u.OpenID)
		if prior, exists := canonicalByOpenID[normalizedOpenID]; exists && prior.ID != u.ID {
			return plan, fmt.Errorf("business users %d and %d have collation-equivalent OpenIDs", prior.ID, u.ID)
		}
		canonicalByOpenID[normalizedOpenID] = u
		if code := strings.TrimSpace(u.ReferralCode); code != "" {
			canonicalReferral[strings.ToLower(code)] = u.ID
		}
	}

	pendingReferral := make(map[string]int64)
	for _, u := range legacy {
		byID, idExists := canonicalByID[u.ID]
		byOpenID, openIDExists := canonicalByOpenID[strings.ToLower(u.OpenID)]
		if openIDExists && byOpenID.OpenID != u.OpenID {
			return plan, fmt.Errorf("legacy user %d OpenID differs only by collation from business user %d; manual reconciliation required", u.ID, byOpenID.ID)
		}
		if idExists && byID.OpenID != u.OpenID {
			return plan, fmt.Errorf("user ID %d is already owned by a different OpenID", u.ID)
		}
		if openIDExists && byOpenID.ID != u.ID {
			return plan, fmt.Errorf("OpenID for legacy user %d already maps to business user %d; manual identity reconciliation required", u.ID, byOpenID.ID)
		}
		if !idExists {
			code := strings.TrimSpace(u.ReferralCode)
			if code == "" {
				code = "L" + strconv.FormatInt(u.ID, 36)
			}
			if owner, exists := canonicalReferral[strings.ToLower(code)]; exists {
				return plan, fmt.Errorf("legacy user %d referral code conflicts with business user %d", u.ID, owner)
			}
			if owner, exists := pendingReferral[strings.ToLower(code)]; exists {
				return plan, fmt.Errorf("legacy users %d and %d share referral code %q", owner, u.ID, code)
			}
			pendingReferral[strings.ToLower(code)] = u.ID
			u.ReferralCode = code
			if u.Status == "" || u.DeletedAt > 0 {
				u.Status = "disabled"
			}
			if u.CreatedAt == 0 {
				u.CreatedAt = now
			}
			if u.UpdatedAt == 0 {
				u.UpdatedAt = u.CreatedAt
			}
			plan.users = append(plan.users, u)
		}
		if !wallets[u.ID] {
			plan.walletUserIDs = append(plan.walletUserIDs, u.ID)
		}
		if paths[u.ID] == "" {
			path, err := pathFor(u.ID, legacyByID, canonicalByID, paths, make(map[int64]bool), make(map[int64]string))
			if err != nil {
				return plan, err
			}
			level := strings.Count(path, "/")
			if level > 3 {
				level = 3
			}
			referrerID := u.ParentID
			if existing, ok := canonicalByID[u.ID]; ok {
				referrerID = existing.ParentID
			}
			created := u.CreatedAt
			if created == 0 {
				created = now
			}
			updated := u.UpdatedAt
			if updated == 0 {
				updated = created
			}
			plan.distributions = append(plan.distributions, distribution{
				UserID: u.ID, Referrer: referrerID, Level: level, Path: path,
				CreatedAt: created, UpdatedAt: updated, DeletedAt: u.DeletedAt,
			})
		}
	}
	return plan, nil
}

func pathFor(id int64, legacy map[int64]legacyUser, canonical map[int64]canonicalUser, paths map[int64]string, visiting map[int64]bool, memo map[int64]string) (string, error) {
	if path := paths[id]; path != "" {
		return path, nil
	}
	if path := memo[id]; path != "" {
		return path, nil
	}
	if visiting[id] {
		return "", fmt.Errorf("referral cycle detected at user %d", id)
	}
	u, isLegacy := legacy[id]
	canonicalUser, isCanonical := canonical[id]
	if !isLegacy && !isCanonical {
		return "", fmt.Errorf("referral parent %d is missing", id)
	}
	parentID := u.ParentID
	if isCanonical {
		parentID = canonicalUser.ParentID
	}
	visiting[id] = true
	defer delete(visiting, id)
	path := strconv.FormatInt(id, 10)
	if parentID != 0 {
		parentPath, err := pathFor(parentID, legacy, canonical, paths, visiting, memo)
		if err != nil {
			return "", fmt.Errorf("user %d referral path: %w", id, err)
		}
		path = parentPath + "/" + path
	}
	if len(path) > 255 {
		return "", fmt.Errorf("distribution path for user %d exceeds 255 bytes", id)
	}
	memo[id] = path
	return path, nil
}

func applyPlan(ctx context.Context, tx *sql.Tx, plan migrationPlan) error {
	for _, u := range plan.users {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO users (id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			u.ID, u.OpenID, u.Mobile, u.Nickname, u.ParentID, u.Level, u.ReferralCode, u.Status, u.CreatedAt, u.UpdatedAt, u.DeletedAt,
		)
		if err != nil {
			return fmt.Errorf("insert business user %d: %w", u.ID, err)
		}
	}
	for _, d := range plan.distributions {
		_, err := tx.ExecContext(ctx,
			"INSERT INTO user_distributions (user_id, referrer_id, level, path, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			d.UserID, d.Referrer, d.Level, d.Path, d.CreatedAt, d.UpdatedAt, d.DeletedAt,
		)
		if err != nil {
			return fmt.Errorf("insert distribution for user %d: %w", d.UserID, err)
		}
	}
	for _, userID := range plan.walletUserIDs {
		_, err := tx.ExecContext(ctx,
			"INSERT IGNORE INTO user_wallets (user_id, points, balance, currency, created_at, updated_at) VALUES (?, 0, 0, 'CNY', UNIX_TIMESTAMP(), UNIX_TIMESTAMP())",
			userID,
		)
		if err != nil {
			return fmt.Errorf("create wallet for user %d: %w", userID, err)
		}
	}
	return nil
}

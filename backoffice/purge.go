package backoffice

import (
	"context"
	"fmt"
	"time"

	"github.com/AltSoyuz/lib/audit"
	"github.com/AltSoyuz/lib/logger"
)

// How long the IP address and the device of a sign-in are kept: with its session, after it ends; in the audit log.
// A code is kept past the window its wrong tries are counted over (codeFailureWindow).
const (
	sessionKeep = 30 * 24 * time.Hour
	codeKeep    = 24 * time.Hour
	signInKeep  = 365 * 24 * time.Hour
	purgeEvery  = 24 * time.Hour
)

// Purge deletes now, then once a day until ctx ends, what the sign-ins leave behind: a session 30 days after its end,
// a code a day after it expires, a signed_in line of the audit log after a year. The last session of an account stays,
// without its IP address nor its device: it says when the account was last seen. The other lines of the audit log are
// the app's to keep. A failed run is logged and the next day runs again.
func (b *Backoffice) Purge(ctx context.Context) {
	run := func() {
		if err := b.purge(ctx, time.Now().UTC()); err != nil {
			logger.Error("sign_in_purge_error", "err", err)
		}
	}
	run()
	go func() {
		ticker := time.NewTicker(purgeEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

func (b *Backoffice) purge(ctx context.Context, now time.Time) error {
	exec := func(what, query string, args ...any) (int64, error) {
		res, err := b.cfg.DB.ExecContext(ctx, query, args...)
		if err != nil {
			return 0, fmt.Errorf("cannot purge the %s: %w", what, err)
		}
		return res.RowsAffected()
	}
	cut := now.Add(-sessionKeep).Format(time.RFC3339)
	ended, err := exec("sessions", `DELETE FROM sessions WHERE (expires_at < ? OR revoked_at < ?) AND (impersonator_id IS NOT NULL OR EXISTS (
		SELECT 1 FROM sessions later WHERE later.user_id = sessions.user_id AND later.impersonator_id IS NULL
		AND (later.last_seen_at, later.id) > (sessions.last_seen_at, sessions.id)))`, cut, cut)
	if err != nil {
		return err
	}
	blanked, err := exec("addresses of the last sessions", `UPDATE sessions SET ip = '', user_agent = ''
		WHERE (expires_at < ? OR revoked_at < ?) AND (ip <> '' OR user_agent <> '')`, cut, cut)
	if err != nil {
		return err
	}
	codes, err := exec("codes", `DELETE FROM magic_links WHERE expires_at < ?`, now.Add(-codeKeep).Format(time.RFC3339))
	if err != nil {
		return err
	}
	lines, err := exec("sign-ins of the audit log", `DELETE FROM audit_events WHERE action = ? AND at < ?`, audit.SignedIn, now.Add(-signInKeep).Format(audit.Layout))
	if err != nil {
		return err
	}
	logger.Info("sign_ins_purged", "sessions", ended, "last_sessions_blanked", blanked, "codes", codes, "audit_lines", lines)
	return nil
}

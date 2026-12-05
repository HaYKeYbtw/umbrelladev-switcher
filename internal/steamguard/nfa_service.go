package steamguard

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"TcNo-Acc-Switcher/internal/steamguard/protocol"
	"TcNo-Acc-Switcher/internal/steamguard/registry"
	"TcNo-Acc-Switcher/internal/steamguard/sessionrefresh"
	"TcNo-Acc-Switcher/internal/steamguard/vault"
	"TcNo-Acc-Switcher/internal/steamguard/vaultrecord"
)

// NFA ("non-full-access") sharing: hand a friend temporary web access to one of
// your own Steam accounts without giving up the password or email, and cut that
// access off again on demand.
//
// Three moving parts, all built on tokens the app already stores:
//   - Share  mints a short-lived web access token and returns the
//     steamLoginSecure cookie value. Steam expires it on its own after ~24h.
//   - Break  rotates the account's refresh token (RenewalAllow). Every access
//     token minted from the old refresh token dies with it, so a cookie you
//     shared earlier stops working the moment you break it.
//   - Export/Import move the refresh token itself, for a full hand-over.
//
// Share, Break and Export are restricted to login-only (imported) accounts. An
// account that also stores an authenticator keeps secrets that a token rewrite
// here could clobber, and sharing an account you hold the authenticator for is
// not what NFA is for.

const nfaRequestTimeout = 20 * time.Second

// ErrNfaNotLoginOnly refuses NFA actions on an account that stores more than a
// session (a full authenticator), to protect its secrets.
var ErrNfaNotLoginOnly = errors.New("NFA sharing is only for imported login-only accounts")

// ErrNfaNoRefreshToken is returned when the account has no refresh token to
// share, break or export.
var ErrNfaNoRefreshToken = errors.New("this account has no refresh token to share")

// NfaShareResult carries the shareable cookie and when Steam will expire it.
type NfaShareResult struct {
	// LoginCookie is the steamLoginSecure value: "<steamid>||<access_token>".
	LoginCookie string `json:"loginCookie"`
	// ExpiresUnix is the access token's expiry (Unix seconds), 0 if unknown.
	ExpiresUnix int64 `json:"expiresUnix"`
}

// NfaBreakResult reports a completed rotation.
type NfaBreakResult struct {
	// CapabilityRefreshRequired is always true on success: the vault write
	// rotated its generation, so the caller must take a fresh capability.
	CapabilityRefreshRequired bool `json:"capabilityRefreshRequired"`
}

// NfaImportResult reports one imported account.
type NfaImportResult struct {
	SteamID64   string `json:"steamId64"`
	AccountName string `json:"accountName"`
}

func (s *Service) nfaAuthClient() *protocol.AuthenticationClient {
	return protocol.NewAuthenticationClient(s.steamProtocol)
}

// requireLoginOnly confirms the account is a login-only record and returns its
// refresh token. The vault is already held by the caller.
func (s *Service) nfaRefreshToken(v *vault.Vault, accountID string) (string, error) {
	kind, _, err := recordKindForSteamID(v, accountID)
	if err != nil {
		return "", err
	}
	if kind != vaultrecord.KindLoginOnly {
		return "", ErrNfaNotLoginOnly
	}
	record, err := recordForSteamID64(v, accountID)
	if err != nil {
		return "", err
	}
	refresh := record.RefreshToken()
	record.destroy()
	if !validBearerBytes([]byte(refresh)) {
		return "", ErrNfaNoRefreshToken
	}
	return refresh, nil
}

// ShareNfaToken mints a short-lived web access token for the account and returns
// the steamLoginSecure cookie a friend can paste into a browser. It does not
// write to the vault: the stored refresh token is untouched, so sharing again
// later still works and Break still revokes everything at once.
func (s *Service) ShareNfaToken(accountID, token string) (NfaShareResult, error) {
	v, _, steamID, err := s.authorizeSteamFlow(accountID, token)
	if err != nil {
		return NfaShareResult{}, err
	}
	refresh, err := s.nfaRefreshToken(v, accountID)
	if err != nil {
		return NfaShareResult{}, err
	}

	ctx, finish, err := s.startBoundSteamOperation(accountID)
	if err != nil {
		return NfaShareResult{}, err
	}
	defer finish()

	// RenewalNone: issue a fresh access token and leave the refresh token alone.
	result, err := s.nfaAuthClient().GenerateAccessTokenForApp(ctx, protocol.GenerateAccessTokenRequest{
		SteamID:      steamID,
		RefreshToken: refresh,
		Renewal:      protocol.RenewalNone,
	}, nfaRequestTimeout)
	if err != nil {
		serviceLogger().Warn("NFA share could not mint an access token", "steamId64", accountID, "error", err)
		return NfaShareResult{}, err
	}
	if result.AccessToken == "" {
		return NfaShareResult{}, ErrRemoteSteamFailure
	}

	cookie := strconv.FormatUint(steamID, 10) + "||" + result.AccessToken
	var expires int64
	if exp, ok := sessionrefresh.AccessTokenExpiry(result.AccessToken); ok {
		expires = exp.Unix()
	}
	serviceLogger().Info("NFA access token shared", "steamId64", accountID)
	return NfaShareResult{LoginCookie: cookie, ExpiresUnix: expires}, nil
}

// BreakNfaTokens rotates the account's refresh token, which invalidates every
// access token minted from the old one. Any cookie shared earlier stops working.
func (s *Service) BreakNfaTokens(accountID, token string) (NfaBreakResult, error) {
	v, _, steamID, err := s.authorizeSteamFlow(accountID, token)
	if err != nil {
		return NfaBreakResult{}, err
	}
	refresh, err := s.nfaRefreshToken(v, accountID)
	if err != nil {
		return NfaBreakResult{}, err
	}

	ctx, finish, err := s.startBoundSteamOperation(accountID)
	if err != nil {
		return NfaBreakResult{}, err
	}
	defer finish()

	// RenewalAllow: Steam may hand back a new refresh token and kills the old one.
	result, err := s.nfaAuthClient().GenerateAccessTokenForApp(ctx, protocol.GenerateAccessTokenRequest{
		SteamID:      steamID,
		RefreshToken: refresh,
		Renewal:      protocol.RenewalAllow,
	}, nfaRequestTimeout)
	if err != nil {
		serviceLogger().Warn("NFA break could not rotate the refresh token", "steamId64", accountID, "error", err)
		return NfaBreakResult{}, err
	}
	if result.RefreshToken == "" {
		// No rotation means nothing was revoked; tell the caller plainly rather
		// than reporting a success that did not happen.
		return NfaBreakResult{}, ErrRemoteSteamFailure
	}

	accountName := ""
	if record, rerr := recordForSteamID64(v, accountID); rerr == nil {
		accountName = record.AccountName()
		record.destroy()
	}
	access := result.AccessToken
	if access == "" {
		access = refresh // keep a non-empty access field; a stale value is harmless
	}
	if perr := putLoginOnlyRecord(v, steamID, []byte(accountName), []byte(access), []byte(result.RefreshToken)); perr != nil {
		serviceLogger().Warn("NFA break rotated the token but could not save it", "steamId64", accountID, "error", perr)
		return NfaBreakResult{}, perr
	}
	serviceLogger().Info("NFA tokens broken (refresh token rotated)", "steamId64", accountID)
	return NfaBreakResult{CapabilityRefreshRequired: true}, nil
}

// ExportNfaToken returns the account's refresh token for a full hand-over. It is
// gated behind the same modal authorization as other sensitive views; the caller
// is responsible for how the token is then shared.
func (s *Service) ExportNfaToken(accountID, token string) (string, error) {
	accountID = strings.TrimSpace(accountID)
	if accountID == "" {
		return "", ErrAccountNotFound
	}
	s.mu.Lock()
	v, err := s.requireVaultLocked()
	if err == nil {
		err = s.authorizeModalLocked(v, accountID, token)
	}
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	refresh, err := s.nfaRefreshToken(v, accountID)
	if err != nil {
		return "", err
	}
	serviceLogger().Info("NFA refresh token exported", "steamId64", accountID)
	return refresh, nil
}

// ImportNfaToken adds an account from a refresh token alone (no password, no
// email): a login-only record, same shape as "Login only" import. rememberForSession
// mirrors the maFile import flow.
func (s *Service) ImportNfaToken(refreshToken, password string, rememberForSession bool) (NfaImportResult, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if !validBearerBytes([]byte(refreshToken)) {
		return NfaImportResult{}, ErrInvalidRefreshToken
	}
	steamID, err := steamIDFromJWT(refreshToken)
	if err != nil {
		return NfaImportResult{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	enabled, err := s.featureEnabledLocked()
	if err != nil {
		return NfaImportResult{}, err
	}
	if !enabled {
		return NfaImportResult{}, ErrFeatureDisabled
	}
	settings, err := LoadSettings()
	if err != nil {
		return NfaImportResult{}, err
	}
	v, err := s.requireVaultLocked()
	if err != nil {
		return NfaImportResult{}, err
	}
	rememberForSession = rememberForSession || settings.RememberPasswordForSession
	if v.IsLocked() {
		if err := s.unlockVaultLocked(v, password, rememberForSession); err != nil {
			return NfaImportResult{}, err
		}
	} else if rememberForSession {
		if err := v.SetLeaseMode(vault.ProcessLease); err != nil {
			return NfaImportResult{}, err
		}
	}

	// Validate the token and get a live access token in one call. RenewalNone
	// leaves the imported refresh token intact.
	ctx, finish, err := s.startBoundSteamOperation(strconv.FormatUint(steamID, 10))
	if err != nil {
		return NfaImportResult{}, err
	}
	defer finish()
	result, err := s.nfaAuthClient().GenerateAccessTokenForApp(ctx, protocol.GenerateAccessTokenRequest{
		SteamID:      steamID,
		RefreshToken: refreshToken,
		Renewal:      protocol.RenewalNone,
	}, nfaRequestTimeout)
	if err != nil {
		return NfaImportResult{}, err
	}
	if result.AccessToken == "" {
		return NfaImportResult{}, ErrInvalidRefreshToken
	}

	if err := putLoginOnlyRecord(v, steamID, nil, []byte(result.AccessToken), []byte(refreshToken)); err != nil {
		return NfaImportResult{}, err
	}
	steamID64 := strconv.FormatUint(steamID, 10)
	if err := registry.Upsert(steamID64, registry.StateLoginOnly); err != nil {
		return NfaImportResult{}, err
	}
	s.rememberSteamAccount(steamID64, "")
	s.signalSteamDataRefresh(true)
	serviceLogger().Info("NFA account imported from a refresh token", "steamId64", steamID64)
	return NfaImportResult{SteamID64: steamID64}, nil
}

// ErrInvalidRefreshToken marks a token that is not a usable Steam refresh JWT.
var ErrInvalidRefreshToken = errors.New("that is not a valid Steam refresh token")

// ErrRemoteSteamFailure is a generic remote failure that leaks no token details.
var ErrRemoteSteamFailure = errors.New("Steam could not complete the request")

// steamIDFromJWT reads the "sub" claim (the SteamID64) out of a Steam token's
// JWT payload. It verifies nothing: the token is handed straight to Steam, which
// is the real check.
func steamIDFromJWT(tokenStr string) (uint64, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidRefreshToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidRefreshToken
	}
	var claims struct {
		Sub string `json:"sub"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return 0, ErrInvalidRefreshToken
	}
	steamID, err := strconv.ParseUint(strings.TrimSpace(claims.Sub), 10, 64)
	if err != nil || steamID == 0 {
		return 0, ErrInvalidRefreshToken
	}
	return steamID, nil
}

package zabbix

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const authCleanupTimeout = 5 * time.Second

type credentialKind uint8

const (
	credentialNone credentialKind = iota
	credentialAPI
	credentialSession
)

type credentials struct {
	kind  credentialKind
	token string
}

// SetAPIToken installs an unverified API token and supersedes pending
// authentication operations. It does not revoke previously installed credentials.
func (c *Client) SetAPIToken(token string) error {
	return c.setCredentials(credentialAPI, token)
}

// SetSessionToken installs an unverified session token and supersedes pending
// authentication operations. It does not revoke previously installed credentials.
func (c *Client) SetSessionToken(token string) error {
	return c.setCredentials(credentialSession, token)
}

func (c *Client) setCredentials(kind credentialKind, token string) error {
	if err := validateToken(token); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++
	c.installCredentialsLocked(credentials{kind: kind, token: token})
	return nil
}

// ClearCredentials forgets local credentials and supersedes pending
// authentication operations. Use Logout to invalidate a session on the server.
func (c *Client) ClearCredentials() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++
	c.installCredentialsLocked(credentials{})
}

// HasCredentials reports local credential presence, not server-side validity.
func (c *Client) HasCredentials() bool {
	state, _ := c.authSnapshot()
	return state.kind != credentialNone
}

func (c *Client) authSnapshot() (credentials, uint64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.credentials, c.installed
}

// Reservations order login attempts. A pending login can outlive a successful
// logout, so clearing and then replacing the session need distinct versions.
func (c *Client) installCredentialsLocked(next credentials) {
	c.credentials = next
	c.installed++
}

type credentialKey struct{ client *Client }

// bindCredentials pins a composite operation to one installed generation.
// Bindings are client-specific and carry only a version, never a bearer token.
func (c *Client) bindCredentials(ctx context.Context) context.Context {
	key := credentialKey{client: c}
	if ctx.Value(key) != nil {
		return ctx
	}
	_, version := c.authSnapshot()
	return context.WithValue(ctx, key, version)
}

func (c *Client) checkCredentials(ctx context.Context) error {
	_, err := c.requestCredentials(ctx, "")
	return err
}

func (c *Client) requestCredentials(ctx context.Context, method string) (credentials, error) {
	expected, bound := ctx.Value(credentialKey{client: c}).(uint64)
	state, version := c.authSnapshot()
	if bound && expected != version {
		return credentials{}, requestError(method, ErrorKindAuthentication, AuthenticationErrorStateChanged)
	}
	return state, nil
}

func validateToken(token string) error {
	if strings.TrimSpace(token) == "" {
		return ValidationError("credential token must not be blank")
	}
	for i := range len(token) {
		if token[i] <= 0x20 || token[i] == 0x7f {
			return ValidationError("credential token contains whitespace or control characters")
		}
	}
	return nil
}

// Session describes the authenticated user returned by user.login with userData.
// https://www.zabbix.com/documentation/7.4/en/manual/api/reference/user/login
type Session struct {
	User
	Type          int    `json:"type"`
	UserIP        string `json:"userip"`
	MFAID         MFAID  `json:"mfaid"`
	Deprovisioned bool   `json:"deprovisioned"`
	AuthType      int    `json:"auth_type"`
	SessionID     string `json:"sessionid"`
	Secret        string `json:"secret"`
}

// UnmarshalJSON accepts the numeric MFA identifier returned in session data
// and the decimal string representation used elsewhere. Zero means no MFA.
func (s *Session) UnmarshalJSON(data []byte) error {
	// Session data embeds User. Reject duplicate identity and credential fields
	// before decoding the remaining projection.
	if err := decodeProtocolObject(data, map[string]any{
		"userid": new(ignoredExtension), "mfaid": new(ignoredExtension), "sessionid": new(ignoredExtension), "secret": new(ignoredExtension),
	}); err != nil {
		return err
	}
	type session Session
	var wire struct {
		session
		MFAID json.Number `json:"mfaid"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	id := wire.MFAID.String()
	if id != "" && id != "0" && !positiveDecimalID(id) {
		return errors.New("invalid session mfa id")
	}
	wire.session.MFAID = MFAID(id)
	*s = Session(wire.session)
	return nil
}

type loginParams struct {
	Username string `json:"username"`
	Password string `json:"password"`
	UserData bool   `json:"userData,omitempty"`
}

// Login authenticates without sending existing credentials and installs the new
// session. Existing credentials remain usable until login succeeds. A newer
// authentication operation or credential setter supersedes this operation;
// an orphaned successful session is logged out with a bounded cleanup context.
// Cleanup skips IDs already installed at login start or cleanup time.
// Call Logout first if a previously installed session must be revoked.
func (c *Client) Login(ctx context.Context, username, password string) error {
	_, err := c.login(ctx, username, password, false)
	return err
}

// LoginWithUserData logs in and returns the full session. It has the same
// credential replacement and concurrency behavior as Login. If user-data
// decoding fails after a valid session ID is returned, the same bounded
// cleanup applies and existing credentials are preserved.
func (c *Client) LoginWithUserData(ctx context.Context, username, password string) (*Session, error) {
	return c.login(ctx, username, password, true)
}

func (c *Client) login(ctx context.Context, username, password string, userData bool) (*Session, error) {
	if err := c.checkRequest(ctx, "user.login"); err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.generation++
	generation := c.generation
	previous := c.credentials.token
	c.mu.Unlock()

	params := loginParams{Username: username, Password: password, UserData: userData}
	var raw json.RawMessage
	if err := c.do(ctx, "user.login", params, &raw, false); err != nil {
		return nil, err
	}
	var sessionID string
	if userData {
		// Recover the session independently of the user fields so a failed full
		// decode can still clean up the session created by this login.
		if err := decodeProtocolObject(raw, map[string]any{"sessionid": &sessionID}); err != nil {
			return nil, resultError("user.login", err)
		}
	} else if err := json.Unmarshal(raw, &sessionID); err != nil {
		return nil, requestError("user.login", ErrorKindDecode, err)
	}
	if validateToken(sessionID) != nil {
		return nil, requestError("user.login", ErrorKindProtocol, errors.New("invalid session token in login response"))
	}
	session := &Session{SessionID: sessionID}
	if userData {
		err := json.Unmarshal(raw, session)
		if err == nil && !positiveDecimalID(session.UserID) {
			err = errResultIdentity
		}
		if err != nil {
			kind := ErrorKindDecode
			if errors.Is(err, errAmbiguousField) || errors.Is(err, errResultIdentity) {
				kind = ErrorKindProtocol
			}
			cleanupErr := c.cleanupSession(ctx, sessionID, previous)
			return nil, requestError("user.login", kind, errors.Join(err, cleanupErr))
		}
	}
	c.mu.Lock()
	if c.generation == generation {
		c.installCredentialsLocked(credentials{kind: credentialSession, token: session.SessionID})
		c.mu.Unlock()
		return session, nil
	}
	c.mu.Unlock()
	cleanupErr := c.cleanupSession(ctx, sessionID, previous)
	return nil, requestErrorAt("user.login", ErrorKindAuthentication, RequestStageResponse, errors.Join(AuthenticationErrorStateChanged, cleanupErr))
}

func (c *Client) cleanupSession(ctx context.Context, token, previous string) error {
	// A repeated session ID cannot establish ownership by this login.
	// A newer setter may also have installed it while the RPC was in flight.
	current, _ := c.authSnapshot()
	if token == previous || token == current.token {
		return nil
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), authCleanupTimeout)
	defer cancel()
	return c.logoutSession(cleanupCtx, token)
}

// Logout invalidates and clears the current session unless a new identity
// was installed in the meantime. A pending login can still succeed. API tokens
// return AuthenticationErrorSessionRequired without a request. With no credentials, Logout succeeds
// and supersedes any pending login. A false server result leaves credentials set.
func (c *Client) Logout(ctx context.Context) error {
	if err := c.checkRequest(ctx, "user.logout"); err != nil {
		return err
	}
	c.mu.Lock()
	if c.credentials.kind == credentialAPI {
		c.mu.Unlock()
		return requestError("user.logout", ErrorKindAuthentication, AuthenticationErrorSessionRequired)
	}
	c.generation++
	installed := c.installed
	state := c.credentials
	c.mu.Unlock()
	if state.kind == credentialNone {
		return nil
	}
	if err := c.logoutSession(ctx, state.token); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.installed != installed {
		return requestErrorAt("user.logout", ErrorKindAuthentication, RequestStageResponse, AuthenticationErrorStateChanged)
	}
	c.installCredentialsLocked(credentials{})
	return nil
}

func (c *Client) logoutSession(ctx context.Context, token string) error {
	var ok bool
	if err := c.doWithToken(ctx, "user.logout", []any{}, &ok, token, true); err != nil {
		return err
	}
	if !ok {
		return requestError("user.logout", ErrorKindProtocol, errors.New("logout result is not true"))
	}
	return nil
}

// checkRead also covers cancellation or credential replacement during the
// last response of a multi-request read.
func (c *Client) checkRead(ctx context.Context, method string) error {
	if err := c.checkRequest(ctx, method); err != nil {
		return err
	}
	_, err := c.requestCredentials(ctx, method)
	return err
}

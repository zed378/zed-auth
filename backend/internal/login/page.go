package login

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"rsc.io/qr"

	"github.com/zed378/zed-auth/backend/internal/mfa"
)

// The page itself.
//
// There is no JavaScript. Not "it degrades gracefully" — none at all, which is
// what makes `default-src 'none'` an achievable policy rather than an
// aspirational one, and what leaves no DOM sink for an injected value to reach.
// FR-1 asks for a page that works without script; this goes further because
// the stronger version is also the simpler one.
//
// The stylesheet is inline and whitelisted by its SHA-256 hash rather than by
// a nonce. A nonce is the usual choice and would be wrong here: it changes
// every response, and one of this page's acceptance criteria is that two
// failed logins produce byte-identical responses. A hash is a function of the
// stylesheet, so it is stable for a given organization's branding and varies
// only when the styling does — which is also a stricter policy, since a hash
// authorises one exact block of CSS and a nonce authorises whatever the server
// happened to put a nonce on.

// Page is everything the template renders.
//
// Nothing here comes from the query string. That is abuse case A-7's control
// and it is a property of this struct: there is no field an attacker could
// steer, because the only attacker-influenced value is Email, which the person
// typing it supplied themselves.
type Page struct {
	SocialProviders []SocialButton
	// AppName is the registered name of the application the user is signing
	// in to. It comes from the applications table, not from the request.
	AppName string

	Branding Branding

	// Style is the rendered stylesheet, and StyleHash is its CSP hash. Kept
	// as fields so the handler computes both once and the template cannot get
	// them out of step.
	Style     template.CSS
	StyleHash string

	CSRFToken string
	RequestID string

	// Email is re-rendered so a typo need not retype the address. The
	// password never is, on any path.
	Email string

	// Error is the form-level message. One of the constants below, never a
	// value assembled from the request.
	Error string

	// EmailError and PasswordError are field-level, and only ever set for a
	// field left empty — a lookup that happened cannot produce a field error,
	// because a field error is per-field and the credential answer must not be.
	EmailError    string
	PasswordError string

	ForgotPath string

	// RedirectOrigin is the origin of the redirect URI this sign-in will end
	// at — `scheme://host[:port]`, nothing more.
	//
	// It exists for the Content-Security-Policy, and it is not cosmetic.
	// Chrome applies `form-action` to the REDIRECT CHAIN a submission
	// produces, not only to the action URL. With `form-action 'self'` the
	// POST to /login is allowed, the service answers 302 to the client's
	// registered redirect URI, and the browser refuses to follow it — so no
	// sign-in can complete in any Chromium browser. The page simply sits
	// there with the fields still filled and one console message.
	//
	// Empty when the URI cannot be parsed, which leaves the policy at 'self'
	// and the flow broken — but broken closed, and only in a case that cannot
	// arise from a registration the service accepted.
	RedirectOrigin string
}

type SocialButton struct{ Name, Path string }

// The messages. Every credential failure uses the same one.
//
// A named constant rather than a literal at each call site, so the uniformity
// is visible in one place and a future edit that wants to be more helpful about
// one case has to change the constant that every case shares.
const (
	// MsgCredentials answers a wrong password, an unknown address, a locked
	// account, a deactivated account, and an account with no password set.
	// All five, deliberately: any distinction here is an answer to "does this
	// address have an account", which is docs/SECURITY/02 §12's enumeration
	// disclosure and the reason credential-stuffing lists are worth money.
	MsgCredentials = "Your email or password is incorrect."

	// MsgPasswordExpired is different, and may be: by the time it is shown the
	// password was correct, so the person reading it has already proved they
	// are the account holder. Telling them discloses nothing they did not just
	// demonstrate.
	MsgPasswordExpired = "Your password has expired and must be reset before you can sign in. " +
		"Please ask your organization's administrator to reset it."

	// MsgMethodNotAllowed is shown when an organization's
	// `allowed_login_methods` excludes passwords (P2-10).
	//
	// It says what is actually wrong, unlike MsgCredentials, and may: this is a
	// fact about the ORGANIZATION, which the person already knows they belong
	// to — they arrived through one of its applications. Hiding it behind
	// "incorrect email or password" would send somebody to reset a password
	// that was never going to work, which is a worse outcome than the
	// disclosure it avoids.
	MsgMethodNotAllowed = "Password sign-in is not available for this organization. " +
		"Please use the sign-in method your administrator has enabled."

	// MsgSessionProblem covers a missing or mismatched CSRF token. Usually a
	// tab left open overnight rather than an attack, and worded for the person
	// who will actually see it.
	MsgSessionProblem = "This page has been open for a while. Please try again."

	// The forced-enrolment step's copy (P3-07).
	//
	// It says WHY, because a user who has always signed in with a password and
	// is suddenly asked for more will otherwise assume something is broken. It
	// names the organization's decision rather than the service's, since that
	// is whose decision it is.
	MsgEnrolTitle = "Set up two-step verification"
	MsgEnrolLead  = "Your organization now requires a second step when you sign in. " +
		"Set it up once here and you will not be asked again."
	MsgEnrolQRLabel     = "Scan this QR code with your authenticator app"
	MsgEnrolQRHint      = "Open your authenticator app and scan this code to add your account."
	MsgEnrolSecretLabel = "If you cannot scan, enter this key in your app"
	MsgEnrolSecretHint  = "Copy this key into your authenticator app if you cannot scan the QR code."
	MsgEnrolCodeLabel   = "Enter the 6-digit code from your app"
	MsgEnrolSubmit      = "Confirm and sign in"
	MsgEnrolRefreshNote = "Enter the 6-digit code from the authenticator app you set up. " +
		"If you did not save the key, sign in again to start over."

	// MsgEnrolmentGone ends an enrolment that expired or ran out of attempts.
	MsgEnrolmentGone = "That took too long, or the code was wrong too many times. " +
		"Sign in again to start over."

	// MsgGraceWarning is shown to somebody inside the grace period.
	//
	// They ARE signed in — the grace is what stops a hard cutover — and this is
	// the only moment they will act on it, so it says what happens and when.
	MsgGraceWarning = "Your organization will soon require two-step verification. " +
		"Set it up in your account settings before %s, or you will be asked to set it up when you sign in."

	// The passkey step's copy (P3-05).
	//
	// MsgPasskeyUnsupported is shown only when the browser cannot do WebAuthn,
	// and it says what to do instead rather than what went wrong — card step 8
	// asks for a clear explanation, and "your browser does not support
	// WebAuthn" explains nothing to somebody who wants to sign in.
	MsgPasskeyLabel       = "Use a passkey or security key"
	MsgPasskeyHint        = "Sign in with the passkey, fingerprint reader or security key you registered."
	MsgPasskeyUnsupported = "This browser cannot use a passkey. Use another verification option below if available, or try a different browser."

	// MsgRecoveryLabel and MsgRecoveryHint are the recovery form's copy (P3-04).
	//
	// "One of your recovery codes" rather than "your backup code": the user was
	// given ten and told to keep them, and the plural is what makes the sentence
	// match the piece of paper they are holding.
	MsgRecoveryLabel = "Recovery code"
	MsgRecoveryHint  = "Lost your device? Enter one of the recovery codes you saved when you set up two-step verification. Each code works once."

	// MsgRecoveryUsed is shown after a recovery code completes a login.
	//
	// It is not an error and is not styled as one. It exists because the user
	// has just spent a credential they cannot get back, and the moment they will
	// act on that is now — not the next time they sign in.
	MsgRecoveryUsed = "You signed in with a recovery code, so that code has now been used."

	// MsgRecoveryLow warns when the remaining codes are running out (F-4).
	MsgRecoveryLow = "You are running low on recovery codes. Generate a new set from your account settings."

	// MsgRecoveryExhausted is the last one.
	//
	// Said plainly, because the consequence is specific and the user can still
	// act on it while they are signed in: without codes AND without the device,
	// the only path left is an administrator.
	MsgRecoveryExhausted = "That was your last recovery code. Generate a new set from your account settings. Without one, only an administrator can restore access."

	MsgEmailRequired    = "Enter your email address."
	MsgPasswordRequired = "Enter your password."

	// MsgRateLimited is shown when the attempt was refused before the password
	// was even looked at.
	//
	// It says something TRUE and specific, unlike every other refusal on this
	// page, and that is safe precisely because the counter is keyed on the
	// SUBMITTED ADDRESS rather than on a resolved user (P1-13). The counter
	// exists for an address with no account exactly as it does for a real one,
	// so this message tells an attacker only about their own behaviour - which
	// they already know, because they produced it.
	//
	// Being vague here would be worse than useless: a user told "your email or
	// password is incorrect" while actually in a cooldown will keep retrying,
	// which is both a worse experience and more load.
	MsgRateLimited = "Too many sign-in attempts. Please wait a few minutes and try again."

	// MsgWrongCode answers a wrong code AND a factor type the challenge has no
	// factor for (P3-03).
	//
	// Both, for the reason MsgCredentials covers five cases: the second is a
	// fact about what this user has ENROLLED, and a form that answered it
	// differently would let somebody probe the shape of an account they have a
	// password for but no code.
	//
	// It is more specific than MsgCredentials, and may be. By the time it is
	// read a password has been proven, so the person seeing it has already
	// demonstrated they are the account holder — telling them their code was
	// wrong discloses nothing they did not just establish, and telling them
	// anything vaguer would leave them retrying the password that was correct.
	MsgWrongCode = "That code is not correct. Check your authenticator app and try again."

	// MsgCodeRateLimited is the PER-USER bound (P3-03 step 2).
	//
	// Truthful and specific, on MsgRateLimited's reasoning: the counter is
	// keyed on a user whose password the reader has already proven, so it
	// describes only their own behaviour. A vague message here would be
	// actively harmful — somebody in a cooldown who is told "wrong code" will
	// keep typing correct codes and watching them fail.
	MsgCodeRateLimited = "Too many incorrect codes. Please wait a few minutes and try again."

	// MsgChallengeGone covers expired, spent, missing and never-was.
	//
	// One message for all four: the difference between them is a fact about a
	// login the reader may not own, and there is one way onward from every one
	// of them.
	MsgChallengeGone = "This sign-in step has expired or is no longer valid. Please sign in again."
)

// styleTemplate is the page's CSS.
//
// The token VALUES from docs/UI-UX/05 rather than an import of the console's
// stylesheet, for the reason DefaultAccent gives. `--color-accent` is the one
// value an organization may change, so it is the one substitution.
const styleTemplate = `
:root{
--color-bg-base:#f6f7f9;
--color-bg-surface:#ffffff;
--color-text-primary:#15181d;
--color-text-secondary:#586170;
--color-border:#828d9c;
--color-danger:#b42318;
--color-accent:%s;
}
*{box-sizing:border-box}
body{margin:0;background:var(--color-bg-base);color:var(--color-text-primary);
font:16px/1.5 ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{min-height:100vh;min-height:100dvh;display:grid;place-items:center;padding:24px}
.card{background:var(--color-bg-surface);border:1px solid var(--color-border);
border-radius:12px;padding:32px;width:100%%;max-width:24rem}
.mark{display:block;margin:0 0 24px;max-height:40px;max-width:100%%}
.org{margin:0 0 24px;font-weight:600;color:var(--color-text-secondary)}
h1{font-size:1.375rem;line-height:1.3;margin:0 0 24px}
h1,p{overflow-wrap:anywhere}
.alert{border:1px solid var(--color-danger);border-left-width:4px;border-radius:6px;
padding:12px 16px;margin:0 0 24px;color:var(--color-danger)}
.alert p{margin:0}
.alert:focus{outline:2px solid var(--color-accent);outline-offset:2px}
.field{margin:0 0 20px}
label,.label{display:block;margin:0 0 6px;font-weight:600;font-size:0.9375rem}
input[type=email],input[type=password],input[type=text]{display:block;width:100%%;padding:10px 12px;
font:inherit;color:inherit;background:var(--color-bg-surface);
border:1px solid var(--color-border);border-radius:6px}
input.mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;letter-spacing:0.04em}
input:focus-visible,button:focus-visible,a:focus-visible{outline:2px solid var(--color-accent);
outline-offset:2px}
.err{margin:6px 0 0;font-size:0.875rem;color:var(--color-danger)}
button{display:block;width:100%%;padding:11px 16px;font:inherit;font-weight:600;
color:#ffffff;background:var(--color-accent);border:1px solid var(--color-accent);
border-radius:6px;cursor:pointer}
button:disabled{opacity:0.65;cursor:not-allowed}
button.secondary{color:var(--color-text-primary);background:var(--color-bg-surface);border-color:var(--color-border)}
button.secondary:hover:not(:disabled){background:var(--color-bg-base)}
button.danger{background:var(--color-danger);border-color:var(--color-danger)}
.check{display:flex;align-items:center;gap:8px;font-weight:400;font-size:0.9375rem}
.check input{width:1rem;height:1rem;margin:0;accent-color:var(--color-accent)}
.foot{margin:20px 0 0;font-size:0.875rem;text-align:center}
.foot a{display:inline-flex;align-items:center;min-height:44px;padding:0 6px}
a{color:var(--color-accent)}
.note{margin:0 0 24px;color:var(--color-text-secondary)}
.signin input,.signin button,.signin .foot a{min-height:44px}
.signin .foot a{display:inline-flex;align-items:center}
.signin .alert,.signin .err{color:var(--color-text-primary)}
.signin .alert{border-color:var(--color-text-secondary)}
.signin .card{overflow-wrap:anywhere}
.field .note{margin:0 0 8px;font-size:0.875rem}
.mfa-alt{margin-top:24px;padding-top:20px;border-top:1px solid var(--color-border)}
.qr-wrap{display:inline-block;padding:12px;background:#ffffff;border:1px solid var(--color-border);border-radius:8px;margin:0 0 8px}
.qr{border-collapse:collapse;table-layout:fixed}
.qr td{width:5px;height:5px;padding:0;background:#ffffff}
.qr td.b{background:black}
#recovery-codes{list-style:none;padding:12px 16px;margin:0 0 24px;background:var(--color-bg-base);
border:1px solid var(--color-border);border-radius:6px;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px 16px}
#recovery-codes code{font:600 0.9375rem/1.4 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
@media (max-width:480px){
.signin main,body:not(.signin) main{padding:16px}
.signin .card{padding:24px}
body:not(.signin) .card{padding:24px 20px}
.qr td{width:4px;height:4px}
}
@media (max-width:400px){#recovery-codes{grid-template-columns:1fr}}
`

// renderStyle substitutes the accent and returns the stylesheet with its hash.
//
// The accent has already been through ValidateAccent, which admits only
// #rrggbb — so what is interpolated here cannot close the declaration and
// start another. That is stated as a comment because the safety lives in the
// validator rather than in this function, and a future edit that widened the
// validator would break this without touching it.
func renderStyle(accent string) (template.CSS, string) {
	if _, reason := ValidateAccent(accent); reason != "" {
		accent = DefaultAccent
	}

	css := fmt.Sprintf(styleTemplate, accent)
	sum := sha256.Sum256([]byte(css))
	return template.CSS(css), "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

// ContentSecurityPolicy is the policy for one rendering of the page.
//
// Built per page rather than set as a constant in middleware, because two of
// its directives depend on what the page actually contains: the style hash,
// and whether there is a logo to permit at all. An organization with no logo
// gets `img-src 'none'`, which is not a detail — it means the default page
// cannot be made to emit a request to anywhere.
func (p Page) ContentSecurityPolicy() string {
	img := "'none'"
	if p.Branding.LogoURL != "" {
		// https: rather than the logo's own origin. Narrower would be better,
		// but the value is per organization and a Content-Security-Policy
		// header that varies by tenant is one an intermediary can cache
		// against the wrong tenant.
		img = "https:"
	}

	return strings.Join([]string{
		// Nothing loads unless a directive below says so. Script is not
		// mentioned anywhere, so there is no script, ever.
		"default-src 'none'",
		"style-src '" + p.StyleHash + "'",
		"img-src " + img,
		// The form may post back to this service, and the browser may follow
		// the redirect that produces — to this application's REGISTERED
		// redirect origin and nowhere else.
		//
		// Without the second source, nothing works: Chrome enforces
		// `form-action` against the redirect chain, so `'self'` alone blocks
		// the 302 that ends every successful sign-in. Every test before
		// `P1-27` drove this page with curl, which has no CSP, so the page
		// passed every one of them and could not log anyone in.
		//
		// Without the FIRST source, an injected form action would exfiltrate
		// the password to another origin, and this is the one page where that
		// is the whole prize. The origin added here is the one the client
		// registered and that `P1-06` matched by exact string comparison — not
		// anything from this request.
		"form-action " + formAction(p.RedirectOrigin),
		// Clickjacking, in the modern spelling. X-Frame-Options is sent too:
		// they overlap, and the older header is the one some proxies and
		// embedded browsers still act on.
		"frame-ancestors 'none'",
		"base-uri 'none'",
	}, "; ")
}

// formAction builds the `form-action` source list.
//
// `'self'` plus one registered origin, or `'self'` alone when there is none to
// add. Kept as a function so the login page and the logout interstitial cannot
// drift apart on the one directive whose failure mode is "nothing works, and
// only in a real browser".
func formAction(redirectOrigin string) string {
	if redirectOrigin == "" {
		return "'self'"
	}
	return "'self' " + redirectOrigin
}

// originOf reduces a URL to scheme://host[:port].
//
// Anything else in the URL — path, query, fragment — is meaningless in a CSP
// source and including it would silently widen or break the directive. A URL
// this cannot parse, or one that is not http(s), yields the empty string.
func originOf(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

// pageTemplate is the login form.
//
// Read it for what is absent: no <script>, no event-handler attribute, no
// style attribute, and no value that came from the query string. The only
// interpolations are the application's registered name, the organization's
// validated logo, the two opaque tokens, and the address the user typed.
var pageTemplate = template.Must(template.New("login").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Sign in</title>
<style>{{.Style}}</style>
</head>
<body class="signin">
<main>
<div class="card">
{{if .Branding.LogoURL}}<img class="mark" src="{{.Branding.LogoURL}}" alt="">{{end}}
<h1>Sign in to {{.AppName}}</h1>
{{if .Error}}
<div class="alert" role="alert" tabindex="-1" {{if and (not .EmailError) (not .PasswordError)}}autofocus{{end}}>
<p>{{.Error}}</p>
{{if or .EmailError .PasswordError}}<ul>
{{if .EmailError}}<li><a href="#email">{{.EmailError}}</a></li>{{end}}
{{if .PasswordError}}<li><a href="#password">{{.PasswordError}}</a></li>{{end}}
</ul>{{end}}
</div>
{{end}}
<form method="post" action="/login">
<input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
<input type="hidden" name="request" value="{{.RequestID}}">
<div class="field">
<label for="email">Email address</label>
<input id="email" name="email" type="email" inputmode="email" autocomplete="username"
 autocapitalize="none" spellcheck="false" required value="{{.Email}}"
 {{if .EmailError}}aria-invalid="true" aria-describedby="email-err"{{end}}
 {{if or .EmailError (not .Error)}}autofocus{{end}}>
{{if .EmailError}}<p class="err" id="email-err">{{.EmailError}}</p>{{end}}
</div>
<div class="field">
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required
 {{if .PasswordError}}aria-invalid="true" aria-describedby="password-err"{{if not .EmailError}} autofocus{{end}}{{end}}>
{{if .PasswordError}}<p class="err" id="password-err">{{.PasswordError}}</p>{{end}}
</div>
<button type="submit">Sign in</button>
</form>
{{range .SocialProviders}}
<p><a href="{{.Path}}">Continue with {{.Name}}</a></p>
{{end}}
<p class="foot"><a href="{{.ForgotPath}}">Forgot your password?</a></p>
</div>
</main>
</body>
</html>
`))

// noticeTemplate is every page that is not the form: an expired request, a
// login page reached with no request at all, and the forgotten-password entry
// point.
//
// One template for all three because they are the same shape — a heading, an
// explanation, and no way onward — and because a page with no form has no
// tokens to get wrong.
var noticeTemplate = template.Must(template.New("notice").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title>
<style>{{.Style}}</style>
</head>
<body>
<main>
<div class="card">
<h1>{{.Title}}</h1>
<p class="note">{{.Body}}</p>
{{if .BackPath}}<p class="foot"><a href="{{.BackPath}}">Back to sign in</a></p>{{end}}
</div>
</main>
</body>
</html>
`))

// ContentSecurityPolicy for the challenge step.
//
// The login page's policy, plus **one script source, and only when this page
// actually carries the script**. A page offering no passkey emits no
// `script-src` at all, so the TOTP-only path keeps `P1-12`'s policy unchanged —
// which means the relaxation is scoped to the requests that need it rather than
// to the route.
//
// `connect-src` is still absent, so the script cannot talk to anywhere. What it
// can do is call one browser API and submit a form that was already here.
func (c ChallengePage) ContentSecurityPolicy() string {
	base := c.Page.ContentSecurityPolicy()
	if len(c.Passkey) == 0 {
		return base
	}
	return base + "; script-src '" + passkeyScriptHash + "'"
}

// EnrolPage is the forced-enrolment step (P3-07).
//
// It EMBEDS Page for the reason ChallengePage does: the stylesheet, the CSP,
// the branding and the CSRF token must not drift between the screens of one
// flow.
//
// **No script and no image.** The QR code is rendered as a pure HTML module grid
// rather than an external image or canvas script, preserving `P1-12`'s
// `default-src 'none'` policy alongside the copyable manual entry key for
// same-device mobile setup (`docs/UI-UX/16`). `PG-40`'s script exception stays
// scoped to the passkey step rather than to the flow.
type EnrolPage struct {
	Page

	// Secret is the base32 key, shown EXACTLY ONCE — when the enrolment
	// begins. A refresh renders this page with it empty rather than
	// re-displaying it, so a one-time value does not become one sitting in a
	// browser cache.
	Secret string

	// URI is the `otpauth://` string, used to build QRRows.
	URI string

	// QRRows is the encoded provisioning URI as a module grid (true = black).
	QRRows [][]bool

	// Problem is the form-level message.
	Problem string
}

// HasSecret reports whether this render is the one-time display.
func (e EnrolPage) HasSecret() bool { return e.Secret != "" }

// The enrolment step's copy, as methods so the template cannot be handed a
// value from anywhere else.
func (e EnrolPage) EnrolTitle() string       { return MsgEnrolTitle }
func (e EnrolPage) EnrolLead() string        { return MsgEnrolLead }
func (e EnrolPage) EnrolQRLabel() string     { return MsgEnrolQRLabel }
func (e EnrolPage) EnrolQRHint() string      { return MsgEnrolQRHint }
func (e EnrolPage) EnrolSecretLabel() string { return MsgEnrolSecretLabel }
func (e EnrolPage) EnrolSecretHint() string  { return MsgEnrolSecretHint }
func (e EnrolPage) EnrolCodeLabel() string   { return MsgEnrolCodeLabel }
func (e EnrolPage) EnrolSubmit() string      { return MsgEnrolSubmit }
func (e EnrolPage) EnrolRefreshNote() string { return MsgEnrolRefreshNote }

// qrModules encodes an otpauth provisioning URI into a boolean module grid.
//
// Nil when uri is empty or cannot be encoded, so the enrolment page still
// renders the manual entry key rather than failing over a QR helper.
func qrModules(uri string) [][]bool {
	if uri == "" {
		return nil
	}
	code, err := qr.Encode(uri, qr.M)
	if err != nil || code.Size <= 0 {
		return nil
	}
	rows := make([][]bool, code.Size)
	for y := 0; y < code.Size; y++ {
		row := make([]bool, code.Size)
		for x := 0; x < code.Size; x++ {
			row[x] = code.Black(x, y)
		}
		rows[y] = row
	}
	return rows
}

// enrolTemplate is the forced-enrolment form.
//
// Read it for what is absent, as with the others: no script, no event handler,
// no style attribute, and no value from the query string. The only
// interpolations are the application's registered name, the validated logo, the
// two opaque tokens, and a secret this service generated moments ago.
var enrolTemplate = template.Must(template.New("enrol").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.EnrolTitle}}</title>
<style>{{.Style}}</style>
</head>
<body>
<main>
<div class="card">
{{if .Branding.LogoURL}}<img class="mark" src="{{.Branding.LogoURL}}" alt="">{{end}}
<h1>{{.EnrolTitle}}</h1>
<p class="note">{{.EnrolLead}}</p>
{{if .Problem}}
<div class="alert" role="alert" tabindex="-1" autofocus><p>{{.Problem}}</p></div>
{{end}}
{{if .HasSecret}}
{{if .QRRows}}
<div class="field">
<p class="label" id="enrol-qr-label">{{.EnrolQRLabel}}</p>
<p class="note" id="enrol-qr-hint">{{.EnrolQRHint}}</p>
<div class="qr-wrap" role="img" aria-labelledby="enrol-qr-label" aria-describedby="enrol-qr-hint">
<table class="qr" aria-hidden="true">
{{range .QRRows}}<tr>{{range .}}<td{{if .}} class="b"{{end}}></td>{{end}}</tr>
{{end}}</table>
</div>
</div>
{{end}}
<div class="field">
<label for="enrol-secret">{{.EnrolSecretLabel}}</label>
<p class="note" id="enrol-secret-hint">{{.EnrolSecretHint}}</p>
<input id="enrol-secret" type="text" value="{{.Secret}}" class="mono" readonly aria-describedby="enrol-secret-hint">
</div>
{{else}}
<p class="note">{{.EnrolRefreshNote}}</p>
{{end}}
<form method="post" action="/login/mfa/enrol">
<input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
<input type="hidden" name="request" value="{{.RequestID}}">
<div class="field">
<label for="enrol-code">{{.EnrolCodeLabel}}</label>
<input id="enrol-code" name="code" type="text" inputmode="numeric"
 autocomplete="one-time-code" autocapitalize="none" spellcheck="false" required
 {{if not .Problem}}autofocus{{end}}>
</div>
<button type="submit">{{.EnrolSubmit}}</button>
</form>
{{if not .HasSecret}}<p class="foot"><a href="/login?request={{.RequestID}}">Start over</a></p>{{end}}
</div>
</main>
</body>
</html>
`))

// EnrolCodesPage shows recovery codes once, between a forced enrolment and the
// sign-in it was standing in front of (P3-12).
//
// It EMBEDS Page, for the reason the enrolment page does, and carries no script:
// the codes are text a person copies or writes down.
type EnrolCodesPage struct {
	Page
	Codes []string
}

var enrolCodesTemplate = template.Must(template.New("enrol-codes").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Save your recovery codes</title>
<style>{{.Style}}</style>
</head>
<body>
<main>
<div class="card">
{{if .Branding.LogoURL}}<img class="mark" src="{{.Branding.LogoURL}}" alt="">{{end}}
<h1>Save your recovery codes</h1>
<p class="note" role="status"><strong>They will not be shown again.</strong> If you lose the device your authenticator app is on, each code gets you in once. Keep them somewhere safe and private.</p>
<ul id="recovery-codes">
{{range .Codes}}<li><code>{{.}}</code></li>
{{end}}</ul>
<form method="post" action="/login/mfa/enrol">
<input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
<input type="hidden" name="request" value="{{.RequestID}}">
<input type="hidden" name="continue" value="1">
<button type="submit">I have saved them, continue</button>
</form>
</div>
</main>
</body>
</html>
`))

// ChallengePage is the second step (P3-03).
//
// It EMBEDS Page rather than copying its fields, so the stylesheet, the CSP,
// the branding and the CSRF token cannot drift between the two screens — the
// failure that would produce is a challenge page with a weaker policy than the
// page that asks for the password, which is the wrong way round.
type ChallengePage struct {
	Page

	// Offered are the factor kinds this user may answer with, already reduced
	// to what a person should read. Never a factor id and never a count of
	// anything: a page that said "you have 2 factors" would be answering a
	// question about the account to whoever reached it.
	Offered []OfferedFactor

	// Problem is the form-level message, one of the constants above.
	Problem string

	// Passkey is the WebAuthn ceremony's options, when this user has a
	// credential and this build can serve it (P3-05).
	//
	// The raw JSON `navigator.credentials.get` needs, rendered into the page as
	// a script-readable value. It carries a challenge and a list of credential
	// ids and **nothing about the user** — no name, no address, no count of
	// anything beyond what the browser must present to the authenticator.
	Passkey template.JS

	// Recovery is true when this user holds an unspent recovery code (P3-04).
	//
	// Read from server-side state when the challenge was RAISED, never from the
	// request — so the form appears for somebody who can actually use it, and a
	// user with no codes is not shown a way in that leads nowhere.
	//
	// It does not say HOW MANY. The count is a fact about the account, and a
	// page reachable with only a password must not answer questions about the
	// account beyond the one it was opened to ask.
	Recovery bool
}

// The passkey step's copy and its script, as methods so the template cannot be
// handed a value from anywhere else.
func (c ChallengePage) PasskeyLabel() string       { return MsgPasskeyLabel }
func (c ChallengePage) PasskeyHint() string        { return MsgPasskeyHint }
func (c ChallengePage) PasskeyUnsupported() string { return MsgPasskeyUnsupported }

// PasskeyScript is the script whose hash the policy above pins.
//
// template.JS, so html/template emits it unescaped — which is safe here and
// only here: the value is a constant in this file, not anything from a request.
func (c ChallengePage) PasskeyScript() template.JS { return template.JS(passkeyScript) }

// RecoveryLabel and RecoveryHint are the recovery form's copy.
//
// Methods rather than fields, so the template cannot be handed a value from
// anywhere else — the copy on this page is a constant in this file, and that is
// the property that makes it safe to render without escaping worries.
func (c ChallengePage) RecoveryLabel() string { return MsgRecoveryLabel }
func (c ChallengePage) RecoveryHint() string  { return MsgRecoveryHint }

// RecoveryNotice is what to tell somebody who just spent a code.
//
// Returns the empty string when there is nothing to say, so the caller does not
// have to know the thresholds — they live here with the messages they choose
// between.
func RecoveryNotice(remaining int) string {
	switch {
	case remaining == 0:
		return MsgRecoveryExhausted
	case remaining <= mfa.RecoveryLowWaterMark:
		return MsgRecoveryLow
	default:
		return MsgRecoveryUsed
	}
}

// OfferedFactor is one kind of factor, as the page shows it.
type OfferedFactor struct {
	// Type is the value posted back — the mfa.Type string.
	Type string

	// Label and Hint are what a person reads.
	Label string
	Hint  string
}

// offeredLabels turns factor types into what the page renders.
//
// A type this does not recognise is DROPPED rather than shown with its raw
// name. A build that offered "webauthn" as a bare string before P3-05 has a
// verifier for it would be offering something nobody can complete, and a dead
// option on this page is a user who cannot sign in.
func offeredLabels(types []mfa.Type) []OfferedFactor {
	out := make([]OfferedFactor, 0, len(types))
	for _, t := range types {
		switch t {
		case mfa.TypeTOTP:
			out = append(out, OfferedFactor{
				Type:  string(mfa.TypeTOTP),
				Label: "Authenticator app",
				Hint:  "Enter the 6-digit code from your authenticator app.",
			})
		case mfa.TypeWebAuthn:
			// P3-05. Listed so the switch is exhaustive and the omission is
			// visible, not so it renders: WebAuthn needs script, and this page
			// has none. It will need its own step.
			continue
		}
	}
	return out
}

// passkeyScript is the only JavaScript in the hosted login flow (P3-05).
//
// **Read it for how little it is.** It reads one JSON blob already in the page,
// calls one browser API, puts the answer in a hidden field and submits a form
// this page already contains. No framework, no `fetch`, no dynamic code, no DOM
// sink an injected value could reach — `connect-src` stays `'none'` and the CSP
// below adds exactly one source.
//
// It exists because WebAuthn cannot work without it: `navigator.credentials` is
// a browser API and there is no form-only equivalent. `P1-12` made "no script,
// ever" a load-bearing property of the page where a password is typed, and that
// page still has none. This is a separate step. `PG-40` records the trade.
//
// It is pinned by HASH rather than allowed by a nonce, for the reason the
// stylesheet is: a nonce changes per response and authorises whatever the
// server put it on, while a hash authorises this exact text. Change one byte
// and it stops executing, which is the failure mode to want.
//
// Graceful degradation is the `if` on the first line: a browser with no
// `navigator.credentials` never reveals the button, and the TOTP form beside it
// is untouched (card step 8).
const passkeyScript = `
(function () {
  var form = document.getElementById('passkey-form');
  var button = document.getElementById('passkey-button');
  var hint = document.getElementById('passkey-hint');
  var options = document.getElementById('passkey-options');
  var unsupported = document.getElementById('passkey-unsupported');
  if (!form || !button || !options) { return; }

  if (!window.PublicKeyCredential || !navigator.credentials || !navigator.credentials.get) {
    if (unsupported) { unsupported.hidden = false; }
    return;
  }
  if (hint) { hint.hidden = false; }
  button.hidden = false;

  function decode(value) {
    var padded = value.replace(/-/g, '+').replace(/_/g, '/');
    while (padded.length % 4) { padded += '='; }
    var raw = atob(padded);
    var bytes = new Uint8Array(raw.length);
    for (var i = 0; i < raw.length; i++) { bytes[i] = raw.charCodeAt(i); }
    return bytes.buffer;
  }

  function encode(buffer) {
    var bytes = new Uint8Array(buffer);
    var text = '';
    for (var i = 0; i < bytes.length; i++) { text += String.fromCharCode(bytes[i]); }
    return btoa(text).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  }

  button.addEventListener('click', function () {
    button.disabled = true;
    var request;
    try {
      request = JSON.parse(options.textContent).publicKey;
      request.challenge = decode(request.challenge);
      if (request.allowCredentials) {
        request.allowCredentials = request.allowCredentials.map(function (c) {
          return { id: decode(c.id), type: c.type, transports: c.transports };
        });
      }
    } catch (e) {
      button.disabled = false;
      return;
    }

    navigator.credentials.get({ publicKey: request }).then(function (credential) {
      document.getElementById('passkey-assertion').value = JSON.stringify({
        id: credential.id,
        rawId: encode(credential.rawId),
        type: credential.type,
        response: {
          authenticatorData: encode(credential.response.authenticatorData),
          clientDataJSON: encode(credential.response.clientDataJSON),
          signature: encode(credential.response.signature),
          userHandle: credential.response.userHandle ? encode(credential.response.userHandle) : ''
        }
      });
      form.submit();
    }).catch(function () {
      // Cancelled, or no authenticator. Nothing is said about WHY: the other
      // forms on this page are still there, and a message speculating about
      // the user's hardware would be a guess.
      button.disabled = false;
    });
  });
})();
`

// passkeyScriptHash is the CSP source for the script above.
//
// Computed from the text rather than written down, so the two cannot drift —
// a hash pinned by hand is one somebody forgets to update, and the symptom
// would be a button that silently does nothing.
var passkeyScriptHash = scriptHash(passkeyScript)

func scriptHash(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

// challengeTemplate is the code form.
//
// The same shape as the login form and the same absences: no script, no event
// handler, no style attribute, and no value from the query string. The only
// interpolations are the application's registered name, the validated logo, the
// two opaque tokens, and the factor labels above — all of which are constants
// in this file.
//
// `autocomplete="one-time-code"` is what lets a phone offer the code from a
// notification. `inputmode="numeric"` gets the numeric keypad. Neither is
// decoration: a six-digit code typed on a full keyboard on a phone is the step
// people abandon.
var challengeTemplate = template.Must(template.New("challenge").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Two-step verification</title>
<style>{{.Style}}</style>
</head>
<body>
<main>
<div class="card">
{{if .Branding.LogoURL}}<img class="mark" src="{{.Branding.LogoURL}}" alt="">{{end}}
<h1>Two-step verification</h1>
{{if .Problem}}
<div class="alert" role="alert" tabindex="-1" autofocus><p>{{.Problem}}</p></div>
{{end}}
{{if .Passkey}}
<form method="post" action="/login/mfa/webauthn" id="passkey-form">
<input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
<input type="hidden" name="request" value="{{.RequestID}}">
<input type="hidden" name="assertion" id="passkey-assertion">
<div class="field">
<p class="note" id="passkey-hint" hidden>{{.PasskeyHint}}</p>
<p class="note" id="passkey-unsupported" hidden>{{.PasskeyUnsupported}}</p>
<noscript><p class="note">Passkeys require JavaScript. Use another verification option below if available, or enable JavaScript.</p></noscript>
</div>
<button type="button" id="passkey-button" hidden>{{.PasskeyLabel}}</button>
</form>
<script type="application/json" id="passkey-options">{{.Passkey}}</script>
<script>{{.PasskeyScript}}</script>
{{end}}
{{range $index, $factor := .Offered}}
<form method="post" action="/login/mfa"{{if $.Passkey}} class="mfa-alt"{{end}}>
<input type="hidden" name="csrf_token" value="{{$.CSRFToken}}">
<input type="hidden" name="request" value="{{$.RequestID}}">
<input type="hidden" name="factor" value="{{$factor.Type}}">
<div class="field">
<label for="code-{{$index}}">{{$factor.Label}}</label>
<p class="note" id="code-hint-{{$index}}">{{$factor.Hint}}</p>
<input id="code-{{$index}}" name="code" type="text" inputmode="numeric"
 autocomplete="one-time-code" autocapitalize="none" spellcheck="false" required
 aria-describedby="code-hint-{{$index}}"
 {{if and (eq $index 0) (not $.Problem)}}autofocus{{end}}>
</div>
<button type="submit">Verify</button>
</form>
{{end}}
{{if .Recovery}}
<form method="post" action="/login/mfa"{{if or .Offered .Passkey}} class="mfa-alt"{{end}}>
<input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
<input type="hidden" name="request" value="{{.RequestID}}">
<input type="hidden" name="factor" value="recovery">
<div class="field">
<label for="recovery-code">{{.RecoveryLabel}}</label>
<p class="note" id="recovery-hint">{{.RecoveryHint}}</p>
<input id="recovery-code" name="code" type="text" autocomplete="off"
 autocapitalize="characters" spellcheck="false" required
 aria-describedby="recovery-hint"
 {{if and (not .Offered) (not .Problem)}}autofocus{{end}}>
</div>
<button type="submit" class="secondary">Use a recovery code</button>
</form>
{{end}}
<p class="foot"><a href="{{.ForgotPath}}">Having trouble?</a></p>
</div>
</main>
</body>
</html>
`))

// Notice is a page with no form.
type Notice struct {
	Title    string
	Body     string
	BackPath string

	Style     template.CSS
	StyleHash string
}

// ContentSecurityPolicy for a notice: no images at all, since there is no
// branding on a page that could not resolve an organization.
func (n Notice) ContentSecurityPolicy() string {
	return strings.Join([]string{
		"default-src 'none'",
		"style-src '" + n.StyleHash + "'",
		"img-src 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
		"base-uri 'none'",
	}, "; ")
}

// render executes a template into a buffer.
//
// Into a buffer rather than straight to the ResponseWriter, so a template
// error cannot produce a half-written page with a 200 already committed.
func render(t *template.Template, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("login: rendering: %w", err)
	}
	return buf.Bytes(), nil
}

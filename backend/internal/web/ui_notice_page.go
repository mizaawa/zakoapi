//go:build embed

package web

import (
	"fmt"
	"html"
	"strings"

	"github.com/gin-gonic/gin"
)

// uiNoticePage is one standalone access notice. Only Policy (site name and
// logo) and Content may carry configured values; render escapes the former and
// callers escape anything dynamic inside Content.
type uiNoticePage struct {
	Policy  uiAccessPolicy
	Status  string // short header label, fixed text
	Quiet   bool   // muted header label for transient conditions
	Kind    string // domain, country or retry: selects the badge glyph
	Eyebrow string
	Title   string
	Lead    string
	Content string // trusted markup placed after the lead
}

// Match the console theme: a warm canvas with one soft glow, a single paper
// card separated by shadow instead of borders, ink pill actions and gold kept
// to small markers and the focus ring. Keeping this document self-contained
// avoids downloading the application on API domains. All motion is CSS-only,
// so the notice needs no script CSP exception, and no url() is used, so nothing
// beyond the brand image is fetched. Reduced motion keeps the fades and
// shortens movement through --rise, --ping, --nudge and --turn instead of
// removing it. The gold focus ring carries a thin gold-ink rim so it keeps 3:1
// against the paper.
const uiNoticeCSS = `:root{color-scheme:light;--background:#fffbe8;--surface:#fffef8;--fill:#f6efd8;--ink:#3f3420;--ink-hover:#57472a;--muted:#6b6045;--gold:#e9b824;--gold-ink:#7e5600;--rise:14px;--ping:2.8;--nudge:3px;--turn:-60deg;--ease:cubic-bezier(.2,.8,.2,1);--mono:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}::selection{background:rgb(233 184 36/.3);color:var(--ink)}svg{fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}html{background:var(--background)}body{margin:0;min-height:100vh;min-height:100svh;display:flex;flex-direction:column;color:var(--ink);font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Microsoft YaHei",sans-serif;-webkit-font-smoothing:antialiased;position:relative;isolation:isolate;overflow-x:hidden}
body:before{content:"";position:fixed;inset:0;z-index:-1;pointer-events:none;background:radial-gradient(ellipse 62% 58% at 50% 46%,rgb(255 227 140/.5),rgb(255 231 160/.34) 24%,rgb(255 236 180/.17) 48%,rgb(255 243 207/.06) 70%,rgb(255 251 232/0))}
.top,footer{width:100%;max-width:72rem;margin:0 auto;padding-left:max(1.5rem,env(safe-area-inset-left));padding-right:max(1.5rem,env(safe-area-inset-right))}.top{display:flex;align-items:center;justify-content:space-between;gap:1rem;min-height:4.75rem;padding-top:env(safe-area-inset-top)}
.brand{display:flex;align-items:center;gap:.7rem;min-width:0;font-size:1.06rem;font-weight:800;letter-spacing:-.02em}.brand-logo{display:block;flex:none;width:2.5rem;height:2.5rem;padding:.25rem;border-radius:.85rem;background:var(--surface);box-shadow:0 1px 2px rgb(86 52 6/.05),0 10px 24px -14px rgb(86 52 6/.4)}.brand img{display:block;width:100%;height:100%;object-fit:contain;border-radius:.6rem}.brand-name{overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.status-chip{display:inline-flex;align-items:center;gap:.55rem;flex:none;min-height:2.125rem;padding:0 1rem 0 .85rem;border-radius:999px;background:var(--ink);color:var(--surface);font-size:.8rem;font-weight:650;letter-spacing:.02em;box-shadow:0 8px 18px -12px rgb(63 52 32/.7)}.status-chip i{position:relative;width:7px;height:7px;border-radius:50%;background:var(--gold)}.status-chip i:after{content:"";position:absolute;inset:0;border-radius:50%;background:inherit;animation:ping 2.4s cubic-bezier(0,0,.2,1) infinite}.status-chip.is-quiet{background:var(--fill);color:var(--muted);box-shadow:none}.status-chip.is-quiet i{background:#a58f5c}
main{flex:1;display:flex;align-items:center;justify-content:center;padding:clamp(1.5rem,6vh,4rem) max(1.25rem,env(safe-area-inset-right)) clamp(2rem,8vh,5rem) max(1.25rem,env(safe-area-inset-left))}
.notice{width:100%;max-width:34rem;padding:2.5rem;border-radius:1.75rem;background:var(--surface);box-shadow:0 2px 8px rgb(86 52 6/.06),0 30px 60px -34px rgb(86 52 6/.38);text-align:center;overflow-wrap:anywhere}
.badge{position:relative;display:grid;place-items:center;width:4rem;height:4rem;margin:0 auto 1.5rem;border-radius:50%;background:var(--fill);color:var(--ink);box-shadow:0 0 0 .5rem rgb(246 239 216/.4)}.badge svg{width:1.75rem;height:1.75rem}.badge:after{content:"";position:absolute;top:.15rem;right:.15rem;width:.75rem;height:.75rem;border-radius:50%;background:var(--gold);box-shadow:0 0 0 3px var(--surface)}.is-country .badge,.is-retry .badge{color:var(--gold-ink)}.is-retry .badge svg{animation:spin 3.6s linear infinite}.is-retry .badge:after{background:#c3b083}
.eyebrow{font-size:.78rem;font-weight:700;letter-spacing:.12em;color:var(--gold-ink)}h1{margin:.65rem 0 0;font-size:clamp(1.45rem,1rem + 2vw,1.95rem);line-height:1.32;font-weight:800;letter-spacing:-.025em;text-wrap:balance}.lead{margin:.9rem auto 0;max-width:28rem;font-size:.95rem;line-height:1.85;color:var(--muted);text-wrap:pretty}
.panel{margin-top:1.75rem;text-align:left}.panel-label{display:flex;align-items:center;justify-content:space-between;gap:.75rem;padding:0 .6rem .6rem 1.15rem;font-size:.78rem;font-weight:600;color:var(--muted)}.panel-label em{display:inline-flex;align-items:center;gap:.4rem;font-style:normal;color:var(--gold-ink)}.panel-label em:before{content:"";width:6px;height:6px;border-radius:50%;background:var(--gold)}
.address{display:flex;align-items:center;gap:.75rem;min-height:3.5rem;padding:.5rem .5rem .5rem 1.15rem;border-radius:1.75rem;background:var(--fill)}.address>svg{flex:none;width:1.1rem;height:1.1rem;color:var(--gold-ink)}.address strong{flex:1;min-width:0;font:650 1rem/1.45 var(--mono);overflow-wrap:anywhere}.verified-mark{display:grid;place-items:center;flex:none;width:2.25rem;height:2.25rem;border-radius:50%;background:var(--ink);color:var(--surface)}.verified-mark svg{width:1rem;height:1rem;stroke-width:2.4}
.detected{display:inline-flex;align-items:center;gap:.75rem;margin-top:1.75rem;padding:.35rem .35rem .35rem 1.15rem;border-radius:999px;background:var(--fill);font-size:.85rem;font-weight:550;color:var(--muted)}.detected strong{min-width:3.4rem;padding:.3rem .95rem;border-radius:999px;background:var(--surface);color:var(--ink);box-shadow:0 1px 2px rgb(86 52 6/.06),0 6px 14px -8px rgb(86 52 6/.3);font:750 .95rem/1.5 var(--mono);letter-spacing:.08em;text-align:center}
.actions{display:flex;justify-content:center;margin-top:1.75rem}form{margin:0}.primary-action{display:inline-flex;align-items:center;justify-content:center;gap:.55rem;min-height:3rem;min-width:11.5rem;padding:0 1.6rem;border:0;border-radius:999px;background:var(--ink);color:var(--surface);font:inherit;font-size:.95rem;font-weight:650;line-height:1.5;text-decoration:none;cursor:pointer;-webkit-user-select:none;user-select:none;-webkit-appearance:none;appearance:none;box-shadow:0 12px 24px -16px rgb(63 52 32/.8);transition:background-color .2s,box-shadow .2s,transform .2s var(--ease)}.primary-action svg{width:1.1rem;height:1.1rem;flex:none;transition:transform .25s var(--ease)}
.primary-action:hover{background:var(--ink-hover);transform:translateY(-1px);box-shadow:0 16px 28px -16px rgb(63 52 32/.85)}.primary-action:hover span+svg{transform:translateX(var(--nudge))}.primary-action:hover svg:first-child{transform:rotate(var(--turn))}.primary-action:active{transform:scale(.985)}:focus-visible{outline:2px solid var(--gold);outline-offset:2px;box-shadow:0 0 0 4px var(--surface),0 0 0 5px var(--gold-ink)}a:not(.primary-action){color:var(--gold-ink);font-weight:600;text-underline-offset:3px}
.facts{display:flex;flex-wrap:wrap;justify-content:center;gap:.45rem 1.4rem;margin:1.4rem 0 0;padding:0;list-style:none;font-size:.83rem;color:var(--muted)}.facts li{display:inline-flex;align-items:center;gap:.5rem}.facts li:before{content:"";width:5px;height:5px;border-radius:50%;background:var(--gold)}.footnote{margin:1.25rem auto 0;max-width:24rem;font-size:.82rem;line-height:1.75;color:var(--muted);text-wrap:balance}
footer{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.4rem 1.5rem;padding-top:1.5rem;padding-bottom:max(1.5rem,env(safe-area-inset-bottom));font-size:.84rem;color:var(--muted)}
.notice{animation:fade .4s ease-out backwards}.notice>*{animation:rise .5s var(--ease) backwards}.notice>:nth-child(1){animation-delay:.06s}.notice>:nth-child(2){animation-delay:.12s}.notice>:nth-child(3){animation-delay:.18s}.notice>:nth-child(4){animation-delay:.24s}.notice>:nth-child(5){animation-delay:.3s}.notice>:nth-child(n+6){animation-delay:.36s}
@keyframes fade{from{opacity:0}}@keyframes rise{from{opacity:0;transform:translateY(var(--rise))}}@keyframes spin{to{transform:rotate(360deg)}}@keyframes ping{75%,to{opacity:0;transform:scale(var(--ping))}}
@media(max-width:640px){.top{min-height:4rem}.top,footer{padding-left:max(1rem,env(safe-area-inset-left));padding-right:max(1rem,env(safe-area-inset-right))}.brand{gap:.6rem;font-size:.98rem}.brand-logo{width:2.25rem;height:2.25rem;border-radius:.75rem}.status-chip{min-height:1.9rem;padding:0 .8rem 0 .7rem;font-size:.75rem}main{padding:1rem max(.875rem,env(safe-area-inset-right)) 1.25rem max(.875rem,env(safe-area-inset-left))}.notice{padding:2rem 1.5rem 1.5rem;border-radius:1.5rem}.badge{width:3.5rem;height:3.5rem;margin-bottom:1.25rem}.badge svg{width:1.5rem;height:1.5rem}.lead{font-size:.92rem}.primary-action,.actions form{width:100%}footer{flex-direction:column;align-items:center;text-align:center;font-size:.8rem}}
@media(prefers-reduced-motion:reduce){:root{--rise:4px;--ping:1.7;--nudge:2px;--turn:-20deg}}`

const uiNoticeArrowIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>`
const uiNoticeCheckIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 12 4 4 8-8"/></svg>`
const uiNoticeRetryIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="M20 7v5h-5M4 17v-5h5"/><path d="M6.1 6.1a8 8 0 0 1 13.4 3.4M4.5 14.5a8 8 0 0 0 13.4 3.4"/></svg>`
const uiNoticeLockIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><rect x="5" y="11" width="14" height="9" rx="2.5"/><path d="M8.5 11V8a3.5 3.5 0 0 1 7 0v3"/></svg>`
const uiNoticeGlobeIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.3 4 6.3 4 9s-1 5.7-4 9c-3-3.3-4-6.3-4-9s1-5.7 4-9Z"/></svg>`

func uiNoticeSiteName(policy uiAccessPolicy) string {
	if name := strings.TrimSpace(policy.SiteName); name != "" {
		return name
	}
	return "Sub2API"
}

// uiNoticeShortName caps the copies of the site name in the document title and
// footer so a long name cannot inflate the notice; the header keeps the full
// name and truncates it visually.
const uiNoticeShortNameRunes = 24

func uiNoticeShortName(policy uiAccessPolicy) string {
	name := []rune(uiNoticeSiteName(policy))
	if len(name) <= uiNoticeShortNameRunes {
		return string(name)
	}
	return strings.TrimSpace(string(name[:uiNoticeShortNameRunes-1])) + "…"
}

// uiNoticeHeader mirrors the console header: brand on the left and a pill on
// the right holding a short fixed status label.
func uiNoticeHeader(policy uiAccessPolicy, status string, quiet bool) string {
	logo := safeImageURL(policy.SiteLogo)
	if logo == "" {
		logo = "/logo.svg"
	}
	chipClass := "status-chip"
	if quiet {
		chipClass += " is-quiet"
	}
	return `<header class="top"><div class="brand"><span class="brand-logo"><img width="36" height="36" alt="站点图标" referrerpolicy="no-referrer" src="` + html.EscapeString(logo) + `"></span><span class="brand-name">` + html.EscapeString(uiNoticeSiteName(policy)) + `</span></div><span class="` + chipClass + `"><i aria-hidden="true"></i>` + status + `</span></header>`
}

// uiNoticeBadge is the round glyph at the top of the card: a lock for the
// domain notice, a globe for a blocked region and a slowly turning arrow while
// detection or configuration is unavailable.
func uiNoticeBadge(kind string) string {
	icon := uiNoticeLockIcon
	switch kind {
	case "country":
		icon = uiNoticeGlobeIcon
	case "retry":
		icon = uiNoticeRetryIcon
	}
	return `<div class="badge" aria-hidden="true">` + icon + `</div>`
}

func (p uiNoticePage) document() string {
	name := html.EscapeString(uiNoticeShortName(p.Policy))
	body := uiNoticeHeader(p.Policy, p.Status, p.Quiet) +
		`<main aria-labelledby="notice-title"><div class="notice is-` + p.Kind + `">` + uiNoticeBadge(p.Kind) +
		`<div class="eyebrow">` + p.Eyebrow + `</div><h1 id="notice-title">` + p.Title + `</h1><p class="lead">` + p.Lead + `</p>` +
		p.Content + `</div></main><footer><span>© ` + name + `</span><span>安全访问 · 连接更安心</span></footer>`
	return fmt.Sprintf(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><meta name="color-scheme" content="light"><title>%s · %s</title><style>%s</style></head><body>%s</body></html>`, p.Title, name, uiNoticeCSS, body)
}

func serveUINotice(c *gin.Context, status int, page uiNoticePage) {
	serveUINoticeWithPolicy(c, status, page, "default-src 'none'; img-src 'self' https: http: data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
}

func serveUINoticeWithPolicy(c *gin.Context, status int, page uiNoticePage, policy string) {
	preventUIAccessCaching(c.Writer.Header())
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", policy)
	c.Header("ETag", "")
	c.Data(status, "text/html; charset=utf-8", []byte(page.document()))
	c.Abort()
}

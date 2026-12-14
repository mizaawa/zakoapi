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
	Kind    string // domain, country or retry: selects the illustration
	Eyebrow string
	Title   string
	Lead    string
	Content string // trusted markup placed after the lead
}

// Match the home page: warm paper, a faded grid, contour linework at the
// edges, large ink headings on a highlighter stroke and pill buttons. Keeping
// this document self-contained avoids downloading the application on API
// domains. All motion is CSS-only, so the notice needs no script CSP
// exception, and no url() is used, so nothing beyond the brand image is fetched.
const uiNoticeCSS = `:root{color-scheme:light;--background:#fffbe8;--surface:#fffef8;--container:#fff3bd;--line:#93711e36;--ink:#3f3420;--muted:#6b6045;--primary:#e9b824;--green:#477b54}
*{box-sizing:border-box}main svg{fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}.tile svg{stroke-width:1.4}.verified-mark svg{stroke-width:2}html{background:var(--background)}body{margin:0;min-height:100vh;min-height:100svh;display:flex;flex-direction:column;color:var(--ink);font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Microsoft YaHei",sans-serif;-webkit-font-smoothing:antialiased;position:relative;isolation:isolate;overflow-x:hidden}
body:before{content:"";position:absolute;inset:0 0 auto;height:min(760px,100%);z-index:-1;pointer-events:none;background:linear-gradient(#ad832015 1px,transparent 1px),linear-gradient(90deg,#ad832015 1px,transparent 1px),radial-gradient(ellipse at 50% 22%,#ffe99573,transparent 64%);background-size:44px 44px,44px 44px,auto;background-position:center top;-webkit-mask-image:linear-gradient(#000,transparent 94%)}
.art{position:absolute;inset:0 0 auto;height:min(560px,80vh);z-index:-1;overflow:hidden;pointer-events:none;color:#c89b23;-webkit-mask-image:linear-gradient(to right,#000 4%,transparent 30% 70%,#000 96%)}.art svg{width:100%;height:100%}
.top{width:min(calc(100% - 3rem),69rem);margin:0 auto;min-height:4.5rem;display:flex;align-items:center;justify-content:space-between;gap:1rem;border-bottom:1px solid #84611420}.brand{display:flex;align-items:center;gap:.65rem;min-width:0;font-size:1.15rem;font-weight:800;letter-spacing:-.03em}.brand-logo{display:block;flex:none;width:36px;height:36px}.brand img{display:block;width:100%;height:100%;object-fit:contain;border-radius:.7rem}.brand-name{overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.status-chip{display:inline-flex;align-items:center;gap:.45rem;flex:none;padding:.42rem .95rem;border-radius:3rem;background:var(--ink);color:var(--surface);font-size:.8rem;font-weight:650}.status-chip i{width:7px;height:7px;border-radius:50%;background:#ffb27a;box-shadow:0 0 0 3px #ffb27a33;animation:blink 2.4s ease-in-out infinite}.status-chip.is-quiet{background:var(--surface);color:var(--muted);box-shadow:inset 0 0 0 1px var(--line)}.status-chip.is-quiet i{background:#b0a07a;box-shadow:0 0 0 3px #b0a07a2e}
main{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:clamp(3rem,8vh,5.5rem) 1.25rem clamp(2.5rem,6vh,4rem)}.notice{width:100%;max-width:56rem;overflow-wrap:anywhere}
.scene{position:relative;display:grid;place-items:center;width:112px;height:112px;margin:0 auto 1.6rem}.scene:before{content:"";position:absolute;inset:14px;border-radius:50%;background:#fff3bd99}.orbit{position:absolute;inset:0;border:1px dashed #c99a1280;border-radius:50%;animation:spin 22s linear infinite}.orbit i{position:absolute;top:9px;left:14px;width:11px;height:11px;border:3px solid var(--background);border-radius:50%;background:var(--primary)}.pulse{position:absolute;inset:22px;border:2px solid #c2410c55;border-radius:50%;animation:pulse 2.6s ease-out infinite}.pulse+.pulse{animation-delay:1.3s}.tile{position:relative;display:grid;place-items:center;width:68px;height:68px;border-radius:22px;background:var(--surface);color:var(--green);border:1px solid #8263154d;box-shadow:0 14px 28px -16px #775300aa,inset 0 1px 0 #fff}.tile svg{width:32px;height:32px}.is-country .tile{color:#c2410c}.is-retry .tile{color:var(--muted)}.is-retry .tile svg{animation:spin 2.6s linear infinite}
.eyebrow{display:inline-flex;align-items:center;gap:.45rem;font-size:.83rem;font-weight:600;letter-spacing:.06em;color:#78540e}.eyebrow:before{content:"";width:.5rem;height:.5rem;border-radius:2px;background:#e8b531;transform:rotate(45deg)}
h1{margin:.85rem auto 0;font-size:clamp(2.1rem,5.4vw,3.6rem);line-height:1.18;font-weight:850;letter-spacing:-.045em;text-wrap:balance}h1 span{padding:0 .06em;background:linear-gradient(100deg,#ffe58a,#ffd35a) no-repeat 0 88%/100% .3em;-webkit-box-decoration-break:clone;box-decoration-break:clone}
.lead{margin:1.1rem auto 0;max-width:36rem;font-size:clamp(.98rem,1.5vw,1.08rem);line-height:1.85;color:var(--muted);text-wrap:pretty}
.panel{margin:2rem auto 0;max-width:30rem;padding:.55rem;border-radius:1.45rem;background:var(--surface);border:1px solid #80612430;box-shadow:0 18px 36px -24px #56340647;text-align:left}.panel-label{display:flex;align-items:center;justify-content:space-between;gap:.75rem;padding:.35rem .6rem .55rem;font-size:.75rem;font-weight:600;color:var(--muted)}.panel-label em{font-style:normal;color:var(--green)}
.address{display:flex;align-items:center;gap:.7rem;padding:.8rem .9rem;border-radius:1rem;background:#fffbe8;border:1px solid #92743945}.address>svg{flex:none;width:18px;height:18px;color:var(--green)}.address strong{flex:1;min-width:0;font:650 1rem/1.5 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;overflow-wrap:anywhere}.verified-mark{display:grid;place-items:center;flex:none;width:26px;height:26px;border-radius:50%;background:#e4f0df;color:var(--green)}.verified-mark svg{width:15px;height:15px}
.detected{display:inline-flex;align-items:center;gap:.7rem;margin:1.6rem auto 0;padding:.35rem .35rem .35rem 1rem;border-radius:3rem;background:var(--surface);border:1px solid #92743945;font-size:.85rem;color:var(--muted)}.detected strong{padding:.2rem .8rem;border-radius:3rem;background:var(--container);color:var(--ink);font:750 .9rem/1.5 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;letter-spacing:.12em}
.actions{display:flex;flex-wrap:wrap;gap:.85rem;justify-content:center;margin-top:2rem}form{margin:0}.primary-action{display:inline-flex;align-items:center;justify-content:center;gap:.6rem;min-height:3.15rem;padding:0 1.8rem;border:0;border-radius:5rem;background:var(--primary);color:var(--ink);font-family:inherit;font-size:.96rem;font-weight:650;line-height:1.5;text-decoration:none;cursor:pointer;box-shadow:inset 0 1px 1px #fff6,0 7px 16px -8px #b47e0070;transition:transform .2s,box-shadow .2s}.primary-action svg{width:18px;height:18px;flex:none;transition:transform .2s}.primary-action:hover{transform:translateY(-2px);box-shadow:0 9px 22px -12px #775300aa}a.primary-action:hover svg{transform:translateX(3px)}.primary-action:focus-visible{outline:3px solid #a5cc9f;outline-offset:4px}
.facts{display:flex;flex-wrap:wrap;justify-content:center;gap:.5rem 1.4rem;margin:1.6rem 0 0;padding:0;list-style:none;font-size:.85rem;color:var(--muted)}.facts li{display:inline-flex;align-items:center;gap:.45rem}.facts li:before{content:"";width:6px;height:6px;border-radius:50%;background:#79b37b}.footnote{margin:1.4rem auto 0;max-width:30rem;font-size:.82rem;line-height:1.8;color:#716443}
footer{width:min(calc(100% - 3rem),69rem);margin:0 auto;display:flex;flex-wrap:wrap;justify-content:space-between;gap:.6rem 1.3rem;padding:1.6rem 0;border-top:1px solid var(--line);font-size:.87rem;color:var(--muted)}
.notice>*{animation:rise .74s cubic-bezier(.2,.8,.18,1) backwards}.notice>:nth-child(2){animation-delay:.08s}.notice>:nth-child(3){animation-delay:.16s}.notice>:nth-child(4){animation-delay:.26s}.notice>:nth-child(5){animation-delay:.34s}.notice>:nth-child(n+6){animation-delay:.42s}h1 span{animation:swash .8s cubic-bezier(.65,0,.35,1) .5s both}
@keyframes rise{from{opacity:0;transform:translateY(1.3rem) scale(.975)}}@keyframes swash{from{background-size:0% .3em}}@keyframes spin{to{transform:rotate(360deg)}}@keyframes pulse{from{transform:scale(.7);opacity:.9}to{transform:scale(1.45);opacity:0}}@keyframes blink{50%{opacity:.45}}
@media(max-width:640px){.top,footer{width:calc(100% - 2rem)}.top{min-height:4rem}.brand{font-size:1rem}.status-chip{padding:.36rem .75rem;font-size:.74rem}.art{display:none}main{padding:2.5rem 1rem 2.25rem}.scene{width:96px;height:96px;margin-bottom:1.3rem}.tile{width:60px;height:60px;border-radius:19px}.primary-action{width:100%}.actions form{width:100%}footer{justify-content:center;text-align:center}}
@media(prefers-reduced-motion:reduce){*,*:before,*:after{animation:none!important;transition:none!important}.primary-action:hover{transform:none}}`

const uiNoticeArrowIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="M5 12h14m-6-6 6 6-6 6"/></svg>`
const uiNoticeCheckIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 12 4 4 8-8"/></svg>`
const uiNoticeRetryIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="M20 7v5h-5M4 17v-5h5"/><path d="M6.1 6.1a8 8 0 0 1 13.4 3.4M4.5 14.5a8 8 0 0 0 13.4 3.4"/></svg>`
const uiNoticeLockIcon = `<svg aria-hidden="true" viewBox="0 0 24 24"><rect x="5" y="11" width="14" height="9" rx="2.5"/><path d="M8.5 11V8a3.5 3.5 0 0 1 7 0v3"/></svg>`

// uiNoticeLinework is the home hero's contour drawing: one set of curves on
// the left, mirrored on the right through a same-document <use>.
var uiNoticeLinework = func() string {
	var side strings.Builder
	for n := 1; n <= 9; n++ {
		fmt.Fprintf(&side, `<path d="M-30 %dC125 %d 108 %d 282 %dS395 %d 461 211" opacity="%s"/>`,
			116+15*n, 65+16*n, 323+5*n, 263+8*n, 196+12*n, strings.TrimPrefix(fmt.Sprintf("%.3g", 0.43-0.032*float64(n)), "0"))
	}
	return `<svg viewBox="0 0 1440 460" preserveAspectRatio="xMidYMid slice" fill="none" stroke="currentColor"><g id="contour">` + side.String() +
		`<circle cx="212" cy="284" r="6" fill="#efba24" stroke="#fffbe8" stroke-width="3"/><path d="M295 117q0 17 17 17-17 0-17 17 0-17-17-17 17 0 17-17" fill="#e8b531" stroke="none"/></g>` +
		`<use href="#contour" transform="translate(1440 455) scale(-1 -1)"/></svg>`
}()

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

// uiNoticeHeader mirrors the home navigation: brand on the left and a pill on
// the right, here holding a short fixed status label instead of the account link.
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

// uiNoticeScene draws the orbiting badge: a globe for the domain notice, a pin
// with pulse rings for a blocked region and a turning arrow while detection or
// configuration is unavailable.
func uiNoticeScene(kind string) string {
	icon := `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.3 4 6.3 4 9s-1 5.7-4 9c-3-3.3-4-6.3-4-9s1-5.7 4-9Z"/></svg>`
	extra := ""
	switch kind {
	case "country":
		icon = `<svg viewBox="0 0 24 24"><path d="M19 10c0 5-7 11-7 11S5 15 5 10a7 7 0 1 1 14 0Z"/><circle cx="12" cy="10" r="2.5"/></svg>`
		extra = `<span class="pulse"></span><span class="pulse"></span>`
	case "retry":
		icon = uiNoticeRetryIcon
	}
	return `<div class="scene is-` + kind + `" aria-hidden="true"><span class="orbit"><i></i></span>` + extra + `<span class="tile">` + icon + `</span></div>`
}

func (p uiNoticePage) document() string {
	name := html.EscapeString(uiNoticeShortName(p.Policy))
	body := `<div class="art" aria-hidden="true">` + uiNoticeLinework + `</div>` + uiNoticeHeader(p.Policy, p.Status, p.Quiet) +
		`<main aria-labelledby="notice-title"><div class="notice">` + uiNoticeScene(p.Kind) +
		`<div class="eyebrow">` + p.Eyebrow + `</div><h1 id="notice-title"><span>` + p.Title + `</span></h1><p class="lead">` + p.Lead + `</p>` +
		p.Content + `</div></main><footer><span>© ` + name + `</span><span>安全访问 · 连接更安心</span></footer>`
	return fmt.Sprintf(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"><title>%s · %s</title><style>%s</style></head><body>%s</body></html>`, p.Title, name, uiNoticeCSS, body)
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

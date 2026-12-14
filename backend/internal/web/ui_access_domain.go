//go:build embed

package web

import (
	"html"
	"net/http"
	"net/url"

	"github.com/Wei-Shaw/sub2api/internal/pkg/uiaccess"
	"github.com/gin-gonic/gin"
)

// allowUIHost is called only for the SPA document, never for API or asset paths.
func allowUIHost(c *gin.Context, policy uiAccessPolicy) bool {
	domain, err := uiaccess.NormalizeDomain(policy.Domain)
	if err != nil {
		serveUIUnavailable(c, policy)
		return false
	}
	if domain == "" {
		return true
	}
	// The actual authority is checked before ETag handling. Forwarded host
	// headers cannot grant UI access on an API/CDN hostname.
	preventUIAccessCaching(c.Writer.Header())
	if uiaccess.RequestHostMatches(c.Request.Host, domain) {
		return true
	}
	// A scheme-relative root URL preserves HTTP/HTTPS in the browser, including
	// TLS terminated at a proxy, without copying any incoming path/query/token.
	link := (&url.URL{Host: domain, Path: "/"}).String()
	serveUINotice(c, http.StatusForbidden, uiNoticePage{
		Policy: policy, Status: "网页访问受限", Kind: "domain",
		Eyebrow: "官方站点访问", Title: "请通过官方合规域名进行站点访问",
		Lead: "您当前访问的是 API 服务域名。请前往官方站点，继续使用完整的控制台与账户服务。",
		Content: `<div class="panel"><div class="panel-label"><span>官方访问地址</span><em>已配置</em></div><div class="address">` + uiNoticeLockIcon + `<strong>` + html.EscapeString(domain) + `</strong><span class="verified-mark" aria-label="已配置的官方域名">` + uiNoticeCheckIcon + `</span></div></div>` +
			`<div class="actions"><a class="primary-action" href="` + html.EscapeString(link) + `"><span>前往官方站点</span>` + uiNoticeArrowIcon + `</a></div>` +
			`<ul class="facts"><li>仅限制网页访问</li><li>API 调用不受影响</li></ul>`,
	})
	return false
}

// policy may be empty when settings could not be read; the page then uses the
// default site name and logo.
func serveUIUnavailable(c *gin.Context, policy uiAccessPolicy) {
	// An empty href reloads the same document, so a retry never leaves the page the visitor asked for.
	serveUINotice(c, http.StatusServiceUnavailable, uiNoticePage{
		Policy: policy, Status: "配置暂不可用", Quiet: true, Kind: "retry",
		Eyebrow: "访问状态确认", Title: "站点配置暂不可用",
		Lead:    "暂时无法读取站点的访问配置，请稍后刷新页面重试。",
		Content: `<div class="actions"><a class="primary-action" href="">` + uiNoticeRetryIcon + `<span>刷新页面</span></a></div>`,
	})
}

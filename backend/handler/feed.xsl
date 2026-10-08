<?xml version="1.0" encoding="utf-8"?>
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="html" doctype-system="about:legacy-compat" encoding="utf-8" indent="no"/>
  <xsl:template match="/rss/channel">
    <html lang="zh-CN">
      <head>
        <meta charset="utf-8"/>
        <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
        <title><xsl:value-of select="title"/> - RSS 订阅</title>
        <style>
          :root { --weixin-green:#07C160; --weixin-green-hover:#06AD56; --bg-color:#F2F2F2; --card-bg:#FFFFFF; --text-primary:#1A1A1A; --text-secondary:#666666; --text-tertiary:#999999; }
          @media (prefers-color-scheme: dark) { :root { --bg-color:#262626; --card-bg:#2E2E2E; --text-primary:#E0E0E0; --text-secondary:#A0A0A0; --text-tertiary:#707070; } }
          * { margin:0; padding:0; box-sizing:border-box; }
          body { font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif; background:var(--bg-color); color:var(--text-primary); line-height:1.6; }
          .container { max-width:720px; margin:0 auto; padding:20px 16px 40px; }
          .header { text-align:center; padding:32px 0 24px; }
          .header .avatar { width:72px; height:72px; border-radius:50%; margin:0 auto 12px; background:var(--weixin-green); display:flex; align-items:center; justify-content:center; font-size:28px; color:#fff; font-weight:600; }
          .header .avatar-img { width:72px; height:72px; border-radius:50%; margin:0 auto 12px; object-fit:cover; display:block; }
          .header h1 { font-size:20px; font-weight:600; margin-bottom:4px; }
          .header .slogan { font-size:14px; color:var(--text-secondary); }
          .subscribe-bar { background:var(--card-bg); border-radius:12px; padding:16px; margin-bottom:20px; box-shadow:0 1px 3px rgba(0,0,0,0.06); }
          .subscribe-bar .label { font-size:13px; color:var(--text-secondary); margin-bottom:8px; }
          .subscribe-bar .url-box { display:flex; align-items:center; gap:8px; background:var(--bg-color); border-radius:8px; padding:10px 12px; font-size:13px; color:var(--text-tertiary); word-break:break-all; }
          .subscribe-bar .url-box code { flex:1; font-family:SFMono-Regular,Menlo,Consolas,monospace; }
          .subscribe-bar .copy-btn { flex-shrink:0; background:var(--weixin-green); color:#fff; border:none; border-radius:6px; padding:6px 14px; font-size:13px; cursor:pointer; transition:background 0.2s; }
          .subscribe-bar .copy-btn:hover { background:var(--weixin-green-hover); }
          .feed-list { display:flex; flex-direction:column; gap:12px; }
          .feed-item { background:var(--card-bg); border-radius:12px; padding:16px; box-shadow:0 1px 3px rgba(0,0,0,0.06); }
          .feed-item .meta { display:flex; align-items:center; gap:8px; margin-bottom:8px; font-size:13px; color:var(--text-tertiary); }
          .feed-item .meta .author { color:var(--text-secondary); font-weight:500; }
          .feed-item .title { font-size:16px; font-weight:600; margin-bottom:8px; color:var(--text-primary); }
          .feed-item .title a { color:inherit; text-decoration:none; }
          .feed-item .title a:hover { color:var(--weixin-green); }
          .feed-item .content { font-size:14px; color:var(--text-secondary); line-height:1.7; max-height:120px; overflow:hidden; position:relative; }
          .feed-item .content::after { content:""; position:absolute; bottom:0; left:0; right:0; height:40px; background:linear-gradient(transparent, var(--card-bg)); }
          .feed-item .content img { max-width:100%; border-radius:8px; margin:8px 0; }
          .feed-item .content a { color:var(--weixin-green); text-decoration:none; }
          .feed-item .content p { margin:6px 0; }
          .feed-item .read-more { display:inline-block; margin-top:10px; font-size:13px; color:var(--weixin-green); text-decoration:none; }
          .feed-item .read-more:hover { text-decoration:underline; }
          .footer { text-align:center; margin-top:32px; font-size:13px; color:var(--text-tertiary); }
          .footer a { color:var(--weixin-green); text-decoration:none; }
        </style>
      </head>
      <body>
        <div class="container">
          <div class="header">
            <xsl:choose>
              <xsl:when test="normalize-space(image/url)">
                <img class="avatar-img" src="{image/url}" alt="{title}"/>
              </xsl:when>
              <xsl:otherwise>
                <div class="avatar"><xsl:value-of select="substring(title,1,1)"/></div>
              </xsl:otherwise>
            </xsl:choose>
            <h1><xsl:value-of select="title"/></h1>
            <xsl:if test="normalize-space(description)">
              <div class="slogan"><xsl:value-of select="description"/></div>
            </xsl:if>
          </div>

          <div class="subscribe-bar">
            <div class="label">RSS 订阅地址</div>
            <div class="url-box">
              <code><xsl:value-of select="link"/></code>
              <button type="button" class="copy-btn">复制</button>
            </div>
          </div>

          <div class="feed-list">
            <xsl:for-each select="item">
              <div class="feed-item">
                <div class="meta">
                  <span class="author">
                    <xsl:choose>
                      <xsl:when test="normalize-space(author)"><xsl:value-of select="author"/></xsl:when>
                      <xsl:otherwise><xsl:value-of select="../title"/></xsl:otherwise>
                    </xsl:choose>
                  </span>
                  <span><xsl:value-of select="substring(pubDate,6,20)"/></span>
                </div>
                <div class="title"><a href="{link}" target="_blank"><xsl:value-of select="title"/></a></div>
                <div class="content"><xsl:value-of select="description" disable-output-escaping="yes"/></div>
                <a class="read-more" href="{link}" target="_blank">阅读全文 →</a>
              </div>
            </xsl:for-each>
          </div>

          <div class="footer">
            <a href="https://aboutfeeds.com" target="_blank">通过 RSS 阅读器订阅本站</a>
          </div>
        </div>

        <script>
          document.querySelector('.copy-btn').addEventListener('click', function () {
            var url = document.querySelector('.url-box code').textContent;
            navigator.clipboard.writeText(url).then(function () {
              var btn = document.querySelector('.copy-btn');
              btn.textContent = '已复制';
              setTimeout(function () { btn.textContent = '复制'; }, 1500);
            });
          });
        </script>
      </body>
    </html>
  </xsl:template>
</xsl:stylesheet>

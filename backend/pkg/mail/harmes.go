package mail

import (
	"fmt"
	"time"

	"github.com/matcornic/hermes/v2"
)

type CommentNotificationEmailData struct {
	Title     string
	Host      string
	Poster    string
	Commenter string
	CommentAt *time.Time
	Content   string
	MemoId    int32
}

func GenerateCommentNotificationEmail(data CommentNotificationEmailData) (string, error) {
	// 动态链接
	memoLink := fmt.Sprintf("%s/memo/%d", data.Host, data.MemoId)

	// 创建 Hermes 实例
	h := hermes.Hermes{
		Product: hermes.Product{
			Name: data.Title, // 网站名称
			Link: data.Host,  // 网站链接
			// Logo:        data.Host + "/favicon.png",                // 网站Logo
			TroubleText: "如果您无法点击按钮，请将以下网址复制到浏览器中打开：" + memoLink, // 备用文本
		},
	}

	// 定义电子邮件内容
	email := hermes.Email{
		Body: hermes.Body{
			Name: data.Poster, // 动态作者的名字
			Intros: []string{
				"您的动态有了新评论！",
				"以下是评论内容：",
			},
			Dictionary: []hermes.Entry{
				{Key: "评论者", Value: data.Commenter},                                // 评论者的名字
				{Key: "评论时间", Value: data.CommentAt.Format("2006-01-02 15:04:05")}, // 评论时间
				{Key: "评论内容", Value: data.Content},                                 // 评论内容
			},
			Actions: []hermes.Action{
				{
					Instructions: "点击以下按钮查看动态详情：",
					Button: hermes.Button{
						Color: "#22BC66", // 按钮颜色
						Text:  "查看动态",
						Link:  memoLink, // 动态链接
					},
				},
			},
			Outros: []string{
				"如果您不想再接收此类通知，请前往设置页面调整通知偏好。",
			},
		},
	}

	// 生成HTML电子邮件
	emailBody, err := h.GenerateHTML(email)
	if err != nil {
		return "", err
	}

	// // 生成纯文本电子邮件
	// plainTextBody, err := h.GeneratePlainText(email)
	// if err != nil {
	// 	return "", err
	// }

	return emailBody, nil
}

// VerificationCodeEmailData 验证码邮件数据
type VerificationCodeEmailData struct {
	Title string // 站点名称
	Code  string // 验证码
}

// GenerateVerificationCodeEmail 生成验证码邮件 HTML（注册/找回密码共用）
func GenerateVerificationCodeEmail(data VerificationCodeEmailData) (string, error) {
	h := hermes.Hermes{
		Product: hermes.Product{
			Name:        data.Title,
			TroubleText: "如果看不到验证码，请稍后重新获取。",
		},
	}

	email := hermes.Email{
		Body: hermes.Body{
			Greeting: "您好，",
			Intros: []string{
				"您正在进行邮箱验证操作，本次验证码为：",
			},
			Actions: []hermes.Action{
				{
					Instructions: "请将以下验证码填写到页面中：",
					Button: hermes.Button{
						Color: "#07C160",
						Text:  data.Code,
					},
				},
			},
			Outros: []string{
				"验证码 5 分钟内有效，请勿泄露给他人。若非本人操作，请忽略此邮件。",
			},
			Signature: "祝好",
		},
	}

	emailBody, err := h.GenerateHTML(email)
	if err != nil {
		return "", err
	}
	return emailBody, nil
}

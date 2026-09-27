package handler

import (
	"fmt"
	netmail "net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/pkg/mail"
	"github.com/kingwrcy/moments/pkg/vericode"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"golang.org/x/crypto/bcrypt"
)

const (
	veriSceneRegister = "register" // 注册验证码场景
	veriSceneReset    = "reset"    // 找回密码验证码场景
)

type UserHandler struct {
	base      BaseHandler
	vericodes *vericode.Store
}

type loginSuccessDTO struct {
	Token    string `json:"token,omitempty"`    // token
	Username string `json:"username,omitempty"` //用户名
	Id       int32  `json:"id,omitempty"`       //用户ID
}

type userListResp struct {
	List    []db.User `json:"list"`
	HasNext bool      `json:"hasNext"`
	Total   int64     `json:"total"`
}

type updateUserReq struct {
	Id        int32  `json:"id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	Slogan    string `json:"slogan"`
	AvatarUrl string `json:"avatarUrl"`
	CoverUrl  string `json:"coverUrl"`
	Password  string `json:"password,omitempty"`
}

func NewUserHandler(injector do.Injector) *UserHandler {
	return &UserHandler{
		base:      do.MustInvoke[BaseHandler](injector),
		vericodes: do.MustInvoke[*vericode.Store](injector),
	}
}

// Login godoc
//
//	@Tags		User
//	@Summary	用户登录
//	@Accept		json
//	@Produce	json
//	@Param		object	body		vo.LoginReq	true	"用户登录"
//	@Success	200		{object}	loginSuccessDTO
//	@Router		/api/user/login [post]
func (u UserHandler) Login(c echo.Context) error {
	var req vo.LoginReq
	err := c.Bind(&req)
	if err != nil {
		return FailResp(c, ParamError)
	}

	var user db.User
	err = u.base.db.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		u.base.LogAction(c, nil, "LOGIN", "USER", "登录失败: 用户不存在", "failed")
		return FailRespWithMsg(c, Fail, "用户不存在或密码不正确")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		u.base.LogAction(c, &user, "LOGIN", "USER", "登录失败: 密码不正确", "failed")
		return FailRespWithMsg(c, Fail, "用户不存在或密码不正确")
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"userId":   user.Id,
		"iat":      now.Unix(),
		"exp":      now.Add(720 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(u.base.cfg.JwtKey))
	if err != nil {
		u.base.log.Error().Msgf("生成jwt token异常:%s", err)
		u.base.LogAction(c, &user, "LOGIN", "USER", "登录失败: Token生成异常", "failed")
		return FailRespWithMsg(c, Fail, "登录异常")
	}

	u.base.LogAction(c, &user, "LOGIN", "USER", "登录成功", "success")

	return SuccessResp(c, loginSuccessDTO{
		Token:    tokenString,
		Username: user.Username,
		Id:       user.Id,
	})
}

// Reg godoc
//
//	@Tags		User
//	@Summary	用户注册
//	@Accept		json
//	@Produce	json
//	@Param		object	body	vo.RegReq	true	"用户注册"
//	@Success	200
//	@Router		/api/user/reg [post]
func (u UserHandler) Reg(c echo.Context) error {
	var (
		req         vo.RegReq
		count       int64
		user        db.User
		now         = time.Now()
		sysConfigVO vo.FullSysConfigVO
	)

	sysConfigVO = loadSysConfigVO(u.base.db)

	if !sysConfigVO.EnableRegister {
		return FailRespWithMsg(c, Fail, "当前未开启注册用户")
	}

	err := c.Bind(&req)
	if err != nil {
		return FailResp(c, ParamError)
	}

	if len(req.Username) < 3 {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 用户名过短", "failed")
		return FailRespWithMsg(c, Fail, "用户名最少3个字符")
	}
	if req.Password != req.RepeatPassword {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 两次密码不一致", "failed")
		return FailRespWithMsg(c, Fail, "两次密码不一致")
	}
	u.base.db.Table("User").Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 用户名已存在", "failed")
		return FailRespWithMsg(c, Fail, "用户名已存在")
	}
	req.Email = strings.TrimSpace(req.Email)
	if _, err := netmail.ParseAddress(req.Email); err != nil {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 邮箱格式不正确", "failed")
		return FailRespWithMsg(c, Fail, "邮箱格式不正确")
	}
	u.base.db.Table("User").Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 邮箱已被注册", "failed")
		return FailRespWithMsg(c, Fail, "该邮箱已被注册")
	}
	if err := u.vericodes.Verify(req.Email, veriSceneRegister, req.Code); err != nil {
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: "+err.Error(), "failed")
		return FailRespWithMsg(c, Fail, err.Error())
	}
	user.Username = req.Username
	user.Email = req.Email
	pwd, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		u.base.log.Error().Msgf("密码加密异常:%s", err)
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 密码加密异常", "failed")
		return FailRespWithMsg(c, Fail, "密码加密异常")
	}
	user.Password = string(pwd)
	user.CreatedAt = &now
	user.UpdatedAt = &now
	user.Nickname = req.Username
	user.AvatarUrl = "/avatar.webp"
	user.Slogan = "修道者，逆天而行，注定要一生孤独。"
	user.CoverUrl = "/cover.webp"
	if err := u.base.db.Save(&user).Error; err != nil {
		u.base.log.Error().Msgf("注册用户异常:%s", err)
		u.base.LogAction(c, nil, "REGISTER", "USER", "注册失败: 保存异常", "failed")
		return FailRespWithMsg(c, Fail, "注册用户异常")
	}

	u.base.LogAction(c, &user, "REGISTER", "USER", "注册成功", "success")
	return SuccessResp(c, h{})
}

// sendVerifyCodeEmail 发送邮箱验证码（注册/找回密码共用），发送失败时删除已生成的码以便立即重发
func (u UserHandler) sendVerifyCodeEmail(email, scene string) error {
	sysConfigVO := loadSysConfigVO(u.base.db)
	if !sysConfigVO.EnableEmail || sysConfigVO.SmtpHost == "" || sysConfigVO.SmtpUsername == "" {
		return fmt.Errorf("管理员未开启邮箱服务")
	}
	if err := u.vericodes.CanSend(email, scene); err != nil {
		return err
	}

	code := u.vericodes.Set(email, scene)

	client, err := mail.GetSMTPClient(sysConfigVO.SmtpHost, sysConfigVO.SmtpPort, sysConfigVO.SmtpUsername, sysConfigVO.SmtpPassword)
	if err != nil {
		u.vericodes.Remove(email, scene)
		return err
	}
	defer client.Close()
	u.base.log.Info().Msgf("成功连接到SMTP服务器")

	title := sysConfigVO.Title
	if title == "" {
		title = "极简朋友圈"
	}
	emailbody, err := mail.GenerateVerificationCodeEmail(mail.VerificationCodeEmailData{
		Title: title,
		Code:  code,
	})
	if err != nil {
		u.vericodes.Remove(email, scene)
		return err
	}

	from := sysConfigVO.SmtpUsername
	to := []string{email}
	domain := from[strings.LastIndex(from, "@")+1:]
	subject := fmt.Sprintf("%s - 邮箱验证码", title)
	emailData := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"Date: "+time.Now().Format(time.RFC1123Z)+"\r\n"+
			"Message-ID: <"+time.Now().Format("20060102150405")+"@%s>\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=utf-8\r\n"+
			"\r\n"+
			"%s",
		from, strings.Join(to, ", "), subject, domain, emailbody)

	if err := client.SendMail(from, to, strings.NewReader(emailData)); err != nil {
		u.vericodes.Remove(email, scene)
		return err
	}
	u.base.log.Info().Msgf("验证码邮件发送成功, scene=%s", scene)
	return nil
}

// SendRegCode godoc
//
//	@Tags		User
//	@Summary	发送注册邮箱验证码
//	@Accept		json
//	@Produce	json
//	@Param		object	body		vo.SendCodeReq	true	"发送注册验证码"
//	@Success	200
//	@Router		/api/user/sendRegCode [post]
func (u UserHandler) SendRegCode(c echo.Context) error {
	var req vo.SendCodeReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	sysConfigVO := loadSysConfigVO(u.base.db)
	if !sysConfigVO.EnableRegister {
		return FailRespWithMsg(c, Fail, "当前未开启注册用户")
	}

	req.Email = strings.TrimSpace(req.Email)
	if _, err := netmail.ParseAddress(req.Email); err != nil {
		return FailRespWithMsg(c, Fail, "邮箱格式不正确")
	}

	var count int64
	u.base.db.Table("User").Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		u.base.LogAction(c, nil, "SEND_CODE", "USER", "注册验证码发送失败: 邮箱已被注册", "failed")
		return FailRespWithMsg(c, Fail, "该邮箱已被注册")
	}

	if err := u.sendVerifyCodeEmail(req.Email, veriSceneRegister); err != nil {
		u.base.LogAction(c, nil, "SEND_CODE", "USER", "注册验证码发送失败: "+err.Error(), "failed")
		return FailRespWithMsg(c, Fail, err.Error())
	}
	u.base.LogAction(c, nil, "SEND_CODE", "USER", "注册验证码发送成功", "success")
	return SuccessResp(c, h{})
}

// SendResetCode godoc
//
//	@Tags		User
//	@Summary	发送找回密码邮箱验证码
//	@Accept		json
//	@Produce	json
//	@Param		object	body		vo.SendCodeReq	true	"发送找回密码验证码"
//	@Success	200
//	@Router		/api/user/sendResetCode [post]
func (u UserHandler) SendResetCode(c echo.Context) error {
	var req vo.SendCodeReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	req.Email = strings.TrimSpace(req.Email)
	if _, err := netmail.ParseAddress(req.Email); err != nil {
		return FailRespWithMsg(c, Fail, "邮箱格式不正确")
	}

	var count int64
	u.base.db.Table("User").Where("email = ?", req.Email).Count(&count)
	if count == 0 {
		u.base.LogAction(c, nil, "SEND_CODE", "USER", "找回密码验证码发送失败: 邮箱未注册", "failed")
		return FailRespWithMsg(c, Fail, "该邮箱未注册")
	}

	if err := u.sendVerifyCodeEmail(req.Email, veriSceneReset); err != nil {
		u.base.LogAction(c, nil, "SEND_CODE", "USER", "找回密码验证码发送失败: "+err.Error(), "failed")
		return FailRespWithMsg(c, Fail, err.Error())
	}
	u.base.LogAction(c, nil, "SEND_CODE", "USER", "找回密码验证码发送成功", "success")
	return SuccessResp(c, h{})
}

// ResetPassword godoc
//
//	@Tags		User
//	@Summary	通过邮箱验证码重置密码（忘记密码）
//	@Accept		json
//	@Produce	json
//	@Param		object	body		vo.ResetPasswordReq	true	"重置密码"
//	@Success	200
//	@Router		/api/user/resetPassword [post]
func (u UserHandler) ResetPassword(c echo.Context) error {
	var req vo.ResetPasswordReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	if req.Password == "" || req.Password != req.RepeatPassword {
		u.base.LogAction(c, nil, "RESET_PASSWORD", "USER", "重置密码失败: 两次密码不一致", "failed")
		return FailRespWithMsg(c, Fail, "两次密码不一致")
	}

	req.Email = strings.TrimSpace(req.Email)
	var user db.User
	if err := u.base.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		u.base.LogAction(c, nil, "RESET_PASSWORD", "USER", "重置密码失败: 邮箱未注册", "failed")
		return FailRespWithMsg(c, Fail, "该邮箱未注册")
	}
	if err := u.vericodes.Verify(req.Email, veriSceneReset, req.Code); err != nil {
		u.base.LogAction(c, &user, "RESET_PASSWORD", "USER", "重置密码失败: "+err.Error(), "failed")
		return FailRespWithMsg(c, Fail, err.Error())
	}

	pwd, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		u.base.log.Error().Msgf("密码加密异常:%s", err)
		return FailRespWithMsg(c, Fail, "密码加密异常")
	}
	user.Password = string(pwd)
	now := time.Now()
	user.UpdatedAt = &now
	if err := u.base.db.Save(&user).Error; err != nil {
		u.base.log.Error().Msgf("重置密码异常:%s", err)
		u.base.LogAction(c, &user, "RESET_PASSWORD", "USER", "重置密码失败: 保存异常", "failed")
		return FailRespWithMsg(c, Fail, "重置密码异常")
	}

	u.base.LogAction(c, &user, "RESET_PASSWORD", "USER", "重置密码成功", "success")
	return SuccessResp(c, h{})
}

// ProfileForUser godoc
//
//	@Tags		User
//	@Summary	获取指定用户信息
//	@Accept		json
//	@Produce	json
//	@param		string	path		string	true	"用户名"
//	@Success	200		{object}	db.User
//	@Router		/api/user/profile/{username} [post]
func (u UserHandler) ProfileForUser(c echo.Context) error {
	username := c.Param("username")
	var user db.User
	u.base.db.Select("username", "nickname", "slogan", "id", "avatarUrl", "location", "coverUrl", "email").Find(&user, "username = ?", username)
	return SuccessResp(c, user)
}

// ProfileById godoc
//
//	@Tags		User
//	@Summary	通过ID获取指定用户信息
//	@Accept		json
//	@Produce	json
//	@param		id		path		int	true	"用户ID"
//	@Success	200		{object}	db.User
//	@Router		/api/user/profileById/{id} [post]
func (u UserHandler) ProfileById(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil {
		return FailResp(c, ParamError)
	}
	var user db.User
	if err := u.base.db.Select("username", "nickname", "slogan", "id", "avatarUrl", "location", "coverUrl", "email").First(&user, int32(id)).Error; err != nil {
		return FailRespWithMsg(c, NotFound, "用户不存在")
	}
	return SuccessResp(c, user)
}

// Profile godoc
//
//	@Tags			User
//	@Summary		获取用户信息
//	@Description	当前如果已经登录了,获取当前用户信息,否则获取管理员的用户信息
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	db.User
//	@Router			/user/profile [post]
func (u UserHandler) Profile(c echo.Context) error {

	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil {
		u.base.db.Select("username", "nickname", "slogan", "id", "avatarUrl", "location", "coverUrl", "email", "createdAt").First(&currentUser)
	} else {
		// 登录态下 context 中的用户对象未 select createdAt，需要重新查询补全
		var fullUser db.User
		u.base.db.Select("username", "nickname", "slogan", "id", "avatarUrl", "location", "coverUrl", "email", "createdAt").First(&fullUser, currentUser.Id)
		currentUser = &fullUser
	}

	return SuccessResp(c, currentUser)
}

// SaveProfile godoc
//
//	@Tags		User
//	@Summary	保存用户信息
//	@Accept		json
//	@Produce	json
//	@Param		object		body	vo.ProfileReq	true	"保存用户信息"
//	@Param		x-api-token	header	string			true	"登录TOKEN"
//	@Success	200
//	@Router		/api/user/saveProfile [post]
func (u UserHandler) SaveProfile(c echo.Context) error {
	var (
		req  vo.ProfileReq
		user db.User
	)
	err := c.Bind(&req)
	if err != nil {
		return FailResp(c, ParamError)
	}
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil {
		return FailResp(c, TokenMissing)
	}
	u.base.db.Find(&user, currentUser.Id)
	if req.Password != "" {
		password, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
		if err != nil {
			u.base.LogAction(c, currentUser, "UPDATE_PROFILE", "USER", "更新个人资料失败: 密码加密异常", "failed")
			return FailResp(c, Fail)
		}
		user.Password = string(password)
	}
	user.Nickname = req.Nickname
	user.AvatarUrl = req.AvatarUrl
	user.Slogan = req.Slogan
	user.Location = req.Location
	user.CoverUrl = req.CoverUrl
	user.Email = req.Email

	// 同步更新用户的所有评论和点赞记录
	if req.Nickname != "" {
		// 更新用户的所有评论
		u.base.db.Model(&db.Comment{}).
			Where("author = ?", currentUser.Id).
			Update("username", req.Nickname)

		// 更新用户的所有点赞
		u.base.db.Model(&db.Like{}).
			Where("userId = ?", currentUser.Id).
			Update("guestName", req.Nickname)
	}
	if err := u.base.db.Save(&user).Error; err != nil {
		u.base.LogAction(c, currentUser, "UPDATE_PROFILE", "USER", "更新个人资料失败", "failed")
		return FailResp(c, Fail)
	}

	u.base.LogAction(c, currentUser, "UPDATE_PROFILE", "USER", "更新个人资料成功", "success")
	return SuccessResp(c, h{})
}

// isAdmin 检查当前用户是否为管理员
func (u UserHandler) isAdmin(c echo.Context) bool {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil {
		return false
	}

	return currentUser.Id == 1
}

// UserList godoc
//
//	@Tags		User
//	@Summary	管理员获取用户列表
//	@Description	管理员获取所有注册用户列表，支持分页和排序
//	@Accept		json
//	@Produce	json
//	@Param		object		body		object	false	"分页、排序和搜索参数"
//	@Param		object.page		body		int		false	"页码，默认为1"
//	@Param		object.size		body		int		false	"每页数量，默认为20"
//	@Param		object.sort		body		string	false	"排序方式，asc: 升序，desc: 降序，默认为desc"
//	@Param		object.keyword	body		string	false	"搜索关键词"
//	@Param		x-api-token	header		string	true	"登录TOKEN"
//	@Success	200		{object}	userListResp
//	@Router		/api/user/list [post]
func (u UserHandler) UserList(c echo.Context) error {
	if !u.isAdmin(c) {
		return FailRespWithMsg(c, NoPermission, "无权限访问")
	}

	type listReq struct {
		Page    int    `json:"page"`
		Size    int    `json:"size"`
		Sort    string `json:"sort"`
		Keyword string `json:"keyword"`
		Role    int    `json:"role"`
	}

	var req listReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 {
		size = 20
	}
	sort := req.Sort
	if sort != "asc" && sort != "desc" {
		sort = "desc"
	}

	var users []db.User
	var total int64

	offset := (page - 1) * size

	// 构建查询条件
	query := u.base.db.Model(&db.User{})
	if req.Keyword != "" {
		query = query.Where("username LIKE ? OR nickname LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	// 角色筛选：1=管理员(id=1)，2=普通用户
	if req.Role == 1 {
		query = query.Where("id = 1")
	} else if req.Role == 2 {
		query = query.Where("id <> 1")
	}

	query.Count(&total)
	query.Order("id " + sort).Limit(size).Offset(offset).
		Select("id", "username", "nickname", "avatarUrl", "coverUrl", "email", "slogan", "createdAt").
		Find(&users)

	hasNext := offset+len(users) < int(total)

	return SuccessResp(c, userListResp{
		List:    users,
		HasNext: hasNext,
		Total:   total,
	})
}

// UpdateUser godoc
//
//	@Tags		User
//	@Summary	管理员更新用户信息
//	@Description	管理员更新指定用户的基本信息
//	@Accept		json
//	@Produce	json
//	@Param		object		body		updateUserReq	true	"用户信息"
//	@Param		x-api-token	header		string				true	"登录TOKEN"
//	@Success	200
//	@Router		/api/user/update [post]
func (u UserHandler) UpdateUser(c echo.Context) error {
	if !u.isAdmin(c) {
		return FailRespWithMsg(c, NoPermission, "无权限访问")
	}

	var req updateUserReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	context := c.(CustomContext)
	currentUser := context.CurrentUser()

	var user db.User
	if err := u.base.db.First(&user, req.Id).Error; err != nil {
		u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户失败: 用户不存在", "failed")
		return FailRespWithMsg(c, NotFound, "用户不存在")
	}

	// 检查用户名是否已存在
	if req.Username != user.Username {
		var count int64
		u.base.db.Model(&db.User{}).Where("username = ? AND id != ?", req.Username, req.Id).Count(&count)
		if count > 0 {
			u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户失败: 用户名已存在", "failed")
			return FailRespWithMsg(c, Fail, "用户名已存在")
		}
	}

	user.Username = req.Username
	user.Nickname = req.Nickname
	user.Email = req.Email
	user.Slogan = req.Slogan
	user.AvatarUrl = req.AvatarUrl
	user.CoverUrl = req.CoverUrl
	user.UpdatedAt = new(time.Time)
	*user.UpdatedAt = time.Now()

	// 如果有密码更新，处理密码加密
	if req.Password != "" {
		if len(req.Password) < 6 {
			u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户失败: 密码过短", "failed")
			return FailRespWithMsg(c, Fail, "密码长度不能少于6位")
		}
		password, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
		if err != nil {
			u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户失败: 密码加密失败", "failed")
			return FailRespWithMsg(c, Fail, "密码加密失败")
		}
		user.Password = string(password)
	}

	if err := u.base.db.Save(&user).Error; err != nil {
		u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户失败", "failed")
		return FailRespWithMsg(c, Fail, "更新用户失败")
	}

	u.base.LogAction(c, currentUser, "ADMIN_UPDATE_USER", "USER", "更新用户成功: "+user.Username, "success")
	return SuccessResp(c, h{})
}

// DeleteUser godoc
//
//	@Tags		User
//	@Summary	管理员删除用户
//	@Description	管理员删除指定用户（软删除）
//	@Accept		json
//	@Produce	json
//	@Param		id			path		int		true	"用户ID"
//	@Param		x-api-token	header		string	true	"登录TOKEN"
//	@Success		200
//	@Router		/api/user/{id} [post]
func (u UserHandler) DeleteUser(c echo.Context) error {
	if !u.isAdmin(c) {
		return FailRespWithMsg(c, NoPermission, "无权限访问")
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil {
		return FailResp(c, ParamError)
	}

	// 获取当前登录用户ID
	context, ok := c.(CustomContext)
	if !ok {
		return FailRespWithMsg(c, Fail, "无法获取当前用户信息")
	}
	currentUser := context.CurrentUser()
	if currentUser == nil {
		return FailRespWithMsg(c, Fail, "无法获取当前用户信息")
	}
	currentUserId := currentUser.Id

	// 检查是否尝试删除自己
	if int32(id) == currentUserId {
		u.base.LogAction(c, currentUser, "ADMIN_DELETE_USER", "USER", "删除用户失败: 不能删除自己", "failed")
		return FailRespWithMsg(c, Fail, "不能删除自己的账户")
	}

	var user db.User
	if err := u.base.db.First(&user, int32(id)).Error; err != nil {
		u.base.LogAction(c, currentUser, "ADMIN_DELETE_USER", "USER", "删除用户失败: 用户不存在", "failed")
		return FailRespWithMsg(c, NotFound, "用户不存在")
	}

	// 检查是否为管理员账户
	if user.Id == 1 {
		u.base.LogAction(c, currentUser, "ADMIN_DELETE_USER", "USER", "删除用户失败: 不能删除管理员账户", "failed")
		return FailRespWithMsg(c, Fail, "不能删除管理员账户")
	}

	// 删除用户相关的数据
	u.base.db.Where("userId = ?", user.Id).Delete(&db.Memo{})
	u.base.db.Where("author = ?", user.Id).Delete(&db.Comment{})
	u.base.db.Where("userId = ?", user.Id).Delete(&db.Like{})

	// 删除用户
	deletedUsername := user.Username
	if err := u.base.db.Delete(&user).Error; err != nil {
		u.base.LogAction(c, currentUser, "ADMIN_DELETE_USER", "USER", "删除用户失败: "+deletedUsername, "failed")
		return FailRespWithMsg(c, Fail, "删除用户失败")
	}

	u.base.LogAction(c, currentUser, "ADMIN_DELETE_USER", "USER", "删除用户成功: "+deletedUsername, "success")
	return SuccessResp(c, h{})
}

type loginLogListResp struct {
	List    []db.Log `json:"list"`
	HasNext bool     `json:"hasNext"`
	Total   int64    `json:"total"`
}

// LoginLogList godoc
//
//	@Tags		User
//	@Summary	管理员获取登录日志列表
//	@Description	管理员获取所有登录日志列表，支持分页
//	@Accept		json
//	@Produce	json
//	@Param		object		body		loginLogReq	true	"分页参数"
//	@Param		x-api-token	header		string		true	"登录TOKEN"
//	@Success	200			{object}	loginLogListResp
//	@Router		/api/user/loginLog/list [post]
func (u UserHandler) LoginLogList(c echo.Context) error {
	if !u.isAdmin(c) {
		return FailRespWithMsg(c, NoPermission, "无权限访问")
	}

	var req loginLogReq
	if err := c.Bind(&req); err != nil {
		req.Page = 1
		req.Size = 20
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 || req.Size > 100 {
		req.Size = 20
	}

	var total int64
	u.base.db.Model(&db.Log{}).Count(&total)

	var logs []db.Log
	offset := (req.Page - 1) * req.Size
	if err := u.base.db.Order("Log.createdAt DESC").Offset(offset).Limit(req.Size).
		Select("Log.*, user.avatarUrl").
		Joins("LEFT JOIN user ON Log.userId = user.id").
		Find(&logs).Error; err != nil {
		return FailRespWithMsg(c, Fail, "查询登录日志失败")
	}

	hasNext := int64(req.Page*req.Size) < total

	return SuccessResp(c, loginLogListResp{
		List:    logs,
		HasNext: hasNext,
		Total:   total,
	})
}

type loginLogReq struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

// ClearLoginLog godoc
//
//	@Tags		User
//	@Summary	管理员清空登录日志
//	@Description	管理员清空所有登录日志
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header		string	true	"登录TOKEN"
//	@Success	200
//	@Router		/api/user/loginLog/clear [post]
func (u UserHandler) ClearLoginLog(c echo.Context) error {
	if !u.isAdmin(c) {
		return FailRespWithMsg(c, NoPermission, "无权限访问")
	}

	if err := u.base.db.Exec("DELETE FROM Log").Error; err != nil {
		return FailRespWithMsg(c, Fail, "清空登录日志失败")
	}

	return SuccessResp(c, h{})
}

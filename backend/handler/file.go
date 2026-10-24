package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	fs_util "github.com/kingwrcy/moments/util"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/kingwrcy/moments/db"
	"github.com/kingwrcy/moments/vo"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

type FileHandler struct {
	base BaseHandler
}

func NewFileHandler(injector do.Injector) *FileHandler {
	return &FileHandler{do.MustInvoke[BaseHandler](injector)}
}

// dangerousFileExts 禁止上传的危险文件扩展名（防存储型XSS/可执行文件）
var dangerousFileExts = []string{
	".html", ".htm", ".svg", ".xhtml", ".js", ".mjs", ".xml",
	".exe", ".bat", ".cmd", ".com", ".sh", ".php", ".jsp",
	".asp", ".aspx", ".scr",
}

// Upload godoc
//
//	@Tags		File
//	@Summary	上传文件
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Success	200
//	@Router		/api/file/upload [post]
func (f FileHandler) Upload(c echo.Context) error {
	var (
		result []string
	)

	form, err := c.MultipartForm()
	if err != nil {
		f.base.log.Error().Msgf("读取上传文件异常: %v", err)
		return FailRespWithMsg(c, Fail, "上传文件异常")
	}

	if err := os.MkdirAll(f.base.cfg.UploadDir, 0755); err != nil {
		f.base.log.Error().Msgf("创建父级目录异常: %v", err)
		return FailRespWithMsg(c, Fail, "上传文件异常")
	}

	files := form.File["files"]
	for _, file := range files {
		// 校验危险扩展名（不区分大小写）
		if slices.Contains(dangerousFileExts, strings.ToLower(filepath.Ext(file.Filename))) {
			f.base.log.Warn().Msgf("拒绝上传危险类型文件: %s", file.Filename)
			return FailRespWithMsg(c, Fail, "不允许上传该类型文件")
		}

		// 原始文件数据
		reader, err := file.Open()
		if err != nil {
			f.base.log.Error().Msgf("打开上传文件异常: %v", err)
			return FailRespWithMsg(c, Fail, "上传文件异常")
		}
		defer reader.Close()

		// 计算文件 hash
		sha256, err := fs_util.Sha256(reader)
		if err != nil {
			f.base.log.Error().Msgf("计算文件 hash 异常: %v", err)
			return FailRespWithMsg(c, Fail, "上传文件异常")
		}

		// 计算文件后缀
		ext := filepath.Ext(file.Filename)

		// 计算文件本地路径
		filename := fmt.Sprintf("%s%s", sha256, ext)
		filePath := path.Join(f.base.cfg.UploadDir, filename)

		// 添加到结果中
		result = append(result, "/upload/"+filename)

		// 记录存储名与原始文件名的映射（相同 hash 的文件会以最后一次上传的名称为准）
		now := time.Now()
		f.base.db.Save(&db.UploadFile{
			Name:         filename,
			OriginalName: filepath.Base(file.Filename),
			Size:         file.Size,
			CreatedAt:    &now,
		})

		// 如果文件存在，则跳过保存操作
		if fs_util.Exists(filePath) {
			continue
		}

		// 创建原始文件
		dst, err := os.Create(filePath)
		if err != nil {
			f.base.log.Error().Msgf("打开目标文件异常: %v", err)
			return FailRespWithMsg(c, Fail, "上传文件异常")
		}
		defer dst.Close()

		// 重置文件指针到开头
		if seeker, ok := reader.(io.Seeker); ok {
			if _, err := seeker.Seek(0, io.SeekStart); err != nil {
				f.base.log.Error().Msgf("重置文件指针异常: %v", err)
				return FailRespWithMsg(c, Fail, "上传文件异常")
			}
		}

		// 保存文件数据
		if _, err = io.Copy(dst, reader); err != nil {
			f.base.log.Error().Msgf("复制文件异常: %v", err)
			return FailRespWithMsg(c, Fail, "上传文件异常")
		}

		// 生成并保存缩略图文件
		if SupportCompress(filename) {
			thumb_filename := fmt.Sprintf("%s_thumb%s", sha256, ext)
			thumb_filepath := path.Join(f.base.cfg.UploadDir, thumb_filename)
			if err := CompressImage(f.base.log, filePath, thumb_filepath, 95); err != nil {
				f.base.log.Error().Msgf("压缩文件异常: %v", err)
			}
		}
	}

	return SuccessResp(c, result)
}

func (f FileHandler) Exist(c echo.Context) error {
	filename := c.QueryParam("filename")
	if strings.Contains(filename, "..") || strings.HasPrefix(filename, "/") {
		return FailRespWithMsg(c, Fail, "文件名包含非法字符")
	}

	filePath := filepath.Join(f.base.cfg.UploadDir, filename)
	return SuccessResp(c, h{
		"exist": fs_util.Exists(filePath),
		"path":  "/upload/" + filename,
	})
}

// Clean godoc
//
//	@Tags		File
//	@Summary	将没有关联的文件移动到 {uploadDir}/removed 目录下
//	@Accept		json
//	@Produce	json
//	@Success	200
//	@Router		/api/file/clean [post]
func (f FileHandler) Clean(c echo.Context) error {
	sysConfigVo := loadSysConfigVO(f.base.db)

	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	uploadDir := f.base.cfg.UploadDir
	removedDir := filepath.Join(uploadDir, "removed")
	if err := os.MkdirAll(removedDir, 0755); err != nil {
		f.base.log.Error().Msgf("创建删除文件目录异常: %v", err)
		return FailRespWithMsg(c, Fail, "创建删除文件目录异常")
	}

	// uploaded files
	uploadedFiles, err := fs_util.GetFileList(uploadDir)
	if err != nil {
		f.base.log.Error().Msgf("获取上传文件列表异常: %v", err)
		return FailRespWithMsg(c, Fail, "获取上传文件列表异常")
	}

	// add prefix /upload/ to uploaded files
	for i, file := range uploadedFiles {
		uploadedFiles[i] = fmt.Sprintf("/upload/%s", file)
	}

	// if no uploaded files, return success
	if len(uploadedFiles) == 0 {
		return SuccessResp(c, h{
			"num": 0,
		})
	}

	// used files
	usedFiles := make([]string, 0)

	// memo imgs
	memoImgFiles := make([]string, 0)
	f.base.db.Model(&db.Memo{}).Where("imgs is not null and imgs != ''").Pluck("imgs", &memoImgFiles)
	for _, file := range memoImgFiles {
		files := strings.Split(file, ",")
		for _, file := range files {
			if strings.HasPrefix(file, "/upload/") {
				usedFiles = append(usedFiles, file)

				// add thumb filename to used files
				ext := filepath.Ext(file)
				filenameWithoutExt := strings.TrimSuffix(file, ext)
				thumbFilename := fmt.Sprintf("%s_thumb%s", filenameWithoutExt, ext)
				usedFiles = append(usedFiles, thumbFilename)
			}
		}
	}

	// memo video
	memoVideoFiles := make([]string, 0)
	f.base.db.Model(&db.Memo{}).Where("ext->>'video.value' is not null and ext->>'video.value' != ''").Pluck("ext->>'video.value'", &memoVideoFiles)
	for _, file := range memoVideoFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)
		}
	}

	// memo local music
	memoMusicFiles := make([]string, 0)
	f.base.db.Model(&db.Memo{}).Where("ext->>'music.id' is not null and ext->>'music.id' != ''").Pluck("ext->>'music.id'", &memoMusicFiles)
	for _, file := range memoMusicFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)
		}
	}

	// page content + cover
	var pages []db.Page
	f.base.db.Select("content, coverUrl").Find(&pages)
	for _, page := range pages {
		for _, file := range extractUploadUrls(page.Content) {
			usedFiles = append(usedFiles, file)
		}
		// 页面封面也是被引用的文件，不能被清理
		if page.CoverUrl != "" && strings.HasPrefix(page.CoverUrl, "/upload/") {
			usedFiles = append(usedFiles, page.CoverUrl)
		}
	}

	// project cover url
	projectCoverFiles := make([]string, 0)
	f.base.db.Model(&db.Project{}).Where("coverUrl is not null and coverUrl != ''").Pluck("coverUrl", &projectCoverFiles)
	for _, file := range projectCoverFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)
		}
	}

	// sys config favicon
	if sysConfigVo.Favicon != "" && strings.HasPrefix(sysConfigVo.Favicon, "/upload/") {
		usedFiles = append(usedFiles, sysConfigVo.Favicon)
	}

	// user avatar url
	userAvatarFiles := make([]string, 0)
	f.base.db.Model(&db.User{}).Where("avatarUrl is not null and avatarUrl != ''").Pluck("avatarUrl", &userAvatarFiles)
	for _, file := range userAvatarFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)
		}
	}

	// user cover url
	userCoverFiles := make([]string, 0)
	f.base.db.Model(&db.User{}).Where("coverUrl is not null and coverUrl != ''").Pluck("coverUrl", &userCoverFiles)
	for _, file := range userCoverFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)
		}
	}

	// friend icon url
	friendIconFiles := make([]string, 0)
	f.base.db.Model(&db.Friend{}).Where("icon is not null and icon != ''").Pluck("icon", &friendIconFiles)
	for _, file := range friendIconFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFiles = append(usedFiles, file)

			// 友链图标上传时也会生成缩略图，一并标记为已使用
			ext := filepath.Ext(file)
			filenameWithoutExt := strings.TrimSuffix(file, ext)
			usedFiles = append(usedFiles, fmt.Sprintf("%s_thumb%s", filenameWithoutExt, ext))
		}
	}

	// unused files
	unusedFiles := make([]string, 0)
	for _, file := range uploadedFiles {
		if !slices.Contains(usedFiles, file) {
			unusedFiles = append(unusedFiles, file)
		}
	}

	// move unused files to removed dir
	for _, filePath := range unusedFiles {
		if filePath == "" || !strings.HasPrefix(filePath, "/upload/") {
			continue
		}

		filename := strings.TrimPrefix(filePath, "/upload/")
		dstPath := filepath.Join(removedDir, filename)
		// 文件可能位于子目录中（如 2024/05/11/xxx.jpg），先创建 removed 下对应的目录
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			f.base.log.Error().Msgf("创建目录异常: %v", err)
			continue
		}
		os.Rename(filepath.Join(uploadDir, filename), dstPath)
	}

	return SuccessResp(c, h{
		"num": len(unusedFiles),
	})
}

type fileRefInfo struct {
	ID        int32
	Type      string // memo | page | project | friend
	Title     string
	Content   string
	Slug      string
	Url       string
	CreatedAt *time.Time
	UserName  string
}

var uploadUrlRegex = regexp.MustCompile(`/upload/[^\s"'<>\)\\]+`)

func extractUploadUrls(text string) []string {
	matches := uploadUrlRegex.FindAllString(text, -1)
	result := make([]string, 0, len(matches))
	seen := make(map[string]bool)
	for _, match := range matches {
		// 去除结尾可能的标点
		match = strings.TrimRight(match, ".,;:!?)]}>")
		if !seen[match] {
			seen[match] = true
			result = append(result, match)
		}
	}
	return result
}

type memoFileExt struct {
	Video struct {
		Value string `json:"value"`
	} `json:"video"`
	Music struct {
		Id string `json:"id"`
	} `json:"music"`
}

// List godoc
//
//	@Tags		File
//	@Summary	获取文件列表
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Success	200			{object}	vo.FileListResp
//	@Router		/api/file/list [post]
func (f FileHandler) List(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	uploadDir := f.base.cfg.UploadDir

	// uploaded files
	uploadedFiles, err := fs_util.GetFileList(uploadDir)
	if err != nil {
		f.base.log.Error().Msgf("获取上传文件列表异常: %v", err)
		return FailRespWithMsg(c, Fail, "获取上传文件列表异常")
	}

	usedFilesMap, fileRefMap := f.buildFileRefs()

	// 加载原始文件名映射
	originalNames := make(map[string]string)
	var uploadFiles []db.UploadFile
	f.base.db.Find(&uploadFiles)
	for _, uf := range uploadFiles {
		originalNames[uf.Name] = uf.OriginalName
	}

	// build file list
	var fileList []vo.FileInfoVO
	var totalFiles, usedFiles, unusedFiles int

	for _, filename := range uploadedFiles {
		// skip thumb files, we'll only show original files
		if strings.HasSuffix(filename, "_thumb.jpg") || strings.HasSuffix(filename, "_thumb.jpeg") || strings.HasSuffix(filename, "_thumb.png") || strings.HasSuffix(filename, "_thumb.gif") || strings.HasSuffix(filename, "_thumb.webp") {
			continue
		}

		fileUrl := fmt.Sprintf("/upload/%s", filename)
		isUsed := usedFilesMap[fileUrl]

		info := fileRefMap[fileUrl]
		createdAt := info.CreatedAt
		if createdAt == nil {
			if stat, err := os.Stat(filepath.Join(uploadDir, filename)); err == nil {
				t := stat.ModTime()
				createdAt = &t
			}
		}

		fileList = append(fileList, vo.FileInfoVO{
			Url:          fileUrl,
			Name:         filename,
			OriginalName: originalNames[filename],
			IsUsed:       isUsed,
			IsS3:         false,
			Uploader:     info.UserName,
			RefType:      info.Type,
			RefId:        info.ID,
			RefTitle:     info.Title,
			RefContent:   info.Content,
			RefSlug:      info.Slug,
			RefUrl:       info.Url,
			CreatedAt:    createdAt,
		})

		totalFiles++
		if isUsed {
			usedFiles++
		} else {
			unusedFiles++
		}
	}

	// 按发布时间倒序，最新的在最前面
	slices.SortFunc(fileList, func(a, b vo.FileInfoVO) int {
		if a.CreatedAt == nil {
			return 1
		}
		if b.CreatedAt == nil {
			return -1
		}
		return b.CreatedAt.Compare(*a.CreatedAt)
	})

	return SuccessResp(c, vo.FileListResp{
		Files:       fileList,
		TotalFiles:  totalFiles,
		UsedFiles:   usedFiles,
		UnusedFiles: unusedFiles,
	})
}

// isThumbFile 判断是否为缩略图文件（列表中只展示原图）
func isThumbFile(name string) bool {
	for _, ext := range []string{".jpg", ".jpeg", ".png", ".gif", ".webp"} {
		if strings.HasSuffix(name, "_thumb"+ext) {
			return true
		}
	}
	return false
}

// buildFileRefs 构建所有被数据库引用的文件集合及引用来源信息
func (f FileHandler) buildFileRefs() (map[string]bool, map[string]fileRefInfo) {
	sysConfigVo := loadSysConfigVO(f.base.db)
	usedFilesMap := make(map[string]bool)
	fileRefMap := make(map[string]fileRefInfo)

	// 查询所有动态，用于关联文件与动态、发布者、发布时间
	var memos []db.Memo
	f.base.db.Select("id, title, content, createdAt, userId, imgs, ext").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, nickname")
		}).
		Find(&memos)

	for _, memo := range memos {
		uploader := ""
		if memo.User != nil {
			uploader = memo.User.Nickname
		}
		info := fileRefInfo{
			ID:        memo.Id,
			Type:      "memo",
			Title:     memo.Title,
			Content:   memo.Content,
			CreatedAt: memo.CreatedAt,
			UserName:  uploader,
		}

		// 图片
		if memo.Imgs != "" {
			for _, file := range strings.Split(memo.Imgs, ",") {
				if strings.HasPrefix(file, "/upload/") {
					usedFilesMap[file] = true
					fileRefMap[file] = info

					// 缩略图也标记为已使用，避免被清理
					ext := filepath.Ext(file)
					filenameWithoutExt := strings.TrimSuffix(file, ext)
					thumbFilename := fmt.Sprintf("%s_thumb%s", filenameWithoutExt, ext)
					usedFilesMap[thumbFilename] = true
				}
			}
		}

		// 视频 / 音乐
		var ext memoFileExt
		if memo.Ext != "" && memo.Ext != "{}" {
			_ = json.Unmarshal([]byte(memo.Ext), &ext)
		}
		if ext.Video.Value != "" && strings.HasPrefix(ext.Video.Value, "/upload/") {
			usedFilesMap[ext.Video.Value] = true
			fileRefMap[ext.Video.Value] = info
		}
		if ext.Music.Id != "" && strings.HasPrefix(ext.Music.Id, "/upload/") {
			usedFilesMap[ext.Music.Id] = true
			fileRefMap[ext.Music.Id] = info
		}
	}

	// 查询自定义页面，解析内容中的上传文件和封面
	var pages []db.Page
	f.base.db.Select("id, slug, title, content, coverUrl, createdAt").Find(&pages)
	for _, page := range pages {
		info := fileRefInfo{
			ID:        page.Id,
			Type:      "page",
			Title:     page.Title,
			Content:   page.Content,
			Slug:      page.Slug,
			CreatedAt: page.CreatedAt,
		}
		for _, file := range extractUploadUrls(page.Content) {
			usedFilesMap[file] = true
			fileRefMap[file] = info
		}
		// 页面封面也是被引用的文件，在列表中标记为已使用
		if page.CoverUrl != "" && strings.HasPrefix(page.CoverUrl, "/upload/") {
			usedFilesMap[page.CoverUrl] = true
			fileRefMap[page.CoverUrl] = info
		}
	}

	// project cover url
	var projects []db.Project
	f.base.db.Select("id, name, url, coverUrl, createdAt").Where("coverUrl is not null and coverUrl != ''").Find(&projects)
	for _, project := range projects {
		file := project.CoverUrl
		if strings.HasPrefix(file, "/upload/") {
			usedFilesMap[file] = true
			fileRefMap[file] = fileRefInfo{
				ID:        project.Id,
				Type:      "project",
				Title:     project.Name,
				Url:       project.Url,
				CreatedAt: project.CreatedAt,
			}
		}
	}

	// sys config favicon
	if sysConfigVo.Favicon != "" && strings.HasPrefix(sysConfigVo.Favicon, "/upload/") {
		usedFilesMap[sysConfigVo.Favicon] = true
	}

	// user avatar url
	userAvatarFiles := make([]string, 0)
	f.base.db.Model(&db.User{}).Where("avatarUrl is not null and avatarUrl != ''").Pluck("avatarUrl", &userAvatarFiles)
	for _, file := range userAvatarFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFilesMap[file] = true
		}
	}

	// user cover url
	userCoverFiles := make([]string, 0)
	f.base.db.Model(&db.User{}).Where("coverUrl is not null and coverUrl != ''").Pluck("coverUrl", &userCoverFiles)
	for _, file := range userCoverFiles {
		if strings.HasPrefix(file, "/upload/") {
			usedFilesMap[file] = true
		}
	}

	// friend icon url
	var friends []db.Friend
	f.base.db.Select("id, name, url, icon, createdAt").Where("icon is not null and icon != ''").Find(&friends)
	for _, friend := range friends {
		file := friend.Icon
		if strings.HasPrefix(file, "/upload/") {
			usedFilesMap[file] = true
			fileRefMap[file] = fileRefInfo{
				ID:        friend.Id,
				Type:      "friend",
				Title:     friend.Name,
				Url:       friend.Url,
				CreatedAt: friend.CreatedAt,
			}

			// 缩略图也标记为已使用，避免被清理
			ext := filepath.Ext(file)
			filenameWithoutExt := strings.TrimSuffix(file, ext)
			usedFilesMap[fmt.Sprintf("%s_thumb%s", filenameWithoutExt, ext)] = true
		}
	}

	return usedFilesMap, fileRefMap
}

// RecycleList godoc
//
//	@Tags		File
//	@Summary	回收站文件列表
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Success	200			{object}	vo.RecycleListResp
//	@Router		/api/file/recycle/list [post]
func (f FileHandler) RecycleList(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	uploadDir := f.base.cfg.UploadDir
	removedDir := filepath.Join(uploadDir, "removed")

	files := make([]vo.RecycleFileVO, 0)
	if fs_util.Exists(removedDir) {
		usedFilesMap, fileRefMap := f.buildFileRefs()
		relPaths, err := fs_util.GetFileList(removedDir)
		if err != nil {
			f.base.log.Error().Msgf("获取回收站文件列表异常: %v", err)
			return FailRespWithMsg(c, Fail, "获取回收站文件列表异常")
		}
		for _, p := range relPaths {
			// 缩略图随原图一起恢复/删除，列表中不单独展示
			if isThumbFile(p) {
				continue
			}
			info, err := os.Stat(filepath.Join(removedDir, filepath.FromSlash(p)))
			if err != nil {
				continue
			}
			urlPath := fmt.Sprintf("/upload/%s", p)
			ref := fileRefMap[urlPath]
			modTime := info.ModTime()
			files = append(files, vo.RecycleFileVO{
				Path:       p,
				Name:       path.Base(p),
				Size:       info.Size(),
				ModTime:    &modTime,
				IsUsed:     usedFilesMap[urlPath],
				RefType:    ref.Type,
				RefId:      ref.ID,
				RefTitle:   ref.Title,
				RefContent: ref.Content,
				RefSlug:    ref.Slug,
				RefUrl:     ref.Url,
				Uploader:   ref.UserName,
			})
		}
	}

	// 按移入时间倒序
	slices.SortFunc(files, func(a, b vo.RecycleFileVO) int {
		if a.ModTime == nil {
			return 1
		}
		if b.ModTime == nil {
			return -1
		}
		return b.ModTime.Compare(*a.ModTime)
	})

	return SuccessResp(c, vo.RecycleListResp{Files: files, Total: len(files)})
}

// validateRecyclePath 校验回收站操作的相对路径，合法返回清理后的路径
func validateRecyclePath(p string) string {
	p = strings.Trim(strings.TrimPrefix(p, "/upload/"), "/")
	if p == "" || strings.Contains(p, "..") || strings.Contains(p, "\\") {
		return ""
	}
	return p
}

// RecycleRestore godoc
//
//	@Tags		File
//	@Summary	从回收站恢复文件到原位置
//	@Param		x-api-token	header	string			true	"登录TOKEN"
//	@Param		object		body	vo.RecycleOperateReq	true	"要恢复的文件路径列表"
//	@Success	200
//	@Router		/api/file/recycle/restore [post]
func (f FileHandler) RecycleRestore(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	var req vo.RecycleOperateReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}
	if len(req.Paths) == 0 {
		return FailRespWithMsg(c, Fail, "未指定要恢复的文件")
	}

	uploadDir := f.base.cfg.UploadDir
	removedDir := filepath.Join(uploadDir, "removed")

	restored := 0
	for _, rawPath := range req.Paths {
		p := validateRecyclePath(rawPath)
		if p == "" {
			continue
		}
		srcPath := filepath.Join(removedDir, filepath.FromSlash(p))
		dstPath := filepath.Join(uploadDir, filepath.FromSlash(p))
		if !fs_util.Exists(srcPath) || fs_util.Exists(dstPath) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			f.base.log.Error().Msgf("恢复文件创建目录异常: %v", err)
			continue
		}
		if err := os.Rename(srcPath, dstPath); err != nil {
			f.base.log.Error().Msgf("恢复文件异常: %v", err)
			continue
		}
		restored++

		// 连带恢复对应的缩略图
		ext := filepath.Ext(p)
		thumbRel := strings.TrimSuffix(p, ext) + "_thumb" + ext
		thumbSrc := filepath.Join(removedDir, filepath.FromSlash(thumbRel))
		thumbDst := filepath.Join(uploadDir, filepath.FromSlash(thumbRel))
		if fs_util.Exists(thumbSrc) {
			_ = os.MkdirAll(filepath.Dir(thumbDst), 0755)
			os.Rename(thumbSrc, thumbDst)
		}
	}

	return SuccessResp(c, h{
		"num": restored,
	})
}

// RecycleClear godoc
//
//	@Tags		File
//	@Summary	清空回收站（paths 为空时清空全部，否则只删除指定文件）
//	@Param		x-api-token	header	string			true	"登录TOKEN"
//	@Param		object		body	vo.RecycleOperateReq	true	"要删除的文件路径列表"
//	@Success	200
//	@Router		/api/file/recycle/clear [post]
func (f FileHandler) RecycleClear(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	var req vo.RecycleOperateReq
	_ = c.Bind(&req) // 清空全部时 body 可以为空

	removedDir := filepath.Join(f.base.cfg.UploadDir, "removed")
	removed := 0

	if len(req.Paths) == 0 {
		// 清空整个回收站
		if fs_util.Exists(removedDir) {
			if paths, err := fs_util.GetFileList(removedDir); err == nil {
				removed = len(paths)
			}
		}
		if err := os.RemoveAll(removedDir); err != nil {
			f.base.log.Error().Msgf("清空回收站异常: %v", err)
			return FailRespWithMsg(c, Fail, "清空回收站异常")
		}
		if err := os.MkdirAll(removedDir, 0755); err != nil {
			f.base.log.Error().Msgf("重建回收站目录异常: %v", err)
			return FailRespWithMsg(c, Fail, "清空回收站异常")
		}
	} else {
		// 只删除指定文件（连同缩略图）
		for _, rawPath := range req.Paths {
			p := validateRecyclePath(rawPath)
			if p == "" {
				continue
			}
			if os.Remove(filepath.Join(removedDir, filepath.FromSlash(p))) == nil {
				removed++
			}
			ext := filepath.Ext(p)
			thumbRel := strings.TrimSuffix(p, ext) + "_thumb" + ext
			os.Remove(filepath.Join(removedDir, filepath.FromSlash(thumbRel)))
		}
	}

	return SuccessResp(c, h{
		"num": removed,
	})
}

type PreSignedReq struct {
	ContentType string `json:"contentType,omitempty"` //图片mime类型
	Filename    string `json:"filename,omitempty"`    //原始文件名，用于保留扩展名
}

type s3PresignedResp struct {
	PreSignedUrl string `json:"preSignedUrl,omitempty"` //S3预签名上传地址
	ImageUrl     string `json:"imageUrl,omitempty"`     //实际的图片地址
}

// S3PreSigned godoc
//
//	@Tags		File
//	@Summary	S3预签名
//	@Accept		json
//	@Produce	json
//	@Param		object		body		PreSignedReq	true	"S3预签名"
//	@Param		x-api-token	header		string			true	"登录TOKEN"
//	@Success	200			{object}	s3PresignedResp
//	@Router		/api/file/s3PreSigned [post]
func (f FileHandler) S3PreSigned(c echo.Context) error {
	var req PreSignedReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	sysConfigVo := loadSysConfigVO(f.base.db)

	cfg, err := config.LoadDefaultConfig(
		c.Request().Context(),
		config.WithRegion(sysConfigVo.S3.Region),
		config.WithEndpointResolver(
			aws.EndpointResolverFunc(
				func(service, region string) (aws.Endpoint, error) {
					return aws.Endpoint{URL: sysConfigVo.S3.Endpoint}, nil
				},
			),
		),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				sysConfigVo.S3.AccessKey,
				sysConfigVo.S3.SecretKey,
				"",
			),
		),
	)
	if err != nil {
		f.base.log.Error().Msgf("无法加载SDK配置, %s", err)
		return FailRespWithMsg(c, Fail, err.Error())
	}

	client := s3.NewFromConfig(cfg)
	presignedClient := s3.NewPresignClient(client)

	// 保留原始扩展名：优先取原始文件名的后缀，取不到时根据 ContentType 推断
	ext := strings.ToLower(filepath.Ext(req.Filename))
	if matched, _ := regexp.MatchString(`^\.[a-z0-9]{1,10}$`, ext); !matched {
		if exts, err := mime.ExtensionsByType(req.ContentType); err == nil && len(exts) > 0 {
			ext = exts[0]
		} else {
			ext = ""
		}
	}

	key := fmt.Sprintf(
		"moments/%s/%s%s",
		time.Now().Format("2006/01/02"),
		strings.ReplaceAll(uuid.NewString(), "-", ""),
		ext,
	)
	presignedResult, err := presignedClient.PresignPutObject(
		c.Request().Context(),
		&s3.PutObjectInput{
			Bucket:      aws.String(sysConfigVo.S3.Bucket),
			Key:         aws.String(key),
			ContentType: aws.String(req.ContentType),
		},
		func(opts *s3.PresignOptions) {
			opts.Expires = time.Minute * 5
		},
	)

	if err != nil {
		f.base.log.Error().Msgf("无法获取预签名URL, %s", err)
		return FailRespWithMsg(c, Fail, fmt.Sprintf("无法获取预签名URL, %s", err))
	}

	// 记录 S3 object key 与原始文件名的映射
	if req.Filename != "" {
		now := time.Now()
		f.base.db.Save(&db.UploadFile{
			Name:         key,
			OriginalName: filepath.Base(req.Filename),
			CreatedAt:    &now,
		})
	}

	return SuccessResp(
		c,
		s3PresignedResp{
			PreSignedUrl: presignedResult.URL,
			ImageUrl:     fmt.Sprintf("%s/%s", sysConfigVo.S3.Domain, key),
		},
	)
}

// Delete godoc
//
//	@Tags		File
//	@Summary	删除单个文件
//	@Accept		json
//	@Produce	json
//	@Param		x-api-token	header	string	true	"登录TOKEN"
//	@Param		object		body	vo.DeleteFileReq	true	"删除文件请求"
//	@Success	200
//	@Router		/api/file/delete [post]
func (f FileHandler) Delete(c echo.Context) error {
	context := c.(CustomContext)
	currentUser := context.CurrentUser()
	if currentUser == nil || currentUser.Id != 1 {
		return FailRespWithMsg(c, Fail, "需要先登录")
	}

	var req vo.DeleteFileReq
	if err := c.Bind(&req); err != nil {
		return FailResp(c, ParamError)
	}

	if !strings.HasPrefix(req.Url, "/upload/") {
		return FailRespWithMsg(c, Fail, "只能删除本地上传的文件")
	}

	uploadDir := f.base.cfg.UploadDir
	removedDir := filepath.Join(uploadDir, "removed")
	if err := os.MkdirAll(removedDir, 0755); err != nil {
		f.base.log.Error().Msgf("创建删除文件目录异常: %v", err)
		return FailRespWithMsg(c, Fail, "创建删除文件目录异常")
	}

	filename := strings.TrimPrefix(req.Url, "/upload/")
	if filename == "" || strings.Contains(filename, "..") || strings.HasPrefix(filename, "/") || strings.Contains(filename, "\\") {
		return FailRespWithMsg(c, Fail, "文件名包含非法字符")
	}
	srcPath := filepath.Join(uploadDir, filename)
	dstPath := filepath.Join(removedDir, filename)

	if !fs_util.Exists(srcPath) {
		return FailRespWithMsg(c, Fail, "文件不存在")
	}

	// 文件可能位于子目录中（如 2024/05/11/xxx.jpg），先创建 removed 下对应的目录
	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		f.base.log.Error().Msgf("创建目录异常: %v", err)
		return FailRespWithMsg(c, Fail, "创建目录异常")
	}

	// 移动文件
	if err := os.Rename(srcPath, dstPath); err != nil {
		f.base.log.Error().Msgf("移动文件异常: %v", err)
		return FailRespWithMsg(c, Fail, "移动文件异常")
	}

	// 尝试移动对应的缩略图
	ext := filepath.Ext(filename)
	filenameWithoutExt := strings.TrimSuffix(filename, ext)
	thumbFilename := fmt.Sprintf("%s_thumb%s", filenameWithoutExt, ext)
	thumbSrcPath := filepath.Join(uploadDir, thumbFilename)
	thumbDstPath := filepath.Join(removedDir, thumbFilename)

	if fs_util.Exists(thumbSrcPath) {
		_ = os.MkdirAll(filepath.Dir(thumbDstPath), 0755)
		os.Rename(thumbSrcPath, thumbDstPath)
	}

	return SuccessResp(c, h{})
}

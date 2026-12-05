package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"benkyou_go/internal/server"
)

const MaxUploadSize = 2 * 1024 * 1024

type MediaService struct{}

func mediaDir(avatar bool) string {
	dir := server.Instance().Config.Media.Images
	if avatar {
		dir = filepath.Join(dir, "avatar")
	}
	return dir
}

func imageURL(name string, avatar bool) string {
	base := strings.TrimRight(server.Instance().Config.Media.URL, "/")
	if avatar {
		base += "/avatar"
	}
	return base + "/" + name
}

func (MediaService) Upload(userID int64, file *multipart.FileHeader, avatar bool) (string, error) {
	if file == nil || file.Size == 0 {
		return "", badRequest("请上传文件!")
	}
	if file.Size >= MaxUploadSize {
		return "", badRequest("文件大小不能大于2MB")
	}
	src, err := file.Open()
	if err != nil {
		return "", uploadError(err)
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, MaxUploadSize))
	if err != nil {
		return "", uploadError(err)
	}
	if len(data) >= MaxUploadSize {
		return "", badRequest("文件大小不能大于2MB")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	types := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".bmp": "image/bmp"}
	if !avatar {
		types[".webp"] = "image/webp"
	}
	if types[ext] == "" || types[ext] != http.DetectContentType(data) {
		return "", badRequest("请上传.jpg或者.png的图片")
	}
	dir := mediaDir(avatar)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", uploadError(err)
	}
	for timestamp := time.Now().UnixMilli(); ; timestamp++ {
		name := fmt.Sprintf("%d_%d%s", userID, timestamp, ext)
		path := filepath.Join(dir, name)
		dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", uploadError(err)
		}
		_, err = dst.Write(data)
		closeErr := dst.Close()
		if err != nil || closeErr != nil {
			os.Remove(path)
			return "", uploadError(errors.Join(err, closeErr))
		}
		return imageURL(name, avatar), nil
	}
}

func uploadError(err error) error {
	return &BusinessError{Code: 400, Msg: "上传失败", Data: err.Error()}
}

func ownedFile(userID int64, name string, avatar bool) (string, error) {
	if !strings.HasPrefix(name, strconv.FormatInt(userID, 10)+"_") {
		return "", badRequest("非当前用户上传的图片")
	}
	if filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return "", badRequest("错误的文件名称!")
	}
	path := filepath.Join(mediaDir(avatar), name)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", badRequest("错误的文件名称!")
	}
	return path, nil
}

func (MediaService) Delete(userID int64, name string, avatar bool) error {
	path, err := ownedFile(userID, name, avatar)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return badRequest("删除失败")
	}
	return nil
}

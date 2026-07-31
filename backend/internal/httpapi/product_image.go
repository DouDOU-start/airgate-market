package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	maxProductImageBytes        = 5 << 20
	maxProductImageRequestBytes = maxProductImageBytes + (1 << 20)
	productImageURLPrefix       = "/api/v1/product-images/"
)

var (
	errEmptyProductImage   = errors.New("商品图片不能为空")
	errLargeProductImage   = errors.New("商品图片不能超过 5MB")
	errInvalidProductImage = errors.New("仅支持 JPG 或 PNG 图片")
	productImageNameRE     = regexp.MustCompile(`^[a-f0-9]{32}\.(jpg|png)$`)
)

func (s *Server) uploadProductImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxProductImageRequestBytes)
	header, err := c.FormFile("image")
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_image", "请选择不超过 5MB 的 JPG 或 PNG 图片")
		return
	}
	if header.Size <= 0 {
		writeError(c, http.StatusBadRequest, "empty_image", errEmptyProductImage.Error())
		return
	}
	if header.Size > maxProductImageBytes {
		writeError(c, http.StatusRequestEntityTooLarge, "image_too_large", errLargeProductImage.Error())
		return
	}

	file, err := header.Open()
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_image", "读取商品图片失败")
		return
	}
	defer file.Close()

	body, extension, err := readProductImage(file)
	if err != nil {
		status := http.StatusBadRequest
		code := "invalid_image"
		if errors.Is(err, errLargeProductImage) {
			status = http.StatusRequestEntityTooLarge
			code = "image_too_large"
		}
		writeError(c, status, code, err.Error())
		return
	}
	if err := os.MkdirAll(s.cfg.ProductImageDir, 0o750); err != nil {
		mapError(c, err)
		return
	}
	name, err := randomProductImageName(extension)
	if err != nil {
		mapError(c, err)
		return
	}
	path := filepath.Join(s.cfg.ProductImageDir, name)
	output, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		mapError(c, err)
		return
	}
	if _, err = output.Write(body); err == nil {
		err = output.Close()
	} else {
		_ = output.Close()
	}
	if err != nil {
		_ = os.Remove(path)
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"image_url": productImageURLPrefix + name})
}

func (s *Server) getProductImage(c *gin.Context) {
	name := c.Param("filename")
	if !validProductImageName(name) {
		writeError(c, http.StatusNotFound, "not_found", "商品图片不存在")
		return
	}
	file, err := os.Open(filepath.Join(s.cfg.ProductImageDir, name))
	if err != nil {
		if os.IsNotExist(err) {
			writeError(c, http.StatusNotFound, "not_found", "商品图片不存在")
			return
		}
		mapError(c, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeError(c, http.StatusNotFound, "not_found", "商品图片不存在")
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", mime.TypeByExtension(filepath.Ext(name)))
	http.ServeContent(c.Writer, c.Request, name, info.ModTime(), file)
}

func (s *Server) deleteProductImage(c *gin.Context) {
	name := c.Param("filename")
	if !validProductImageName(name) {
		writeError(c, http.StatusBadRequest, "invalid_image", "商品图片名称无效")
		return
	}
	imageURL := productImageURLPrefix + name
	inUse, err := s.store.ProductImageInUse(c.Request.Context(), imageURL)
	if err != nil {
		mapError(c, err)
		return
	}
	if inUse {
		writeError(c, http.StatusConflict, "image_in_use", "商品图片仍在使用中")
		return
	}
	if err := os.Remove(filepath.Join(s.cfg.ProductImageDir, name)); err != nil && !os.IsNotExist(err) {
		mapError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func readProductImage(reader io.Reader) ([]byte, string, error) {
	body, err := io.ReadAll(io.LimitReader(reader, maxProductImageBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) == 0 {
		return nil, "", errEmptyProductImage
	}
	if len(body) > maxProductImageBytes {
		return nil, "", errLargeProductImage
	}
	extension := ""
	switch http.DetectContentType(body) {
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	default:
		return nil, "", errInvalidProductImage
	}
	return body, extension, nil
}

func randomProductImageName(extension string) (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer) + extension, nil
}

func validProductImageName(name string) bool {
	return productImageNameRE.MatchString(name) && filepath.Base(name) == name
}

func validProductImageURL(raw string) bool {
	if !strings.HasPrefix(raw, productImageURLPrefix) {
		return false
	}
	return validProductImageName(strings.TrimPrefix(raw, productImageURLPrefix))
}

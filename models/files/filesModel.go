package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"

	"github.com/tencentyun/cos-go-sdk-v5"
)

type FilesModel struct {
	Content    []byte
	File       multipart.File
	FileHeader *multipart.FileHeader
}

// UploadFile 上传文件到腾讯云COS
// 返回文件的URL和可能的错误
func (f *FilesModel) UploadFile() (string, error) {
	// 检查文件是否存在
	if f.Content == nil || f.FileHeader == nil {
		log.Printf("文件内容为空，无法上传")
		return "", errors.New("文件内容为空，无法上传")
	}

	log.Printf("开始上传文件，文件名: %s，文件大小: %d字节", f.FileHeader.Filename, len(f.Content))

	// 上传文件到云盘
	fileURL, err := uploadToCloud(f.Content, f.FileHeader)
	if err != nil {
		log.Printf("上传文件到云盘失败: %v", err)
		return "", err
	}

	log.Printf("文件上传成功: %s", fileURL)
	return fileURL, nil
}

// uploadToCloud 上传文件到腾讯云COS
// 参数:
// - content: 要上传的文件内容
// - fileHeader: 文件头信息
// 返回值:
// - string: 上传成功后的文件URL
// - error: 上传过程中可能出现的错误
func uploadToCloud(content []byte, fileHeader *multipart.FileHeader) (string, error) {
	// 上传文件到云盘
	// 返回文件URL
	cosURL := "https://mylife-1314077092.cos.ap-shanghai.myqcloud.com"
	u, err := url.Parse(cosURL)
	if err != nil {
		log.Printf("解析COS URL失败: %v", err)
		return "", fmt.Errorf("解析COS URL失败: %w", err)
	}

	b := &cos.BaseURL{BucketURL: u}
	client := cos.NewClient(b, &http.Client{
		Transport: &cos.AuthorizationTransport{
			// 通过环境变量获取密钥
			// 注意：生产环境中应该使用环境变量而不是硬编码密钥
			// SecretID: os.Getenv("COS_SECRETID"),
			// SecretKey: os.Getenv("COS_SECRETKEY"),
			// 临时使用硬编码密钥，生产环境请替换
			SecretID:  "AKIDs392hQyJfzJQIya3MUN2TgeZRMWd5Sde",
			SecretKey: "Yv8D7oNp6GEyXt250kGYeXCdqqcCaliQ",
		},
	})
	// 生成唯一的文件名
	//timestamp := time.Now().UnixNano() / int64(time.Millisecond)
	//ext := path.Ext(fileHeader.Filename)
	key := fmt.Sprintf("avatar/%s", fileHeader.Filename)

	// 上传文件
	obj := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: fileHeader.Header.Get("Content-Type"),
		},
	}

	// 使用PutObject方法上传文件
	_, err = client.Object.Put(
		context.Background(), key, bytes.NewReader(content), obj,
	)
	if err != nil {
		log.Printf("文件上传到COS失败: %v", err)
		return "", fmt.Errorf("文件上传到COS失败: %w", err)
	}

	// 构造文件URL
	fileURL := fmt.Sprintf("%s/%s", cosURL, key)
	return fileURL, nil
}

package validation

import (
	"fmt"
	"strings"
	"user-management-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitValidator() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("failed to get validator engine")
	}

	RegisterCustomValidation(v)
	return nil
}

func HandleValidationErrors(err error) gin.H {
	if validationError, ok := err.(validator.ValidationErrors); ok {
		errors := make(map[string]string)

		for _, e := range validationError {
			root := strings.Split(e.Namespace(), ".")[0]

			rawPath := strings.TrimPrefix(e.Namespace(), root+".")

			parts := strings.Split(rawPath, ".")

			for i, part := range parts {
				if strings.Contains(part, "[") {
					idx := strings.Index(part, "[")
					base := utils.CamelToSnake(part[:idx])
					index := part[idx:]
					parts[i] = base + index
				} else {
					parts[i] = utils.CamelToSnake(part)
				}
			}

			fieldPath := strings.Join(parts, ".")

			switch e.Tag() {
			case "gt":
				errors[fieldPath] = fmt.Sprintf("%s phai lon hon %s", fieldPath, e.Param())
			case "lt":
				errors[fieldPath] = fmt.Sprintf("%s phai nho hon %s", fieldPath, e.Param())
			case "gte":
				errors[fieldPath] = fmt.Sprintf("%s phai lon hon hoac bang %s", fieldPath, e.Param())
			case "lte":
				errors[fieldPath] = fmt.Sprintf("%s phai nho hon hoac bang $s", fieldPath, e.Param())
			case "uuid":
				errors[fieldPath] = fmt.Sprintf("%s phai la UUID hop le", fieldPath)
			case "slug":
				errors[fieldPath] = fmt.Sprintf("%s phai la Slug hop le", fieldPath)
			case "min":
				errors[fieldPath] = fmt.Sprintf("%s phai nhieu hon %s ky tu", fieldPath, e.Param())
			case "max":
				errors[fieldPath] = fmt.Sprintf("%s phai it hon %s ky tu", fieldPath, e.Param())
			case "min_int":
				errors[fieldPath] = fmt.Sprintf("%s phai co gia tri lon hon %s", fieldPath, e.Param())
			case "max_int":
				errors[fieldPath] = fmt.Sprintf("%s phai co gia tri be hon %s", fieldPath, e.Param())
			case "oneof":
				allowedValues := strings.Join(strings.Split(e.Param(), " "), ", ")
				errors[fieldPath] = fmt.Sprintf("%s phai la 1 trong cac gia tri: %s", fieldPath, allowedValues)
			case "required":
				errors[fieldPath] = fmt.Sprintf("%s la bat buoc", fieldPath)
			case "search":
				errors[fieldPath] = fmt.Sprintf("%s chi duoc phep chu thuong, in hoa, so va khoang trang", fieldPath)
			case "email":
				errors[fieldPath] = fmt.Sprintf("%s phai dung dinh dang la email", fieldPath)
			case "datetime":
				errors[fieldPath] = fmt.Sprintf("%s phai dung dinh dang la nam, thang, ngay", fieldPath)
			case "email_advanced":
				errors[fieldPath] = fmt.Sprintf("%s nay trong danh sach bi cam", fieldPath)
			case "password_strong":
				errors[fieldPath] = fmt.Sprintf("%s phai it nhat 8 ky tu bao gom (chu thuong, chu in hoa, so va ky tu dac biet)", fieldPath)
			case "file_ext":
				allowedValues := strings.Join(strings.Split(e.Param(), " "), ", ")
				errors[fieldPath] = fmt.Sprintf("%s phai la 1 trong cac gia tri: %s", fieldPath, allowedValues)
			}
		}

		return gin.H{"error": errors}
	}

	return gin.H{
		"error":  "Yeu cau khong hop le",
		"detail": err.Error(),
	}
}

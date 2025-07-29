package method

import (
	"github.com/gin-gonic/gin"
	"goWatchYourself/models"
	"goWatchYourself/utils"
	"net/http"
)

// HandleTextReplace 处理文本替换请求
func HandleTextReplace(c *gin.Context) {
	var request models.TextReplaceRequest
	var err error

	// 绑定请求数据
	if err = c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, models.TextReplaceResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 检查文本是否为空
	if request.Text == "" {
		c.JSON(http.StatusBadRequest, models.TextReplaceResponse{
			Success: false,
			Message: "文本内容不能为空",
		})
		return
	}

	// 处理文本替换
	processedText := utils.ProcessText(request.Text)

	// 返回结果
	c.JSON(http.StatusOK, models.TextReplaceResponse{
		OriginalText:  request.Text,
		ProcessedText: processedText,
		Success:       true,
		Message:       "文本替换成功",
	})
}
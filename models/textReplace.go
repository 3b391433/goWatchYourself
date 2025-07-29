package models

// TextReplaceRequest 文本替换请求结构
type TextReplaceRequest struct {
	Text string `json:"text" form:"text" binding:"required"`
}

// TextReplaceResponse 文本替换响应结构
type TextReplaceResponse struct {
	OriginalText  string `json:"original_text"`
	ProcessedText string `json:"processed_text"`
	Success       bool   `json:"success"`
	Message       string `json:"message,omitempty"`
}
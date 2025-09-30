package openaiProcedure

import (
	"github.com/openai/openai-go"
)

type Service struct {
	openai *openai.Client
}

func Init(openai *openai.Client) *Service {
	return &Service{
		openai: openai,
	}
}

package openaiProcedure

import (
	"backend/type/payload"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bsthun/gut"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
)

func (r *Service) AnalyzeSlip(ctx context.Context, imageUrl string) (*payload.SlipData, error) {
	// * create openai messages for image analysis
	var messages []openai.ChatCompletionMessageParamUnion

	// * add system message for json response
	systemContent := "Analyze the image to determine if it's a valid Thai payment slip. If it is, extract the transaction reference number, recipient name, amount (to 2 decimal places), transaction date/time, sender account number, sender account name, receiver account number, and transaction type. If it's not a valid Thai payment slip, return null. Respond with valid JSON only."
	messages = append(messages, openai.SystemMessage(systemContent))

	// * add user content parts
	var userContentParts []openai.ChatCompletionContentPartUnionParam

	// * add text prompt
	userContentParts = append(userContentParts, openai.TextContentPart("Analyze the following image:"))

	// * add image content
	userContentParts = append(userContentParts, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
		URL: imageUrl,
	}))

	// * add user message with content parts
	messages = append(messages, openai.ChatCompletionMessageParamUnion{
		OfUser: &openai.ChatCompletionUserMessageParam{
			Role: "user",
			Content: openai.ChatCompletionUserMessageParamContentUnion{
				OfArrayOfContentParts: userContentParts,
			},
		},
	})

	// * prepare chat completion request params
	chatParams := openai.ChatCompletionNewParams{
		Messages:  messages,
		Model:     "google/gemma-3-12b-it",
		MaxTokens: openai.Int(2048),
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
				Type: "json_schema",
				JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
					Name:        "payment_slip_analysis",
					Description: openai.String("Thai payment slip analysis result"),
					Schema: map[string]any{
						"type": "object",
						"properties": map[string]any{
							"result": map[string]any{
								"oneOf": []map[string]any{
									{
										"type": "null",
									},
									{
										"type": "object",
										"properties": map[string]any{
											"referenceNo": map[string]any{
												"type":        "string",
												"description": "Transaction reference number from the payment slip",
											},
											"recipientName": map[string]any{
												"type":        "string",
												"description": "Name of the recipient from the payment slip",
											},
											"amount": map[string]any{
												"type":        "number",
												"description": "Payment amount rounded to 2 decimal places",
											},
											"transactionTime": map[string]any{
												"type":        []interface{}{"string", "null"},
												"description": "Transaction date/time in ISO format or null if not found",
											},
											"fromAccountNo": map[string]any{
												"type":        []interface{}{"string", "null"},
												"description": "Sender's account number or null if not found",
											},
											"fromAccountName": map[string]any{
												"type":        []interface{}{"string", "null"},
												"description": "Sender's account name or null if not found",
											},
											"toAccountNo": map[string]any{
												"type":        []interface{}{"string", "null"},
												"description": "Receiver's account number or null if not found",
											},
											"transactionType": map[string]any{
												"type":        []interface{}{"string", "null"},
												"description": "Type of transaction or null if not found",
											},
										},
										"required": []string{"referenceNo", "recipientName", "amount"},
									},
								},
							},
						},
						"required": []string{"result"},
					},
					Strict: openai.Bool(true),
				},
			},
		},
	}

	// * call openai api with retry logic
	maxRetries := 3
	var chatCompletion *openai.ChatCompletion
	var err error

	for i := 0; i < maxRetries; i++ {
		chatCompletion, err = r.openai.Chat.Completions.New(ctx, chatParams)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			gut.Debug("openai retry %d due to error: %v", i+1, err)
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	if err != nil {
		return nil, gut.Err(false, fmt.Sprintf("failed to analyze image after %d retries", maxRetries), err)
	}

	// * validate response structure
	if len(chatCompletion.Choices) == 0 {
		return nil, gut.Err(false, "no choices returned from openai")
	}

	content := chatCompletion.Choices[0].Message.Content
	if content == "" {
		return nil, gut.Err(false, "empty content returned from openai")
	}

	// * parse json response
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, gut.Err(false, "invalid json response from openai", err)
	}

	// * extract result from json
	resultValue, ok := result["result"]
	if !ok {
		return nil, gut.Err(false, "missing result field in response", nil)
	}

	// * check if result is null (invalid Thai payment slip)
	if resultValue == nil {
		return nil, nil
	}

	// * convert result to SlipData
	resultBytes, err := json.Marshal(resultValue)
	if err != nil {
		return nil, gut.Err(false, "failed to marshal result", err)
	}

	var slipData payload.SlipData
	if err := json.Unmarshal(resultBytes, &slipData); err != nil {
		return nil, gut.Err(false, "failed to parse slip data", err)
	}

	// * validate slip data
	if slipData.ReferenceNo == "" || slipData.RecipientName == "" || slipData.Amount <= 0 {
		return nil, gut.Err(false, "incomplete payment slip data", nil)
	}

	// * parse transaction time if present
	if transTimeValue, ok := resultValue.(map[string]interface{})["transactionTime"]; ok && transTimeValue != nil {
		if timeStr, ok := transTimeValue.(string); ok && timeStr != "" {
			if parsedTime, err := time.Parse(time.RFC3339, timeStr); err == nil {
				slipData.TransactionTime = &parsedTime
			}
		}
	}

	return &slipData, nil
}

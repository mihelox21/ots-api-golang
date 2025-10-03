package utils

import "github.com/gofiber/fiber/v3"

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func SendSuccess(c fiber.Ctx, statusCode int, data interface{}, message ...string) error {
	response := SuccessResponse{
		Success: true,
		Data:    data,
	}
	if len(message) > 0 {
		response.Message = message[0]
	}
	return c.Status(statusCode).JSON(response)
}

func SendError(c fiber.Ctx, statusCode int, err error, message ...string) error {
	response := ErrorResponse{
		Success: false,
		Error:   err.Error(),
	}
	if len(message) > 0 {
		response.Message = message[0]
	}
	return c.Status(statusCode).JSON(response)
}

func SendSimpleError(c fiber.Ctx, statusCode int, message string) error {
	response := ErrorResponse{
		Success: false,
		Error:   message,
		Message: message,
	}
	return c.Status(statusCode).JSON(response)
}



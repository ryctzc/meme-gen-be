package handlers

import (
	"encoding/base64"
	"meme-gen-be/services"

	"github.com/gofiber/fiber/v2"
)

type MemeHandler struct {
	memeService *services.MemeService
}

// NewMemeHandler creates a new instance of MemeHandler
func NewMemeHandler(memeService *services.MemeService) *MemeHandler {
	return &MemeHandler{
		memeService: memeService,
	}
}

// MemeType represents the type of meme creation
type MemeType string

const (
	MemeTypeText     MemeType = "text"     // Text-only meme generation
	MemeTypeTemplate MemeType = "template" // Template-based meme generation
)

// CreateMemeRequest represents the unified request body for creating a meme
// Uses type discriminator to handle both text-only and template-based creation
type CreateMemeRequest struct {
	Type          MemeType `json:"type" validate:"required,oneof=text template"` // Type discriminator
	Description   string   `json:"description" validate:"required"`              // Text description (required for both types)
	TemplateImage string   `json:"template_image,omitempty"`                     // Base64 encoded template image (required for template type)
}

// CreateMemeResponse represents the response for meme creation
type CreateMemeResponse struct {
	ImageBase64 string `json:"image_base64"` // Base64 encoded image data
	MimeType    string `json:"mime_type"`    // MIME type (e.g., "image/png")
	DataURL     string `json:"data_url"`     // Data URL format for direct use in <img src>
}

// CreateMeme handles POST /memes requests
// @Summary      Create a new meme
// @Description  Create a new meme using either text-only or template-based generation. Use type="text" for text-only or type="template" for template-based. Returns the image as base64 encoded data.
// @Tags         memes
// @Accept       json
// @Produce      json
// @Param        request  body      CreateMemeRequest  true  "Meme creation request (type: 'text' or 'template')"
// @Success      200      {object}  CreateMemeResponse  "Meme created successfully"
// @Failure      400      {object}  map[string]string    "Bad request"
// @Failure      500      {object}  map[string]string    "Internal server error"
// @Router       /memes [post]
func (h *MemeHandler) CreateMeme(c *fiber.Ctx) error {
	var req CreateMemeRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate type discriminator
	if req.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "type is required (must be 'text' or 'template')",
		})
	}

	if req.Type != MemeTypeText && req.Type != MemeTypeTemplate {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "type must be either 'text' or 'template'",
		})
	}

	// Validate description is provided
	if req.Description == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "description is required",
		})
	}

	var result *services.MemeImageResult
	var err error

	// Route to appropriate service method based on type
	switch req.Type {
	case MemeTypeText:
		// Text-only meme generation
		result, err = h.memeService.CreateMemeFromText(req.Description)
	case MemeTypeTemplate:
		// Template-based meme generation
		if req.TemplateImage == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "template_image is required when type is 'template'",
			})
		}

		// Decode base64 template image
		templateImageBytes, decodeErr := base64.StdEncoding.DecodeString(req.TemplateImage)
		if decodeErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid template_image: must be base64 encoded",
			})
		}

		result, err = h.memeService.CreateMemeFromTemplate(req.Description, templateImageBytes)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid type",
		})
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Encode image as base64
	imageBase64 := base64.StdEncoding.EncodeToString(result.ImageData)

	// Create data URL for direct use in HTML img tags
	dataURL := "data:" + result.MimeType + ";base64," + imageBase64

	return c.JSON(CreateMemeResponse{
		ImageBase64: imageBase64,
		MimeType:    result.MimeType,
		DataURL:     dataURL,
	})
}

// GetMemeTemplates handles GET /memes/templates requests
// @Summary      Get meme templates
// @Description  Returns a list of available meme templates
// @Tags         memes
// @Accept       json
// @Produce      json
// @Success      200  {array}   string  "List of meme template URLs"
// @Router       /memes/templates [get]
func (h *MemeHandler) GetMemeTemplates(c *fiber.Ctx) error {
	templates := h.memeService.GetMemeTemplates()
	return c.JSON(templates)
}

package services

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/genai"
)

// MemeImageResult represents the result of meme generation
type MemeImageResult struct {
	ImageData []byte // Raw image bytes
	MimeType  string // MIME type of the image (e.g., "image/png")
}

// MemeService handles business logic for meme operations
type MemeService struct {
	client *genai.Client
}

// NewMemeService creates a new instance of MemeService
func NewMemeService() (*MemeService, error) {
	// fmt.Println("GOOGLE_API_KEY:")
	// fmt.Println(os.Getenv("GOOGLE_API_KEY"))
	ctx := context.Background()
	config := genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	}
	client, err := genai.NewClient(ctx, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to create genai client: %w", err)
	}

	return &MemeService{
		client: client,
	}, nil
}

// GetMemeTemplates returns a list of meme template URLs
func (s *MemeService) GetMemeTemplates() []string {
	return []string{
		"url1",
		"url2",
		"url3",
	}
}

// CreateMemeFromText generates a meme image from text description only
// Returns the image data and MIME type
func (s *MemeService) CreateMemeFromText(description string) (*MemeImageResult, error) {
	ctx := context.Background()

	contentConfig := genai.GenerateContentConfig{
		SystemInstruction: genai.Text("You are a meme generator. Be creative and funny. You will be given a description of a meme and you will need to generate a meme image based on the description.")[0],
	}

	result, err := s.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash-image",
		genai.Text(description),
		&contentConfig,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	return s.extractImageFromResponse(result)
}

// CreateMemeFromTemplate generates a meme by adding text to a template image
// Returns the image data and MIME type
func (s *MemeService) CreateMemeFromTemplate(description string, templateImage []byte) (*MemeImageResult, error) {
	ctx := context.Background()

	contentConfig := genai.GenerateContentConfig{
		SystemInstruction: genai.Text("You are a meme generator. You will be given a template image and text description. Add the text to the template image in a creative and funny way, following meme conventions.")[0],
	}

	// Create content with both image and text
	content := []*genai.Content{
		{
			Role: genai.RoleUser,
			Parts: []*genai.Part{
				{
					InlineData: &genai.Blob{
						Data:     templateImage,
						MIMEType: "image/png", // Default, could be detected from image
					},
				},
				{
					Text: description,
				},
			},
		},
	}

	result, err := s.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash-image",
		content,
		&contentConfig,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	return s.extractImageFromResponse(result)
}

// extractImageFromResponse is a helper to extract image data from the API response
func (s *MemeService) extractImageFromResponse(result *genai.GenerateContentResponse) (*MemeImageResult, error) {
	// Extract image from response
	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content generated")
	}

	for _, part := range result.Candidates[0].Content.Parts {
		if part.InlineData != nil {
			// Determine MIME type from the inline data
			mimeType := part.InlineData.MIMEType
			if mimeType == "" {
				mimeType = "image/png" // Default to PNG if not specified
			}

			return &MemeImageResult{
				ImageData: part.InlineData.Data,
				MimeType:  mimeType,
			}, nil
		}
	}

	return nil, fmt.Errorf("no image data found in response")
}

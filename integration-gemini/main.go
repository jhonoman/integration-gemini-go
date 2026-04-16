package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	geminiModel  = "gemini-2.5-flash"
	geminiAPIURL = "https://generativelanguage.googleapis.com/v1beta/models/" + geminiModel + ":generateContent"
)

// ── Gemini request/response types ────────────────────────────────────────────

type Part struct {
	Text       string      `json:"text,omitempty"`
	InlineData *InlineData `json:"inlineData,omitempty"`
}

type InlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// ── Helper: call Gemini API ───────────────────────────────────────────────────

func callGemini(apiKey string, contents []Content) (string, error) {
	body, err := json.Marshal(GeminiRequest{Contents: contents})
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s?key=%s", geminiAPIURL, apiKey)
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var gemResp GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&gemResp); err != nil {
		return "", err
	}

	if len(gemResp.Candidates) == 0 || len(gemResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response from Gemini")
	}
	return gemResp.Candidates[0].Content.Parts[0].Text, nil
}

// ── Handlers ─────────────────────────────────────────────────────────────────

func homeHandler(c *gin.Context) {
	c.String(http.StatusOK, "Hello World!")
}

func generateTextHandler(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			Contents []Content `json:"contents"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
			return
		}

		result, err := callGemini(apiKey, payload.Contents)
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred while generating content."})
			return
		}

		c.JSON(http.StatusOK, gin.H{"text": result})
	}
}

func generateFileHandler(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		prompt := c.PostForm("prompt")

		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer file.Close()

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
			return
		}

		mimeType := fileHeader.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		base64Data := base64.StdEncoding.EncodeToString(fileBytes)

		contents := []Content{
			{
				Parts: []Part{
					{Text: prompt},
					{InlineData: &InlineData{MimeType: mimeType, Data: base64Data}},
				},
			},
		}

		result, err := callGemini(apiKey, contents)
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred while generating content."})
			return
		}

		c.JSON(http.StatusOK, gin.H{"result": result})
	}
}

// ── Main ─────────────────────────────────────────────────────────────────────

func main() {
	_ = godotenv.Load()

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable is not set")
	}

	r := gin.Default()

	r.GET("/", homeHandler)
	r.POST("/generate-text", generateTextHandler(apiKey))
	r.POST("/generate-file", generateFileHandler(apiKey))

	log.Println("Server is running on port 3000")
	if err := r.Run(":3000"); err != nil {
		log.Fatal(err)
	}
}

/*
func main() {
    ctx := context.Background()
    // The client gets the API key from the environment variable `GEMINI_API_KEY`.
    client, err := genai.NewClient(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }

    result, err := client.Models.GenerateContent(
        ctx,
        "gemini-3-flash-preview",
        genai.Text("Explain how AI works in a few words"),
        nil,
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(result.Text())
}*/
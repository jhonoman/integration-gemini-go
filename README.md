# Integration Gemini Go

A simple Go web server that integrates with Google's Gemini AI API to generate text and process files.

## Prerequisites

- Go 1.19 or later
- A Google Gemini API key (get one from [Google AI Studio](https://makersuite.google.com/app/apikey))

## Setup

1. Clone or download this repository.

2. Install dependencies:
   ```
   go mod tidy
   ```

3. Create a `.env` file in the root directory and add your API key:
   ```
   GEMINI_API_KEY=your_api_key_here
   ```

## Running the Server

Run the server:
```
go run integration-gemini/main.go
```

The server will start on port 3000.

## API Endpoints

### GET /
Returns a simple "Hello World!" message.

### POST /generate-text
Generates text using Gemini AI.

**Request Body (JSON):**
```json
{
  "contents": [
    {
      "parts": [
        {
          "text": "Your prompt here"
        }
      ]
    }
  ]
}
```

**Response:**
```json
{
  "text": "Generated text response"
}
```

### POST /generate-file
Generates content based on a prompt and an uploaded file.

**Form Data:**
- `prompt`: The text prompt
- `file`: The file to upload

**Response:**
```json
{
  "result": "Generated content based on file and prompt"
}
```

## Environment Variables

- `GEMINI_API_KEY`: Your Google Gemini API key (required)

## Notes

- Ensure your API key has the necessary permissions for Gemini API access.
- The server uses the `gemini-2.5-flash` model by default.
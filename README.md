# Semantic Caching API Service

A Go service that provides semantic caching capabilities using OpenAI embeddings and MongoDB as a backend. This service allows client applications to cache responses based on semantic similarity of input text, rather than exact matches.

## Features

- Semantic caching using OpenAI's text-embedding-ada-002 model
- Sector-based partitioning for efficient similarity search
- MongoDB backend for persistent storage
- Configurable similarity threshold
- Health check endpoint

## Requirements

- Go 1.16 or higher
- MongoDB
- OpenAI API key

## Installation

1. Clone the repository:

```bash
git clone https://github.com/yourusername/semantic-cache.git
cd semantic-cache
```

2. Install dependencies:

```bash
go mod tidy
```

3. Configure environment variables:

Create a `.env` file in the root directory with the following variables:

```
# MongoDB Configuration
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=semantic_cache
MONGODB_COLLECTION=cache_entries

# OpenAI Configuration
OPENAI_API_KEY=your_openai_api_key_here

# Server Configuration
PORT=8080

# Cache Configuration
SIMILARITY_THRESHOLD=0.95
TOP_DIMENSIONS=8
```

## Running the Service

```bash
go run main.go
```

The service will start on the port specified in your `.env` file (default: 8080).

## API Endpoints

### POST /cache

Cache a text input and retrieve a semantically similar response if one exists.

This endpoint supports two main use cases:
1. **Cache Lookup**: Find semantically similar cached responses for an input text
2. **Cache Storage**: Explicitly store a new text-response pair in the cache

In both cases, the input is always stored in the cache (with or without a response) to build out the cache for future semantic matches. This helps improve the cache over time.

**Request Body:**

```json
{
  "text": "The input text to cache",
  "source_system": "service-name",
  "allow_fallback": true,
  "response": "Optional response to cache"
}
```

- `text`: The raw input string to cache
- `source_system`: The name of the calling service (e.g., "witty404")
- `allow_fallback`: Optional boolean (default true); if no match is found, allow a null or fallback response instead of returning an error
- `response`: Optional response to cache with the input

**Response:**

```json
{
  "cached": true,
  "response": "The cached response",
  "sector_key": "++--+-",
  "similarity": 0.97
}
```

- `cached`: Boolean indicating whether a cached response was found
- `response`: The cached response (if found)
- `sector_key`: The sector key generated from the input embedding
- `similarity`: The cosine similarity score between the input and the cached entry (if found)

### GET /cache/health

Check the health of the service.

**Response:**

```json
{
  "status": "healthy",
  "mongodb": true,
  "openai": true,
  "timestamp": "2025-07-31T13:23:52Z"
}
```

- `status`: Overall status of the service ("healthy" or "degraded")
- `mongodb`: Boolean indicating whether MongoDB is accessible
- `openai`: Boolean indicating whether OpenAI API is accessible
- `timestamp`: Current server time

## How It Works

1. The service receives a text input from a client application.
2. It generates an embedding for the input using OpenAI's text-embedding-ada-002 model.
3. It computes a sector key from the embedding by taking the sign (+ or -) of the top N dimensions.
4. It queries MongoDB for previous entries with the same source and matching or adjacent sector keys.
5. It computes cosine similarity between the new embedding and the cached embeddings.
6. If a match is found above the configured similarity threshold, it returns the cached response.
7. It stores the new input, embedding, sector key, and any provided response in the cache.

## Architecture

The service is organized into the following packages:

- `api`: HTTP handlers for API endpoints
- `cache`: Core caching logic
- `config`: Configuration loading and management
- `db`: MongoDB connection and operations
- `embedding`: OpenAI embedding client
- `models`: Data models and DTOs
- `utils`: Utility functions for vector operations

## License

MIT

# 🍽️ Food Recommendation Engine

An intelligent semantic food recommendation system using local AI models (Ollama), vector embeddings (pgvector), and event-driven architecture (Kafka).

## 🎯 Features

- **Smart Semantic Search**: Understands natural language queries like "something sweet for birthday that's not cake"
- **Intelligent Query Parsing**: Uses Llama3.2 to extract intent and filters (price, category, dietary preferences)
- **Local AI Models**: Runs completely offline using Ollama (nomic-embed-text for embeddings, llama3.2 for parsing)
- **Hybrid Search**: Combines semantic similarity with price/category filters for precise recommendations
- **Event-Driven Architecture**: Kafka-based real-time menu item embedding pipeline
- **Vector Database**: PostgreSQL with pgvector for fast semantic similarity search

## 🏗️ Architecture

```
┌─────────────┐
│  User API   │
│   Request   │
└──────┬──────┘
       │
       ▼
┌──────────────────────────────────┐
│   FastAPI /recommend endpoint    │
└──────┬───────────────────────────┘
       │
       ├─► [1] Llama3.2 Query Parser
       │       Extract intent & filters
       │       (llama3.2)
       │
       ├─► [2] Embed Intent
       │       Generate vector
       │       (nomic-embed-text)
       │
       ├─► [3] Semantic Search
       │       Find similar items
       │       (pgvector)
       │
       └─► [4] Filter & Return Results
               Apply price constraints
               JSON response
```

## ⚡ Quick Start

### Prerequisites

- Docker & Docker Compose
- Python 3.9+ (for populate_menu.py)

### 1️⃣ Start Services

```bash
docker compose up -d --build
```

### 2️⃣ Pull Ollama Models (Required!)

```bash
# Embedding model for converting text to vectors
docker exec -it local_llm ollama pull nomic-embed-text

# LLM for parsing queries and extracting filters
docker exec -it local_llm ollama pull llama3.2
```

⏳ **This takes 5-10 minutes.** Monitor progress:

```bash
docker logs -f local_llm
```

### 3️⃣ Populate Menu

```bash
python populate_menu.py
```

This:

- Creates menu items in PostgreSQL
- Publishes Kafka events
- Embedding service processes events asynchronously
- Stores embeddings for semantic search

### 4️⃣ Test the API

```bash
# Simple query
curl "http://localhost:8000/recommend?query=cheesecake&limit=3"

# Natural language with constraints
curl "http://localhost:8000/recommend?query=healthy vegetarian under 15 dollars&limit=5"

# Cuisine + flavor search
curl "http://localhost:8000/recommend?query=spicy seafood pasta&limit=3"
```

## 📊 How It Works

### Query Flow Example

**User Input:** `"Something sweet for birthday that's not cake, under $10"`

**Step 1 - LLM Parsing (Llama3.2)**

```json
{
  "intent": "sweet dessert for celebration not cake",
  "max_price": 10
}
```

**Step 2 - Embedding (nomic-embed-text)**

- Converts "sweet dessert for celebration not cake" to a 768-dimensional vector

**Step 3 - Semantic Search (pgvector)**

- Finds items with similar embeddings:
  - "New York Cheesecake" (0.89 similarity)
  - "Tiramisu" (0.87 similarity)
  - "Mousse" (0.85 similarity)

**Step 4 - Filter & Return**

- Filters items under $10
- Returns top results sorted by relevance

## 🛠️ Services

| Service    | Port  | Purpose                                        |
| ---------- | ----- | ---------------------------------------------- |
| PostgreSQL | 5432  | Menu items + embeddings (pgvector)             |
| Kafka      | 9092  | Event streaming for embedding pipeline         |
| Ollama     | 11434 | LLM (llama3.2) + Embeddings (nomic-embed-text) |
| FastAPI    | 8000  | Recommendation API                             |

## 📁 Project Structure

```
food-recommendation-engine/
├── docker-compose.yml          # Service definitions
├── populate_menu.py             # Load menu items into system
├── config/
│   └── schema.sql              # PostgreSQL schema with pgvector
├── embedding-service/
│   ├── backend/
│   │   └── main.py            # FastAPI recommendation endpoint
│   ├── consumer/
│   │   └── main.py            # Kafka consumer for embedding pipeline
│   ├── common/
│   │   ├── database.py         # pgvector semantic search
│   │   ├── embedding_client.py # Ollama embeddings API
│   │   └── prompts.py          # LLM query parsing
│   └── requirements.txt
├── menu-service/
│   ├── cmd/
│   │   ├── api/               # Menu CRUD API
│   │   └── cli/               # CLI for Kafka publishing
│   └── internal/
│       ├── service/           # Business logic
│       ├── repository/        # Database access
│       └── handler/           # HTTP handlers
└── README.md
```

## 🔧 Configuration

### Environment Variables

Create `.env` in project root (optional, defaults provided):

```env
# PostgreSQL
POSTGRES_USER=admin
POSTGRES_PASSWORD=password123
POSTGRES_DB=foodflix-menu
DATABASE_URL=postgresql://admin:password123@pgvector:5432/foodflix-menu

# Kafka
KAFKA_BROKER_URL=kafka:29092

# API
API_HOST=127.0.0.1
API_PORT=8000
```

## 🧪 Testing

### Simple Queries

```bash
curl "http://localhost:8000/recommend?query=cheesecake&limit=3"
```

### Multi-Criteria Queries

```bash
curl "http://localhost:8000/recommend?query=light healthy salad&limit=5"
```

### Price-Filtered Queries

```bash
curl "http://localhost:8000/recommend?query=appetizers under 10 dollars&limit=5"
```

### Response Example

```json
{
  "recommendations": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "New York Cheesecake",
      "description": "A rich and creamy cheesecake with a graham cracker crust, topped with fresh berries.",
      "price": 8.99,
      "category": "Dessert",
      "similarity": 0.89
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "Tiramisu",
      "description": "Classic Italian dessert with layers of coffee-soaked ladyfingers and mascarpone cream.",
      "price": 9.0,
      "category": "Dessert",
      "similarity": 0.87
    }
  ]
}
```

## 🚀 Performance

| Operation            | Typical Time |
| -------------------- | ------------ |
| LLM Query Parsing    | 1-2s         |
| Embedding Generation | 0.5-1s       |
| pgvector Search      | 10-50ms      |
| **Total Latency**    | **2-4s**     |

### Optimization Tips

- Enable GPU in docker-compose.yml for 10x+ LLM speedup
- Cache popular queries
- Batch embedding generation during off-peak hours
- Increase pgvector index size for larger datasets

## 🐛 Troubleshooting

### Models Not Pulling

```bash
# Check Ollama container logs
docker logs -f local_llm

# Ensure sufficient disk space (5GB minimum)
# Restart Ollama if needed
docker restart local_llm
```

### API Timeouts

```bash
# Check if services are running
docker compose ps

# View API logs
docker logs -f embedding-service

# Test network connectivity
docker exec -it embedding-service ping ollama
```

### Menu Items Not Embedding

```bash
# Check Kafka topics
docker exec -it kafka kafka-topics.sh --bootstrap-server kafka:29092 --list

# View consumer logs
docker logs -f embedding-service

# Verify models are pulled
docker exec -it local_llm ollama list
```

## 🔌 API Documentation

### GET /recommend

**Parameters:**

- `query` (string, required): Natural language search query
- `limit` (int, optional, default=10): Maximum results to return

**Example Queries:**

- `"cheesecake"` - Simple item search
- `"light and refreshing salad"` - Attribute-based
- `"healthy vegetarian under 15 dollars"` - Multi-criteria
- `"something for birthday that's sweet and not cake"` - Complex natural language

**Response:** JSON array of recommendations with similarity scores (0-1)

## 📚 Tech Stack

- **Backend**: FastAPI, Python
- **Event Stream**: Apache Kafka
- **Database**: PostgreSQL with pgvector extension
- **AI/ML**: Ollama (Local LLMs)
- **Containerization**: Docker & Docker Compose
- **Menu API**: Go (Menu Service)

## 📝 License

MIT

## 🤝 Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## 📧 Support

For issues and questions, please open a GitHub issue or check for common solutions.

### Menu Item Embedding

When you run `populate_menu.py`:

1. Menu items are sent to PostgreSQL
2. Kafka events are published for each item
3. Embedding consumer receives events
4. Items are formatted and embedded with nomic-embed-text
5. Embeddings stored in PostgreSQL `menu_items.embedding` column

Menu item format: `"{name}. {description}. Category: {category}."`

## 🔐 Environment Variables

### Sample `.env` File for Local Development

Create a `.env` file in the project root with the following variables:

```env
# Project Name
COMPOSE_PROJECT_NAME=foodflix

# PostgreSQL (Local Development)
DATABASE_URL="postgresql://admin:password123@localhost:5432/foodflix-menu?sslmode=disable"

# Kafka (Local Development)
KAFKA_BROKER_URL="localhost:9092"
```

### Docker Compose Environment Variables

When running in Docker, services use these variables (automatically configured):

```env
# PostgreSQL (Docker Internal)
POSTGRES_USER=admin
POSTGRES_PASSWORD=password123
POSTGRES_DB=foodlix-menu
DATABASE_URL=postgresql://admin:password123@pgvector:5432/foodflix-menu

# Kafka (Docker Internal)
KAFKA_BROKER_URL=kafka:29092

# API
API_HOST=0.0.0.0
API_PORT=8000
```

**Note:** The `.env` file uses `localhost` for running services outside of Docker. Docker Compose internally uses service names (`pgvector`, `kafka`) when services communicate within the Docker network.

## Troubleshooting

### Ollama Models Not Pulling

- Check container status: `docker logs -f local_llm`
- Ensure sufficient disk space (models ~5GB total)
- Restart Ollama: `docker restart local_llm`

### Connection Timeouts

- Ensure containers are running: `docker compose ps`
- Check network connectivity: `docker exec -it local_llm ping ollama`
- Verify ports aren't in use: `netstat -tuln | grep 11434`

### Menu Items Not Embedding

- Verify Kafka is running: `docker exec -it kafka kafka-topics.sh --bootstrap-server kafka:29092 --list`
- Check embedding service logs: `docker logs -f embedding-service`
- Ensure both Ollama models are pulled

### API Returns "Using query as intent"

Usually means Ollama LLM parsing timed out or failed:

- Check Ollama service: `docker logs local_llm`
- Verify llama3.2 is pulled: `docker exec -it local_llm ollama list`
- Query will still work with raw intent

## API Endpoints

### GET /recommend

**Parameters:**

- `query` (string, required): Natural language search query
- `limit` (int, default=10): Maximum results to return

**Example Queries:**

- `cheesecake` - Simple item search
- `light and refreshing salad` - Attribute-based search
- `healthy vegetarian under 15 dollars` - Multi-criteria search
- `something spicy and seafood` - Category + flavor search

**Response:**

```json
{
  "recommendations": [
    {
      "id": "uuid",
      "name": "Item Name",
      "description": "Description",
      "price": 9.99,
      "category": "Category",
      "similarity": 0.85
    }
  ]
}
```

## Architecture Diagram

```
User API Request
    ↓
FastAPI /recommend endpoint
    ↓
1. Llama3.2 (Query Parser) → Extract intent & filters
    ↓
2. nomic-embed-text (Embeddings) → Convert to vector
    ↓
3. pgvector (Semantic Search) → Find similar items
    ↓
4. SQL Query (Price Filter) → Apply constraints
    ↓
JSON Results
```

## Local Development

### Run Embedding Service Locally (without Docker)

```bash
cd embedding-service
python -m pip install -r requirements.txt
python backend/main.py
```

### Run Consumer Locally

```bash
cd embedding-service
python consumer/main.py
```

### Database Connection

```bash
# Connect to PostgreSQL
psql -h localhost -U admin -d foodflix-menu

# View menu items
SELECT id, name, price, category FROM menu_items LIMIT 5;

# Check embeddings
SELECT id, name, embedding IS NOT NULL FROM menu_items LIMIT 5;
```

## Performance Notes

- **First query takes longer**: LLM parsing for query parsing adds ~2-5s
- **Embedding generation**: ~0.5-1s per document
- **Semantic search**: ~10-100ms for pgvector similarity
- **Total latency**: ~3-6s per API call (mostly LLM parsing)

### Optimization Tips

- Run Ollama on GPU for 10x+ speedup: Enable GPU in docker-compose.yml
- Batch embedding generation during off-peak hours
- Cache popular queries
- Increase pgvector index ef_construction for faster searches

## Next Steps

1. ✅ Start containers: `docker compose up -d`
2. ✅ Pull Ollama models (see step 2 above)
3. ✅ Populate menu: `python populate_menu.py`
4. ✅ Test API: See "Test the API" section
5. 🔄 Deploy to production (update Docker registry)

## 🎯 Inspiration

This project is inspired by **Zomato's AI-powered food search**, which revolutionized how users discover restaurants and menu items through natural language understanding. Like Zomato's intelligent search that understands queries like "something light but filling" or "spicy biryani near me," this engine demonstrates how semantic search combined with LLMs can create more intuitive food discovery experiences.

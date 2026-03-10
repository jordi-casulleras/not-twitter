# Skill: Go Hexagonal Architecture Enforcer

## Context
The project is a monorepo with `/backend` and `/frontend`. 
The Database is external (managed via docker-compose).

## Rules for Backend Development
1. **Core Domain (`/backend/internal/domain`):**
   - Contains Entities (structs) and Repository Interfaces (Ports).
   - **Strict Rule:** No imports from other internal packages. No SQL or JSON tags unless absolutely necessary.
   
2. **Application Logic (`/backend/internal/app`):**
   - Contains Services that implement business use cases.
   - Orchestrates the flow between Domain and Adapters.

3. **Adapters (`/backend/internal/adapter`):**
   - **`adapter/repository`**: SQL implementations (GORM/sqlx). Connects to the DB defined in docker-compose.
   - **`adapter/handler`**: HTTP/API logic (Gin/Fiber/Chi).
   
4. **Main Entry (`/backend/cmd/api/main.go`):**
   - This is where the "Dependency Injection" happens. 
   - Initialize the DB -> Initialize Repository -> Initialize Service -> Initialize Handler.

## Go Best Practices
- Use `New...` constructor functions for all structs.
- Accept interfaces, return structs.
- Pass `context.Context` through all layers.
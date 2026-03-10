# Not Twitter App

This is a comprehensive Twitter clone app built as a sandbox for AI-assisted development.
The codebase is structured as a monorepo containing a RESTful API backend and a Server-Side Rendered (SSR) / Static frontend.

## 🛠 Tech Stack

**Backend**
- **Go (Golang 1.24)**: High performance compiled language.
- **Gin Framework**: For HTTP routing and middleware.
- **pgx**: PostgreSQL driver and toolkit for Go.
- **PostgreSQL**: Relational database managing users, tweets, likes, and follows.
- **Hexagonal Architecture**: Separation of concerns divided into `domain`, `app` (use cases), and `adapter` (handlers, repositories).

**Frontend**
- **Astro**: Framework for fast and lightweight web delivery.
- **TypeScript**: Used for robust client-side scripting and type safety.
- **Vanilla CSS**: Global design system incorporating modern "Glassmorphism" aesthetics.

**DevOps**
- **Docker & Docker Compose**: Containerizing db, backend, and frontend environments logic into isolated networks.

## 🎯 Features & Status

### Technical Features
- **JWT Authentication**: Middleware validation, and `localStorage` token preservation on the client.
- **Cursor-based Pagination**: Optimal for handling infinite feeds in heavily active social networks without offset duplication.
- **Optimistic UI Updates**: Instant toggling states on the Frontend (e.g., likes) while performing background asynchronous API calls.
- **Dynamic Schema Initialization**: The database tables (`users`, `tweets`, `follows`, `likes`) recreate safely upon backend startup.
- **Intersection Observer**: Triggering the infinite scroll when the user reaches the bottom.

### Application Functionalities

**Implemented ✅**
- User registration and password hashing (bcrypt).
- User authentication (JWT based).
- Post a tweet (validation for null and 280 character limit).
- Global Feed (Infinite Scroll supported).
- Following Feed (Infinite Scroll supported).
- Like / Unlike tweets.
- Tracking Likes count and User "liked" state per tweet.

**Pending ⏳**
- Respond to a tweet with another tweet (parent to child relationship).
  - A tweet can have multiple responses.
  - A response can have multiple responses.
  - A response can be a response to a tweet or another response.
- Follow users.
- Unfollow users.
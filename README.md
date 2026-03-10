# Not Twitter 🐦

> ⚠️ **Note:** This is a "toy project" built entirely from scratch to test and experiment with AI-assisted software development.

## 📖 About the Project
"Not Twitter" is a simplified clone of a famous microblogging social network. It allows users to register, post messages ("tweets"), view a global feed or a feed filtered by the people they follow, and like other publications. The main goal has been to validate the design of robust architectures and modern best practices using AI assistants as pair-programmers.

## 🛠 Technologies Used
The project is built as a complete monorepo hosting both the Backend and Frontend, fully containerized via Docker.

**Backend:**
- **Go (Golang)**: Core language.
- **Gin**: Fast and lightweight HTTP framework.
- **pgx**: High-performance native driver for database interactions.
- **PostgreSQL**: Relational database.
- **JWT (JSON Web Tokens)**: Used for secure authentication and authorization.
- **Hexagonal Architecture (Ports and Adapters)**: To maintain a domain that is application-agnostic and highly testable.

**Frontend:**
- **Astro**: Modern web framework focused on speed and content delivery.
- **TypeScript & Vanilla JavaScript**: For client-side logic and build-time type safety.
- **Vanilla CSS**: Clean and organized styles composed of utilities and *Glassmorphism* effects.

**Infrastructure:**
- **Docker & Docker Compose**: Unified container orchestration and execution.

## 🚀 Local Setup

Follow these steps to spin up the entire ecosystem on your local machine:

1. **Clone the repository:**
   ```bash
   git clone <repo-url>
   cd not-twitter
   ```

2. **Start the containers with Docker Compose:**
   Make sure you have [Docker](https://www.docker.com/) installed on your system.
   ```bash
   docker compose up --build
   ```

3. **Access the Application:**
   - **Frontend UI:** Open your browser and navigate to [http://localhost:4321](http://localhost:4321).
   - **Backend API:** Exposed at [http://localhost:8080/api](http://localhost:8080/api).

Once in the frontend, you can register a new user and log in to start interacting with the social network!

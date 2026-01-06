# Docker Setup for Blog API

PostgreSQL database running in Docker, Go application running on host machine.

## 🐳 Quick Start

### Start PostgreSQL

Run PostgreSQL in Docker while developing the Go app locally:

```bash
# Start PostgreSQL
docker-compose up postgres -d

# Check if PostgreSQL is running
docker-compose ps

# View logs
docker-compose logs -f postgres

# Stop PostgreSQL
docker-compose down
```

**Database Connection Details:**
- Host: `localhost`
- Port: `5432`
- Database: `blogdb`
- User: `bloguser`
- Password: `blogpass123`

**Connection String (already in .env):**
```
postgres://bloguser:blogpass123@localhost:5432/blogdb?sslmode=disable
```

### Optional: pgAdmin (Database Management UI)

If you want a graphical interface to manage your database:

```bash
# Start both PostgreSQL and pgAdmin
docker-compose up -d

# Access pgAdmin at http://localhost:5050
# Email: admin@blogapi.com
# Password: admin123
```

**Add Server in pgAdmin:**
1. Right-click "Servers" → "Register" → "Server"
2. Name: `Blog API DB`
3. Connection tab:
   - Host: `postgres` (container name)
   - Port: `5432`
   - Database: `blogdb`
   - Username: `bloguser`
   - Password: `blogpass123`

## 🔧 Configuration

### Environment Variables (.env)

The `.env` file contains all configuration. Key variables:

```bash
# Database (matches docker-compose.yml)
DB_HOST=localhost          # Host machine connects to Docker on localhost
DB_PORT=5432
DB_USER=bloguser
DB_PASSWORD=blogpass123
DB_NAME=blogdb

# JWT
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRATION_HOURS=24
```

## 📦 Docker Commands

### PostgreSQL Management

```bash
# Start PostgreSQL
docker-compose up postgres -d

# Stop PostgreSQL
docker-compose stop postgres

# Remove PostgreSQL (keeps data)
docker-compose down

# Remove PostgreSQL and data
docker-compose down -v

# View PostgreSQL logs
docker-compose logs -f postgres

# Execute SQL directly
docker exec -it blog-api-postgres psql -U bloguser -d blogdb

# Backup database
docker exec blog-api-postgres pg_dump -U bloguser blogdb > backup.sql

# Restore database
docker exec -i blog-api-postgres psql -U bloguser blogdb < backup.sql
```

## 🗄️ Database Access

### Using psql CLI

```bash
# Connect to PostgreSQL
docker exec -it blog-api-postgres psql -U bloguser -d blogdb

# Run SQL commands
\dt          # List tables
\d users     # Describe users table
SELECT * FROM users;
\q           # Quit
```

### Using DBeaver / TablePlus / DataGrip

**Connection Settings:**
- Type: PostgreSQL
- Host: `localhost`
- Port: `5432`
- Database: `blogdb`
- Username: `bloguser`
- Password: `blogpass123`

## 🔒 Security Notes

**For Production:**

1. **Change default credentials** in `docker-compose.yml` and `.env`
2. **Use secrets management** (Docker secrets, Kubernetes secrets, AWS Secrets Manager)
3. **Enable SSL** (`DB_SSLMODE=require`)
4. **Use strong JWT secret** (32+ characters, random)
5. **Don't commit `.env`** to git (already in `.gitignore`)

## 🧹 Cleanup

```bash
# Stop all services
docker-compose down

# Remove all containers, networks, and volumes
docker-compose down -v

# Remove dangling images
docker image prune

# Remove all unused Docker resources
docker system prune -a
```

## 🐛 Troubleshooting

### Port 5432 already in use

```bash
# Check what's using port 5432
lsof -i :5432

# Stop local PostgreSQL (if installed)
brew services stop postgresql  # macOS
sudo systemctl stop postgresql # Linux
```

### Cannot connect to database

```bash
# Check if PostgreSQL is running
docker-compose ps

# Check health status
docker inspect blog-api-postgres | grep -A 5 Health

# View detailed logs
docker-compose logs postgres
```

### Permission denied errors

```bash
# Fix volume permissions
docker-compose down -v
docker volume rm project-07-rest-api_postgres_data
docker-compose up -d
```

## 📚 Resources

- [PostgreSQL Docker Hub](https://hub.docker.com/_/postgres)
- [pgAdmin Docker Hub](https://hub.docker.com/r/dpage/pgadmin4)
- [Docker Compose Docs](https://docs.docker.com/compose/)

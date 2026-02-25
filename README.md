# Development Setup

⚠️ **Important**: Before running the application, make sure to set up the database by following the [Database Migrations](#database-migrations) section below

### Using Air for Live Reload

This project uses Air for live reload during development. Here's how to get started:

1. Install Air:

```bash
go install github.com/cosmtrek/air@latest
```

2. Run the application with Air:

```bash
air
```

Air will automatically:

- Watch your Go files for changes
- Rebuild your application when files change
- Restart your server automatically
- Show build errors in a colorized format

To stop Air, press `Ctrl+C` in your terminal.

The project is already configured with a `.air.toml` file that:

- Watches the `cmd/api` directory
- Excludes test files and common directories
- Includes Go files, templates, and HTML files
- Uses colorized output for better visibility

### Environment Variables

For local development, you can optionally create a `.env` file with these variables (all have sensible defaults):

```bash
BASE_URL=http://localhost:8080
PORT=8080
JWT_SECRET=your-secret-key
```

### API Documentation

To generate the Swagger documentation, run:

```bash
swag init --dir cmd/api --parseDependency --parseInternal --parseDepth 1
```

The API documentation is available via Swagger UI at:

```
http://localhost:8080/swagger
```

This interactive documentation provides:

- Complete API endpoint listing
- Request/response schemas
- Try-it-out functionality
- Authentication details

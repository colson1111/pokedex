## Quick start without installing Go

### Option A: GitHub Codespaces (recommended)
1. Push this repo to GitHub.
2. In GitHub, click "Code" → "Codespaces" → "Create codespace on main".
3. The dev container installs Go automatically (see `.devcontainer/devcontainer.json`).
4. Run the server:
   ```bash
   go run .
   ```
5. Open the forwarded port 8080.
6. Try:
   ```bash
   curl "https://<forwarded-url>/api/v1/price?card=Magikarp+203&language=EN&grade=PSA+10"
   ```

### Option B: Docker (no Go locally)
```bash
docker build -t pokedex .
docker run --rm -p 8080:8080 pokedex
```
Then visit `http://localhost:8080/api/v1/price?card=Magikarp+203`.

### Option C: Download prebuilt artifact
- After pushing to GitHub, the CI will build a Linux binary (see Actions → Artifacts).
- Download `pokedex` and run:
  ```bash
  chmod +x pokedex
  ./pokedex
  ```

## Config
- `SERVER_ADDR` (default `:8080`)
- `CACHE_TTL_SECONDS` (default `300`)



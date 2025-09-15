
# Golang API template

This is the **Golang API template** in a single microservice-based architecture using **Golang**.

---
## Tech Stack

- **Golang**
- **Docker** (optional for containerization)
- **Ansible** (optional for IaC)
- **ESLint + Prettier** (code formatting/linting)

### 1. Clone the Repository

```bash
git clone git@bitbucket.org:cellcard/golang-template.git
cd golang-template
```

### 2. Install Dependencies

`go install`

### 3. Environment Configuration

Create a `.env` file based on `.env.dev`:

```
DB_HOST={DB_HOST}
DB_USER={DB_USER}
DB_PASS={DB_PASS}
DB_NAME={DB_NAME}
```

---

## Scripts

| Command | Description |
|--------|-------------|
| `./dev.sh` |Run in /src directory to start in dev mode (with CompileDaemon) |
| `go build` | Compile |

### 4. Generate Module

Navigate to the `script` directory and run the module generator script:

```bash
cd /script
./generate-module.sh <module_name>
```

Open the file: `./src/router/router.go` to register handler: `<ModuleNamePascalCase> *<module_name>.Handler`

```
type HandlerMoudles struct {
  <ModuleNamePascalCase> *<module_name>.Handler
}
```

Open the file: `./src/app/wire.go` to register provider: `<module_name>.ProviderSet`

```
func InitializedApp(db *gorm.DB) (*router.App, error) {
  wire.Build(
    router.InitializedRouter,

    <module_name>.ProviderSet,

    wire.Struct(new(router.HandlerMoudles), "*"),

    // main app
    router.RegisterRoutes,
  )
  return &router.App{}, nil
}
```

**Once registered, you can test the module by visiting: ** `http://localhost:8080/{module_name}`

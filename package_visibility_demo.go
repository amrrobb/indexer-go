package main

import (
	"fmt"

	// Import our own internal packages
	"indexer-go/internal/config"
	"indexer-go/internal/client"
)

// 🔍 DEEP DIVE: Package Organization and Visibility
// This demonstrates Go's package system and access control

func main() {
	fmt.Println("🔍 Go Package Organization and Visibility")
	fmt.Println("==========================================")

	fmt.Println("\n1️⃣ Package Visibility Rules:")
	demonstrateVisibilityRules()

	fmt.Println("\n2️⃣ Internal Package Protection:")
	demonstrateInternalPackages()

	fmt.Println("\n3️⃣ Package Structure Best Practices:")
	demonstratePackageStructure()

	fmt.Println("\n4️⃣ Common Package Patterns:")
	demonstratePackagePatterns()
}

// 1️⃣ Visibility Rules

// Exported (public) - starts with uppercase
type PublicStruct struct {
	PublicField  string // Exported field
	privateField int    // Unexported field (only accessible within this package)
}

// Exported method
func (p *PublicStruct) PublicMethod() string {
	return fmt.Sprintf("Public: %s, Private: %d", p.PublicField, p.privateField)
}

// Unexported method (private to this package)
func (p *PublicStruct) privateMethod() string {
	return "This is private"
}

// unexported struct (private to this package)
type privateStruct struct {
	data string
}

// Exported function
func CreatePublicStruct(public string, private int) *PublicStruct {
	return &PublicStruct{
		PublicField:  public,
		privateField: private,
	}
}

// unexported function (private to this package)
func internalHelper() string {
	return "Internal helper function"
}

func demonstrateVisibilityRules() {
	fmt.Println("📋 Go Visibility Rules:")
	fmt.Println("  • Uppercase names = Exported (public)")
	fmt.Println("  • Lowercase names = Unexported (private to package)")
	fmt.Println("  • Applies to: types, functions, methods, fields, constants, variables")

	// Create and use public struct
	ps := CreatePublicStruct("Hello", 42)
	fmt.Printf("  Public struct: %s\n", ps.PublicMethod())
	fmt.Printf("  Public field: %s\n", ps.PublicField)
	// fmt.Printf("  Private field: %d\n", ps.privateField) // ❌ Won't compile
	// ps.privateMethod() // ❌ Won't compile

	// Use internal helper
	helper := internalHelper()
	fmt.Printf("  Internal helper: %s\n", helper)

	fmt.Println("✅ Visibility is controlled by naming convention")
}

// 2️⃣ Internal Package Protection

func demonstrateInternalPackages() {
	fmt.Println("📋 Internal Package Protection:")
	fmt.Println("  • internal/ folders can only be imported by parent and sibling packages")
	fmt.Println("  • Prevents external projects from importing internal implementation")

	// We can use our internal packages because we're in the same project
	cfg := config.NewConfig()
	cfg.LoadFromEnv()

	chains := cfg.ListChains()
	fmt.Printf("  ✅ Can access internal/config: %v\n", chains)

	// Get a chain config to create a client
	if len(chains) > 0 {
		chainConfig, err := cfg.GetChain(chains[0])
		if err == nil {
			// Create client using internal/client package
			ethClient := client.NewEthereumClient(chainConfig)
			fmt.Printf("  ✅ Can access internal/client: %s client created\n", chains[0])

			// We can access exported methods
			config := ethClient.GetConfig()
			fmt.Printf("  ✅ Chain name: %s\n", config.Name)

			// But internal fields/methods are not accessible
			// ethClient.httpClient // ❌ Not exported
			// ethClient.requestID  // ❌ Not exported
		}
	}

	fmt.Println("  🔒 External projects cannot import our internal/ packages")
}

// 3️⃣ Package Structure Best Practices

func demonstratePackageStructure() {
	fmt.Println("📋 Package Structure Best Practices:")

	fmt.Println("\n🏗️ Our Project Structure:")
	fmt.Println("  indexer-go/")
	fmt.Println("  ├── go.mod                 # Module definition")
	fmt.Println("  ├── main.go                # Simple entry point")
	fmt.Println("  ├── cmd/")
	fmt.Println("  │   └── indexer/")
	fmt.Println("  │       └── main.go        # Application entry point")
	fmt.Println("  ├── internal/              # Private packages")
	fmt.Println("  │   ├── config/")
	fmt.Println("  │   │   └── config.go      # Configuration management")
	fmt.Println("  │   └── client/")
	fmt.Println("  │       ├── ethereum.go    # Ethereum client")
	fmt.Println("  │       └── concurrent.go  # Concurrent operations")
	fmt.Println("  └── pkg/                   # Public libraries (when needed)")

	fmt.Println("\n📋 Package Naming Conventions:")
	fmt.Println("  • Package names: lowercase, short, descriptive")
	fmt.Println("  • Avoid: utils, common, base, helpers")
	fmt.Println("  • Prefer: config, client, auth, storage")
	fmt.Println("  • One concept per package")

	fmt.Println("\n📋 Directory Conventions:")
	fmt.Println("  • cmd/        - Main applications")
	fmt.Println("  • internal/   - Private packages")
	fmt.Println("  • pkg/        - Public libraries")
	fmt.Println("  • api/        - API definitions (OpenAPI, gRPC)")
	fmt.Println("  • web/        - Web assets")
	fmt.Println("  • configs/    - Configuration files")
	fmt.Println("  • scripts/    - Build and deployment scripts")
}

// 4️⃣ Common Package Patterns

func demonstratePackagePatterns() {
	fmt.Println("📋 Common Package Patterns:")

	fmt.Println("\n1️⃣ Constructor Pattern:")
	fmt.Println("  // In package")
	fmt.Println("  func NewClient(config *Config) *Client { ... }")
	fmt.Println("  // Usage")
	fmt.Println("  client := mypackage.NewClient(cfg)")

	fmt.Println("\n2️⃣ Option Pattern:")
	fmt.Println("  type Option func(*Client)")
	fmt.Println("  func WithTimeout(t time.Duration) Option { ... }")
	fmt.Println("  func NewClient(opts ...Option) *Client { ... }")

	fmt.Println("\n3️⃣ Interface Segregation:")
	fmt.Println("  // Small, focused interfaces")
	fmt.Println("  type Reader interface { Read() error }")
	fmt.Println("  type Writer interface { Write() error }")
	fmt.Println("  type ReadWriter interface { Reader; Writer }")

	fmt.Println("\n4️⃣ Error Types:")
	fmt.Println("  type ValidationError struct { Field string }")
	fmt.Println("  func (e ValidationError) Error() string { ... }")

	fmt.Println("\n5️⃣ Context Passing:")
	fmt.Println("  func Process(ctx context.Context, data Data) error")

	// Real examples from our codebase
	fmt.Println("\n🎯 Our Codebase Examples:")

	// Constructor pattern
	cfg := config.NewConfig()
	fmt.Println("  ✅ Constructor: config.NewConfig()")

	// Interface usage
	if len(cfg.ListChains()) > 0 {
		chainConfig, _ := cfg.GetChain(cfg.ListChains()[0])
		var blockchainClient client.BlockchainClient = client.NewEthereumClient(chainConfig)
		fmt.Println("  ✅ Interface: BlockchainClient interface")

		// The interface hides implementation details
		_ = blockchainClient // We use the interface, not concrete type
	}

	// Error handling
	_, err := cfg.GetChain("nonexistent")
	if err != nil {
		fmt.Printf("  ✅ Error handling: %v\n", err)
	}

	fmt.Println("\n📋 Package Import Best Practices:")
	fmt.Println("  • Group imports: stdlib, external, internal")
	fmt.Println("  • Use meaningful aliases for conflicting names")
	fmt.Println("  • Avoid dot imports (. \"package\") except in tests")
	fmt.Println("  • Import only what you use")
}

/*
🔍 KEY PACKAGE CONCEPTS:

1. **VISIBILITY RULES**:
   • Uppercase = Exported (public) - can be used by other packages
   • Lowercase = Unexported (private) - only within same package
   • No public/private keywords - controlled by naming

2. **INTERNAL PACKAGES**:
   • internal/ directory has special meaning
   • Can only be imported by packages in parent directory
   • Prevents external projects from importing internal code

3. **PACKAGE STRUCTURE**:
   ✅ GOOD:
   cmd/myapp/           - Applications
   internal/service/    - Private business logic
   pkg/client/          - Public libraries

   ❌ BAD:
   src/                 - No src directory in Go
   lib/                 - Use pkg/ instead
   utils/common/        - Too generic

4. **IMPORT PATHS**:
   • Based on directory structure
   • Module name + path: "indexer-go/internal/config"
   • Use go.mod to define module name

5. **DEPENDENCY DIRECTION**:
   • Packages should import DOWN the dependency tree
   • Avoid circular dependencies
   • Use interfaces to break dependencies

📊 REAL PROJECT STRUCTURE:

github.com/myorg/myproject/
├── cmd/
│   ├── server/main.go          # Web server
│   └── cli/main.go             # CLI tool
├── internal/                   # Private code
│   ├── handlers/               # HTTP handlers
│   ├── services/               # Business logic
│   └── repository/             # Data access
├── pkg/                        # Public libraries
│   └── client/                 # Client library
├── api/                        # API definitions
├── web/                        # Frontend assets
└── configs/                    # Configuration files

This structure is scalable, maintainable, and follows Go conventions!
*/
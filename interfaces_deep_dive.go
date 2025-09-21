package main

import (
	"fmt"
	"strconv"
)

// 🔍 DEEP DIVE: Go Interfaces
// This demonstrates Go's unique approach to interfaces

func main() {
	fmt.Println("🔍 Go Interfaces Deep Dive")
	fmt.Println("==========================")

	fmt.Println("\n1️⃣ Interface Basics:")
	demonstrateBasicInterfaces()

	fmt.Println("\n2️⃣ Implicit Interface Satisfaction:")
	demonstrateImplicitSatisfaction()

	fmt.Println("\n3️⃣ Empty Interface (interface{}):")
	demonstrateEmptyInterface()

	fmt.Println("\n4️⃣ Interface Composition:")
	demonstrateInterfaceComposition()

	fmt.Println("\n5️⃣ Type Assertions and Type Switches:")
	demonstrateTypeAssertions()

	fmt.Println("\n6️⃣ Real-world Interface Usage:")
	demonstrateRealWorldUsage()
}

// 1️⃣ Interface Basics

// Stringer is a simple interface - anything with String() method implements it
type Stringer interface {
	String() string
}

// Person struct
type Person struct {
	Name string
	Age  int
}

// String method makes Person implement Stringer interface automatically!
// No explicit "implements" declaration needed
func (p Person) String() string {
	return fmt.Sprintf("%s (%d years old)", p.Name, p.Age)
}

// Product struct
type Product struct {
	Name  string
	Price float64
}

// String method makes Product also implement Stringer interface
func (p Product) String() string {
	return fmt.Sprintf("%s: $%.2f", p.Name, p.Price)
}

func demonstrateBasicInterfaces() {
	person := Person{Name: "Alice", Age: 25}
	product := Product{Name: "Laptop", Price: 999.99}

	// Both person and product can be used as Stringer interface
	printAnything(person)  // Works!
	printAnything(product) // Works!

	fmt.Println("✅ Both Person and Product implement Stringer interface")
}

// This function accepts ANY type that implements Stringer
func printAnything(s Stringer) {
	fmt.Printf("Printing: %s\n", s.String())
}

// 2️⃣ Implicit Interface Satisfaction

// Multiple interfaces can be satisfied by the same type
type Describer interface {
	Describe() string
}

type Validator interface {
	IsValid() bool
}

// User implements multiple interfaces without declaring it
type User struct {
	Email    string
	Password string
}

func (u User) String() string {
	return fmt.Sprintf("User: %s", u.Email)
}

func (u User) Describe() string {
	return fmt.Sprintf("User with email %s", u.Email)
}

func (u User) IsValid() bool {
	return len(u.Email) > 0 && len(u.Password) >= 6
}

func demonstrateImplicitSatisfaction() {
	user := User{Email: "alice@example.com", Password: "secret123"}

	// User automatically implements all three interfaces!
	var s Stringer = user
	var d Describer = user
	var v Validator = user

	fmt.Printf("As Stringer: %s\n", s.String())
	fmt.Printf("As Describer: %s\n", d.Describe())
	fmt.Printf("As Validator: %t\n", v.IsValid())

	fmt.Println("✅ User implicitly implements 3 different interfaces")
}

// 3️⃣ Empty Interface (interface{})

func demonstrateEmptyInterface() {
	// interface{} can hold ANY type - it's like "any" in TypeScript
	var anything interface{}

	anything = 42
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	anything = "hello"
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	anything = Person{Name: "Bob", Age: 30}
	fmt.Printf("anything = %v (type: %T)\n", anything, anything)

	// Slice of different types
	mixed := []interface{}{42, "hello", true, 3.14}
	fmt.Printf("Mixed slice: %v\n", mixed)

	fmt.Println("✅ interface{} can hold any type")
}

// 4️⃣ Interface Composition

// Small, focused interfaces (Go idiom: "Do one thing well")
type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string) error
}

// Composed interface - combines multiple interfaces
type ReadWriter interface {
	Reader
	Writer
}

// File implements both Reader and Writer
type File struct {
	name    string
	content string
}

func (f *File) Read() string {
	return f.content
}

func (f *File) Write(data string) error {
	f.content = data
	return nil
}

func demonstrateInterfaceComposition() {
	file := &File{name: "test.txt"}

	// File satisfies ReadWriter interface (which combines Reader + Writer)
	var rw ReadWriter = file

	err := rw.Write("Hello, World!")
	if err != nil {
		fmt.Printf("Write error: %v\n", err)
		return
	}

	content := rw.Read()
	fmt.Printf("File content: %s\n", content)

	fmt.Println("✅ Interface composition allows building complex interfaces from simple ones")
}

// 5️⃣ Type Assertions and Type Switches

func demonstrateTypeAssertions() {
	// interface{} holding different types
	values := []interface{}{
		42,
		"hello",
		Person{Name: "Charlie", Age: 35},
		[]int{1, 2, 3},
	}

	for i, value := range values {
		fmt.Printf("Value %d: ", i)

		// Type assertion with "comma ok" idiom
		if str, ok := value.(string); ok {
			fmt.Printf("String: %s\n", str)
			continue
		}

		if num, ok := value.(int); ok {
			fmt.Printf("Integer: %d\n", num)
			continue
		}

		// Type switch - cleaner for multiple types
		switch v := value.(type) {
		case Person:
			fmt.Printf("Person: %s\n", v.String())
		case []int:
			fmt.Printf("Int slice: %v\n", v)
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}

	fmt.Println("✅ Type assertions let you extract concrete types from interfaces")
}

// 6️⃣ Real-world Interface Usage

// Database interface - same as our BlockchainClient pattern
type Database interface {
	Save(data interface{}) error
	Load(id string) (interface{}, error)
	Delete(id string) error
}

// Different implementations
type MemoryDB struct {
	data map[string]interface{}
}

func NewMemoryDB() *MemoryDB {
	return &MemoryDB{data: make(map[string]interface{})}
}

func (m *MemoryDB) Save(data interface{}) error {
	// Generate ID
	id := strconv.Itoa(len(m.data) + 1)
	m.data[id] = data
	fmt.Printf("MemoryDB: Saved data with ID %s\n", id)
	return nil
}

func (m *MemoryDB) Load(id string) (interface{}, error) {
	if data, exists := m.data[id]; exists {
		fmt.Printf("MemoryDB: Loaded data with ID %s\n", id)
		return data, nil
	}
	return nil, fmt.Errorf("data with ID %s not found", id)
}

func (m *MemoryDB) Delete(id string) error {
	if _, exists := m.data[id]; exists {
		delete(m.data, id)
		fmt.Printf("MemoryDB: Deleted data with ID %s\n", id)
		return nil
	}
	return fmt.Errorf("data with ID %s not found", id)
}

// Mock database for testing
type MockDB struct{}

func (m *MockDB) Save(data interface{}) error {
	fmt.Println("MockDB: Pretending to save data")
	return nil
}

func (m *MockDB) Load(id string) (interface{}, error) {
	fmt.Printf("MockDB: Pretending to load data with ID %s\n", id)
	return "mock data", nil
}

func (m *MockDB) Delete(id string) error {
	fmt.Printf("MockDB: Pretending to delete data with ID %s\n", id)
	return nil
}

// Business logic that works with ANY database implementation
func businessLogic(db Database) {
	// Save some data
	user := Person{Name: "David", Age: 28}
	err := db.Save(user)
	if err != nil {
		fmt.Printf("Save failed: %v\n", err)
		return
	}

	// Load data
	data, err := db.Load("1")
	if err != nil {
		fmt.Printf("Load failed: %v\n", err)
		return
	}

	fmt.Printf("Loaded: %v\n", data)
}

func demonstrateRealWorldUsage() {
	fmt.Println("Using MemoryDB:")
	memDB := NewMemoryDB()
	businessLogic(memDB)

	fmt.Println("\nUsing MockDB:")
	mockDB := &MockDB{}
	businessLogic(mockDB)

	fmt.Println("✅ Same business logic works with different database implementations")
}

/*
🔍 KEY INSIGHTS ABOUT GO INTERFACES:

1. **Implicit Satisfaction**:
   - No "implements" keyword needed
   - Any type with the required methods automatically satisfies the interface
   - This enables very flexible, decoupled code

2. **Small Interfaces**:
   - Go prefers many small interfaces over large ones
   - Easier to implement and test
   - More flexible composition

3. **Empty Interface (interface{})**:
   - Can hold any type
   - Use sparingly - prefer specific interfaces when possible
   - Common in JSON parsing, generic functions

4. **Interface Composition**:
   - Build complex interfaces from simple ones
   - Example: io.ReadWriteCloser = io.Reader + io.Writer + io.Closer

5. **Type Assertions**:
   - value.(Type) - extract concrete type from interface
   - value, ok := interface.(Type) - safe assertion with boolean check
   - switch v := interface.(type) - handle multiple types

6. **Real-world Benefits**:
   - Easy testing (mock implementations)
   - Pluggable architectures
   - Clean separation of concerns
   - Easy to extend without breaking existing code

🆚 COMPARISON WITH OTHER LANGUAGES:

Java/C#: interface Printable { void print(); }
         class Document implements Printable { ... }

Go:      type Printable interface { Print() }
         // Any type with Print() method automatically implements Printable

This makes Go interfaces incredibly powerful and flexible!
*/
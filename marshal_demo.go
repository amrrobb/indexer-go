package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	fmt.Println("🔄 Marshal/Unmarshal Explained")
	fmt.Println("===============================")

	fmt.Println("\n1️⃣ What is Marshal/Unmarshal?")
	explainBasicConcept()

	fmt.Println("\n2️⃣ JSON Marshal (Go struct → JSON string):")
	demonstrateMarshal()

	fmt.Println("\n3️⃣ JSON Unmarshal (JSON string → Go struct):")
	demonstrateUnmarshal()

	fmt.Println("\n4️⃣ In our Ethereum code:")
	demonstrateEthereumExample()

	fmt.Println("\n5️⃣ Common patterns and gotchas:")
	demonstratePatterns()
}

func explainBasicConcept() {
	fmt.Println("Marshal   = Convert Go data TO external format (struct → JSON)")
	fmt.Println("Unmarshal = Convert external format TO Go data (JSON → struct)")
	fmt.Println("")
	fmt.Println("Think of it like translation:")
	fmt.Println("  Marshal   = Translate English → French")
	fmt.Println("  Unmarshal = Translate French → English")
}

func demonstrateMarshal() {
	// Define a Go struct
	type Person struct {
		Name    string `json:"name"`
		Age     int    `json:"age"`
		Email   string `json:"email"`
		IsAdmin bool   `json:"is_admin"`
	}

	// Create a Go struct instance
	person := Person{
		Name:    "Alice",
		Age:     25,
		Email:   "alice@example.com",
		IsAdmin: true,
	}

	fmt.Printf("Go struct: %+v\n", person)

	// Marshal: Go struct → JSON bytes
	jsonBytes, err := json.Marshal(person)
	if err != nil {
		fmt.Printf("Marshal error: %v\n", err)
		return
	}

	// Convert bytes to string for display
	jsonString := string(jsonBytes)
	fmt.Printf("JSON string: %s\n", jsonString)

	// Pretty-print version
	prettyBytes, _ := json.MarshalIndent(person, "", "  ")
	fmt.Printf("Pretty JSON:\n%s\n", string(prettyBytes))
}

func demonstrateUnmarshal() {
	// Start with JSON string (like from HTTP response)
	jsonString := `{
		"name": "Bob",
		"age": 30,
		"email": "bob@example.com",
		"is_admin": false
	}`

	fmt.Printf("JSON string: %s\n", jsonString)

	// Define Go struct to receive the data
	type Person struct {
		Name    string `json:"name"`
		Age     int    `json:"age"`
		Email   string `json:"email"`
		IsAdmin bool   `json:"is_admin"`
	}

	// Create empty struct
	var person Person
	fmt.Printf("Empty struct before: %+v\n", person)

	// Unmarshal: JSON bytes → Go struct
	err := json.Unmarshal([]byte(jsonString), &person) // Notice the &!
	if err != nil {
		fmt.Printf("Unmarshal error: %v\n", err)
		return
	}

	fmt.Printf("Filled struct after: %+v\n", person)

	// Access the data
	fmt.Printf("Name: %s, Age: %d, Admin: %t\n", person.Name, person.Age, person.IsAdmin)
}

func demonstrateEthereumExample() {
	// This is exactly what happens in our Ethereum code!

	// 1. We create a request struct
	type EthereumRequest struct {
		JsonRPC string        `json:"jsonrpc"`
		Method  string        `json:"method"`
		Params  []interface{} `json:"params"`
		ID      int           `json:"id"`
	}

	request := EthereumRequest{
		JsonRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      1,
	}

	// 2. Marshal it to JSON to send to Ethereum
	requestJSON, _ := json.Marshal(request)
	fmt.Printf("Request to send to Ethereum:\n%s\n", string(requestJSON))

	// 3. Simulate response from Ethereum
	responseJSON := `{
		"jsonrpc": "2.0",
		"id": 1,
		"result": "0x164e198"
	}`

	fmt.Printf("Response from Ethereum:\n%s\n", responseJSON)

	// 4. Unmarshal response back to Go struct
	type EthereumResponse struct {
		JsonRPC string      `json:"jsonrpc"`
		ID      int         `json:"id"`
		Result  interface{} `json:"result"`
	}

	var response EthereumResponse
	json.Unmarshal([]byte(responseJSON), &response)

	fmt.Printf("Parsed response: %+v\n", response)
	fmt.Printf("Block number: %s\n", response.Result)
}

func demonstratePatterns() {
	fmt.Println("🔍 Common Patterns:")

	// Pattern 1: Handling unknown JSON structure
	unknownJSON := `{"name":"Charlie","age":35,"hobby":"coding","active":true}`

	var data map[string]interface{} // Generic map for any JSON
	json.Unmarshal([]byte(unknownJSON), &data)

	fmt.Printf("Unknown JSON as map: %+v\n", data)
	fmt.Printf("Name: %s, Age: %.0f\n", data["name"], data["age"])

	// Pattern 2: JSON tags control field names
	type Product struct {
		ID       int    `json:"product_id"`      // JSON field: product_id
		Name     string `json:"name"`
		Price    float64 `json:"price"`
		Hidden   string `json:"-"`              // Ignored in JSON
		Optional string `json:"optional,omitempty"` // Omit if empty
	}

	product := Product{
		ID:     123,
		Name:   "Laptop",
		Price:  999.99,
		Hidden: "secret",
		// Optional is empty, will be omitted
	}

	productJSON, _ := json.MarshalIndent(product, "", "  ")
	fmt.Printf("Product JSON:\n%s\n", string(productJSON))

	// Pattern 3: Error handling
	badJSON := `{"name": "incomplete"`  // Invalid JSON
	var person struct {
		Name string `json:"name"`
	}

	err := json.Unmarshal([]byte(badJSON), &person)
	if err != nil {
		fmt.Printf("❌ JSON error: %v\n", err)
	}
}

/*
🔍 KEY CONCEPTS SUMMARY:

1. **Marshal (json.Marshal)**:
   - Go struct/map/slice → JSON bytes
   - Used when SENDING data (HTTP requests, file writing)
   - Example: json.Marshal(myStruct) → []byte

2. **Unmarshal (json.Unmarshal)**:
   - JSON bytes → Go struct/map/slice
   - Used when RECEIVING data (HTTP responses, file reading)
   - Example: json.Unmarshal(jsonBytes, &myStruct)
   - REQUIRES POINTER (&myStruct) to modify original

3. **JSON Struct Tags**:
   - `json:"field_name"` - Custom JSON field name
   - `json:"-"` - Ignore this field
   - `json:",omitempty"` - Skip if empty
   - `json:"name,omitempty"` - Custom name + skip if empty

4. **In our Ethereum code**:
   - Marshal request: struct → JSON → send to Ethereum
   - Unmarshal response: JSON from Ethereum → struct → use in Go

5. **Why & (pointer) in Unmarshal?**:
   - Unmarshal needs to MODIFY the original struct
   - Without &: only modifies a copy
   - With &: modifies the actual variable

6. **Common use cases**:
   - HTTP APIs (our Ethereum client)
   - Configuration files
   - Database records
   - Caching/storage
*/
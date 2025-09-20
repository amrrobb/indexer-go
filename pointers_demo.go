package main

import "fmt"

// Person struct used in examples
type Person struct {
	Name string
	Age  int
}

func main() {
	fmt.Println("🔗 Go Pointers Explained")
	fmt.Println("========================")

	// Basic concept: Variables store values at memory addresses
	name := "Alice"
	fmt.Printf("Variable 'name' = %s\n", name)
	fmt.Printf("Memory address of 'name' = %p\n", &name) // & = "address of"

	fmt.Println("\n1️⃣ Understanding & (address-of operator):")
	demonstrateAddressOf()

	fmt.Println("\n2️⃣ Understanding * (pointer and dereference):")
	demonstratePointers()

	fmt.Println("\n3️⃣ Why we need pointers (pass by reference vs value):")
	demonstratePassByReference()

	fmt.Println("\n4️⃣ Pointers in our Ethereum code:")
	demonstrateEthereumPointers()

	fmt.Println("\n5️⃣ Common pointer patterns in Go:")
	demonstrateCommonPatterns()
}

func demonstrateAddressOf() {
	// & = "address of" operator
	age := 25
	score := 99.5

	fmt.Printf("age = %d, address = %p\n", age, &age)
	fmt.Printf("score = %.1f, address = %p\n", score, &score)

	// Think of & like "where does this live in memory?"
	fmt.Println("& is like asking: 'What's the address of this house?'")
}

func demonstratePointers() {
	// * has TWO meanings in Go:

	// Meaning 1: * in TYPE = "pointer to"
	var namePtr *string // This is a "pointer to string"
	fmt.Printf("namePtr (empty pointer) = %v\n", namePtr) // <nil>

	// Meaning 2: * in EXPRESSION = "dereference" (get value at address)
	name := "Bob"
	namePtr = &name // Store address of name in namePtr

	fmt.Printf("name = %s\n", name)
	fmt.Printf("namePtr (address) = %p\n", namePtr)
	fmt.Printf("*namePtr (value at address) = %s\n", *namePtr) // * = "value at"

	// Change value through pointer
	*namePtr = "Charlie" // Change the value at the address
	fmt.Printf("After *namePtr = 'Charlie': name = %s\n", name)
}

func demonstratePassByReference() {
	fmt.Println("❌ Pass by Value (copy):")
	original := 100
	fmt.Printf("Before: original = %d\n", original)
	tryToChangeValue(original) // Passes a COPY
	fmt.Printf("After: original = %d (unchanged!)\n", original)

	fmt.Println("\n✅ Pass by Reference (pointer):")
	fmt.Printf("Before: original = %d\n", original)
	changeValueWithPointer(&original) // Passes the ADDRESS
	fmt.Printf("After: original = %d (changed!)\n", original)
}

func tryToChangeValue(x int) {
	x = 999 // This only changes the local copy
	fmt.Printf("Inside function: x = %d\n", x)
}

func changeValueWithPointer(x *int) { // x is a pointer to int
	*x = 999 // This changes the value at the address
	fmt.Printf("Inside function: *x = %d\n", *x)
}

func demonstrateEthereumPointers() {
	// From our Ethereum code - why do we use pointers?

	// 1. Optional fields that can be nil
	type RPCError struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	type EthereumResponse struct {
		Result interface{} `json:"result"`
		Error  *RPCError   `json:"error"` // Pointer! Can be nil or point to error
	}

	// Success response - Error is nil
	successResponse := EthereumResponse{
		Result: "0x164e198",
		Error:  nil, // No error
	}

	// Error response - Error points to an actual error
	errorResponse := EthereumResponse{
		Result: nil,
		Error: &RPCError{ // & creates pointer to this struct
			Code:    -32600,
			Message: "Invalid request",
		},
	}

	fmt.Printf("Success response error: %v\n", successResponse.Error)
	fmt.Printf("Error response error: %v\n", errorResponse.Error)

	// Check for errors (this is why we use pointers!)
	if successResponse.Error != nil {
		fmt.Printf("Success has error: %s\n", successResponse.Error.Message)
	} else {
		fmt.Println("Success: no error ✅")
	}

	if errorResponse.Error != nil {
		fmt.Printf("Error response has error: %s ❌\n", errorResponse.Error.Message)
	}
}

func demonstrateCommonPatterns() {
	// Pattern 1: Functions that modify structs
	p := Person{Name: "Alice", Age: 25}
	fmt.Printf("Before: %+v\n", p)

	// Without pointer - doesn't work
	celebrateBirthdayWrong(p)
	fmt.Printf("After wrong method: %+v (unchanged)\n", p)

	// With pointer - works!
	celebrateBirthdayRight(&p)
	fmt.Printf("After right method: %+v (changed)\n", p)

	// Pattern 2: Creating pointers to structs
	newPerson := &Person{Name: "Charlie", Age: 35} // & creates pointer
	fmt.Printf("Pointer to struct: %+v\n", newPerson)
	fmt.Printf("Dereferenced: %+v\n", *newPerson)
}

func celebrateBirthdayWrong(p Person) {
	p.Age++ // Only changes the copy
}

func celebrateBirthdayRight(p *Person) { // Pointer parameter
	p.Age++ // Changes the original (Go auto-dereferences)
	// Could also write: (*p).Age++
}

/*
🔍 SUMMARY - POINTERS IN GO:

1. **& (address-of)**:
   - Gets memory address of a variable
   - &name = "where does 'name' live?"

2. *** (two meanings)**:
   - In TYPE: *string = "pointer to string"
   - In EXPRESSION: *ptr = "value at this address"

3. **Why use pointers?**:
   - Modify variables in functions (pass by reference)
   - Optional/nullable fields (can be nil)
   - Avoid copying large structs (memory efficient)
   - Required by some functions (json.Unmarshal, etc.)

4. **In our Ethereum code**:
   - Error  *RPCError = "Error can be nil or point to error"
   - json.Unmarshal(data, &response) = "modify response directly"
   - &response = "give json.Unmarshal the address of response"

5. **JavaScript comparison**:
   JavaScript: All objects are references automatically
   Go: You choose when to use references (pointers) vs copies

6. **Common patterns**:
   - Optional fields: *SomeStruct (can be nil)
   - Modify in function: func modify(x *Thing)
   - JSON parsing: json.Unmarshal(data, &target)
*/
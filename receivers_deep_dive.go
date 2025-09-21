package main

import (
	"fmt"
	"strings"
)

// 🔍 DEEP DIVE: Pointer vs Value Receivers
// This demonstrates when to use (t Type) vs (t *Type) for method receivers

func main() {
	fmt.Println("🔍 Pointer vs Value Receivers Deep Dive")
	fmt.Println("=======================================")

	fmt.Println("\n1️⃣ Value Receivers - Copy Behavior:")
	demonstrateValueReceivers()

	fmt.Println("\n2️⃣ Pointer Receivers - Reference Behavior:")
	demonstratePointerReceivers()

	fmt.Println("\n3️⃣ When to Use Which Receiver Type:")
	demonstrateReceiverGuidelines()

	fmt.Println("\n4️⃣ Interface Satisfaction with Different Receivers:")
	demonstrateInterfaceReceivers()

	fmt.Println("\n5️⃣ Performance Implications:")
	demonstratePerformance()

	fmt.Println("\n6️⃣ Common Gotchas and Best Practices:")
	demonstrateGotchas()
}

// 1️⃣ Value Receivers

// Counter with value receiver methods
type Counter struct {
	count int
	name  string
}

// Value receiver - gets a COPY of the struct
func (c Counter) GetCount() int {
	return c.count
}

// Value receiver trying to modify - THIS WON'T WORK!
func (c Counter) IncrementWrong() {
	c.count++ // Only modifies the copy, original unchanged
	fmt.Printf("  Inside IncrementWrong: count = %d (but this is just a copy!)\n", c.count)
}

// Value receiver for read-only operations - this is fine
func (c Counter) String() string {
	return fmt.Sprintf("Counter '%s': %d", c.name, c.count)
}

func demonstrateValueReceivers() {
	counter := Counter{count: 5, name: "MyCounter"}

	fmt.Printf("Original: %s\n", counter.String())
	fmt.Printf("GetCount(): %d\n", counter.GetCount())

	// This won't actually change the counter!
	counter.IncrementWrong()
	fmt.Printf("After IncrementWrong: %s (unchanged!)\n", counter.String())

	fmt.Println("❌ Value receivers cannot modify the original struct")
}

// 2️⃣ Pointer Receivers

// BankAccount with pointer receiver methods
type BankAccount struct {
	balance      float64
	accountName  string
	transactions []string
}

// Pointer receiver - gets the ADDRESS of the struct
func (b *BankAccount) Deposit(amount float64) {
	b.balance += amount // Modifies the original struct
	transaction := fmt.Sprintf("Deposited $%.2f", amount)
	b.transactions = append(b.transactions, transaction)
	fmt.Printf("  ✅ %s - New balance: $%.2f\n", transaction, b.balance)
}

// Pointer receiver for withdrawal
func (b *BankAccount) Withdraw(amount float64) error {
	if amount > b.balance {
		return fmt.Errorf("insufficient funds: have $%.2f, want $%.2f", b.balance, amount)
	}

	b.balance -= amount
	transaction := fmt.Sprintf("Withdrew $%.2f", amount)
	b.transactions = append(b.transactions, transaction)
	fmt.Printf("  ✅ %s - New balance: $%.2f\n", transaction, b.balance)
	return nil
}

// Pointer receiver for read-only operation (common practice for consistency)
func (b *BankAccount) GetBalance() float64 {
	return b.balance
}

// Pointer receiver implementing Stringer interface
func (b *BankAccount) String() string {
	return fmt.Sprintf("Account '%s': $%.2f (%d transactions)",
		b.accountName, b.balance, len(b.transactions))
}

func demonstratePointerReceivers() {
	account := &BankAccount{
		balance:     100.0,
		accountName: "Alice's Account",
	}

	fmt.Printf("Initial: %s\n", account.String())

	account.Deposit(50.0)
	err := account.Withdraw(30.0)
	if err != nil {
		fmt.Printf("Withdrawal failed: %v\n", err)
	}

	fmt.Printf("Final: %s\n", account.String())
	fmt.Printf("Balance check: $%.2f\n", account.GetBalance())

	fmt.Println("✅ Pointer receivers can modify the original struct")
}

// 3️⃣ When to Use Which Receiver Type

// Large struct example
type Document struct {
	title    string
	content  string
	metadata map[string]string
	tags     []string
	size     int
}

// Use pointer receiver for large structs (avoid copying)
func (d *Document) AddTag(tag string) {
	d.tags = append(d.tags, tag)
	d.size = len(d.content) + len(strings.Join(d.tags, ""))
}

// Use pointer receiver when you need to modify
func (d *Document) SetTitle(title string) {
	d.title = title
}

// Value receiver is OK for small read-only operations
func (d Document) GetTitle() string {
	return d.title
}

// Consistent with other methods - use pointer receiver
func (d *Document) GetWordCount() int {
	return len(strings.Fields(d.content))
}

// Small, immutable struct example
type Point struct {
	X, Y float64
}

// Value receiver is fine for small structs that don't need modification
func (p Point) Distance() float64 {
	return p.X*p.X + p.Y*p.Y // sqrt would need math.Sqrt
}

// Value receiver for small struct operations
func (p Point) String() string {
	return fmt.Sprintf("Point(%.2f, %.2f)", p.X, p.Y)
}

func demonstrateReceiverGuidelines() {
	// Large struct - use pointer receivers
	doc := &Document{
		title:   "Go Programming",
		content: "Go is awesome for concurrent programming",
		metadata: map[string]string{"author": "Gopher"},
		tags:    []string{"programming"},
	}

	fmt.Printf("Document: %s\n", doc.GetTitle())
	doc.AddTag("go")
	doc.AddTag("tutorial")
	fmt.Printf("Word count: %d\n", doc.GetWordCount())

	// Small struct - value receivers are fine
	point := Point{X: 3.0, Y: 4.0}
	fmt.Printf("Point: %s\n", point.String())
	fmt.Printf("Distance: %.2f\n", point.Distance())

	fmt.Println("📋 Guidelines:")
	fmt.Println("  • Use pointer receivers when you need to modify the struct")
	fmt.Println("  • Use pointer receivers for large structs (avoid copying)")
	fmt.Println("  • Use pointer receivers for consistency within a type")
	fmt.Println("  • Use value receivers for small, immutable operations")
}

// 4️⃣ Interface Satisfaction with Different Receivers

type Printer interface {
	Print()
}

// Type with value receiver method
type ValueType struct {
	name string
}

func (v ValueType) Print() {
	fmt.Printf("ValueType: %s\n", v.name)
}

// Type with pointer receiver method
type PointerType struct {
	name string
}

func (p *PointerType) Print() {
	fmt.Printf("PointerType: %s\n", p.name)
}

func demonstrateInterfaceReceivers() {
	// ValueType implements Printer with value receiver
	vt := ValueType{name: "Value"}
	var p1 Printer = vt   // Works: value satisfies interface
	var p2 Printer = &vt  // Also works: Go auto-dereferences
	p1.Print()
	p2.Print()

	// PointerType implements Printer with pointer receiver
	pt := PointerType{name: "Pointer"}
	// var p3 Printer = pt   // ❌ Doesn't work: value doesn't satisfy pointer receiver interface
	var p4 Printer = &pt    // ✅ Works: pointer satisfies interface
	p4.Print()

	fmt.Println("🔍 Interface satisfaction rules:")
	fmt.Println("  • Value receiver: both value AND pointer satisfy interface")
	fmt.Println("  • Pointer receiver: only pointer satisfies interface")
}

// 5️⃣ Performance Implications

// Large struct to demonstrate copying cost
type LargeStruct struct {
	data [1000]int
	name string
}

// Value receiver - copies the entire struct!
func (l LargeStruct) ProcessValueReceiver() int {
	sum := 0
	for _, v := range l.data {
		sum += v
	}
	return sum
}

// Pointer receiver - no copying
func (l *LargeStruct) ProcessPointerReceiver() int {
	sum := 0
	for _, v := range l.data {
		sum += v
	}
	return sum
}

func demonstratePerformance() {
	// Create large struct
	large := LargeStruct{name: "BigData"}
	for i := 0; i < 1000; i++ {
		large.data[i] = i
	}

	fmt.Println("Performance consideration:")
	fmt.Println("  • Value receiver: copies entire struct (expensive for large structs)")
	fmt.Println("  • Pointer receiver: passes 8-byte pointer (always fast)")

	// In real code, you'd benchmark this, but the difference is clear
	result1 := large.ProcessValueReceiver()   // Copies 1000 ints + string
	result2 := large.ProcessPointerReceiver() // Passes 8-byte pointer

	fmt.Printf("  Results: %d vs %d (same result, different performance)\n", result1, result2)
}

// 6️⃣ Common Gotchas and Best Practices

type MixedReceivers struct {
	value int
}

// ❌ BAD: Mixing pointer and value receivers on same type
func (m MixedReceivers) GetValue() int {
	return m.value
}

func (m *MixedReceivers) SetValue(v int) {
	m.value = v
}

// ✅ GOOD: Consistent receivers
type ConsistentReceivers struct {
	value int
}

func (c *ConsistentReceivers) GetValue() int {
	return c.value
}

func (c *ConsistentReceivers) SetValue(v int) {
	c.value = v
}

func (c *ConsistentReceivers) String() string {
	return fmt.Sprintf("Value: %d", c.value)
}

func demonstrateGotchas() {
	fmt.Println("🚨 Common Gotchas:")

	// Mixed receivers can be confusing
	mixed := MixedReceivers{value: 10}
	fmt.Printf("Mixed receivers: %d\n", mixed.GetValue())
	mixed.SetValue(20) // Go allows this, but it's confusing

	// Consistent receivers are clearer
	consistent := &ConsistentReceivers{value: 10}
	fmt.Printf("Consistent receivers: %s\n", consistent.String())
	consistent.SetValue(20)
	fmt.Printf("After set: %s\n", consistent.String())

	fmt.Println("\n📋 Best Practices:")
	fmt.Println("  • Be consistent: all methods on a type should use same receiver type")
	fmt.Println("  • When in doubt, use pointer receivers")
	fmt.Println("  • Use value receivers only for small, immutable types")
	fmt.Println("  • Consider interface satisfaction requirements")
}

/*
🔍 DECISION TREE: POINTER VS VALUE RECEIVER

Do you need to modify the struct?
├─ YES → Use pointer receiver (*T)
└─ NO → Is the struct large (>32 bytes)?
    ├─ YES → Use pointer receiver (*T) for performance
    └─ NO → Is this the only method on the type?
        ├─ YES → Use value receiver (T)
        └─ NO → Use what other methods use (consistency)

🎯 REAL-WORLD EXAMPLES FROM OUR INDEXER:

✅ GOOD (from our code):
func (e *EthereumClient) GetLatestBlockNumber() → pointer receiver
  • Need to access/modify internal state (requestID++)
  • Client struct is large
  • Consistent with other methods

func (e *RPCError) Error() string → value receiver
  • Small struct
  • Read-only operation
  • Error types are typically immutable

⚖️ MEMORY LAYOUT:

Value receiver:   [original] → [copy] → method operates on copy
Pointer receiver: [original] → [pointer] → method operates on original

This is why pointer receivers can modify the original!
*/
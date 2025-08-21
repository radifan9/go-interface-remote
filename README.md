# Go Interface Remote Control Demo

A simple Go program that demonstrates interface usage through a universal remote control system for electronic devices.

## 📚 What This Project Teaches

This project is designed to help understand **Go interfaces** through a practical, real-world example of controlling electronic devices with a universal remote.

## 🔧 Key Concepts Demonstrated

- **Interfaces**: How to define and implement interfaces in Go
- **Pointer Receivers**: Why and when to use pointer receivers in methods
- **Polymorphism**: How one function can work with different types
- **Implicit Interface Satisfaction**: How Go automatically satisfies interfaces
- **Type Assertions**: Working with concrete types through interfaces

## 🏗️ Project Structure

```
.
└── cmd/
|   └── main.go                # Main program entry point
└── internal/
    └── remote/
        └── e_remote.go        # Remote control logic and interfaces
```

## 💡 Core Components

### Electronic Interface
Defines the contract that all controllable devices must implement:
```go
type Electronic interface {
    On()
    Off()
}
```

### TV Struct
Example electronic device that implements the Electronic interface:
```go
type TV struct {
    Brand      string
    IsScreenOn bool
}
```

### Universal Remote
A function that can control any device implementing the Electronic interface:
```go
func UniversalRemote(instruction string, electronic Electronic)
```

## 🚀 How It Works

1. **Define Interface**: `Electronic` interface specifies required methods
2. **Implement Interface**: `TV` struct implements `On()` and `Off()` methods
3. **Use Polymorphism**: `UniversalRemote` function works with any `Electronic` device
4. **Create Instances**: Make specific TV objects and control them

## 🎯 Key Benefits of This Approach

- **Extensible**: Easy to add new electronic devices (Radio, AC, etc.)
- **Reusable**: Same remote works with any electronic device
- **Testable**: Can create mock devices for unit testing
- **Clean Code**: Separates interface definition from implementation

## 🏃‍♂️ Running the Program

```bash
go run main.go
```

**Expected Output:**
```
TV Samsung is turned ON
TV Samsung is turned OFF
```

## 🎓 Learning Outcomes

After studying this code, you'll understand:
- How Go interfaces provide polymorphism without inheritance
- Why pointer receivers are important for state modification
- How to design flexible, extensible systems using interfaces
- The difference between concrete types and interface types

## 🔄 Extending the Project

Try adding more electronic devices like:
- Radio with station tuning
- Air Conditioner with temperature control
- Smart Lights with brightness levels

All will work with the same `UniversalRemote` function!

---
*This project demonstrates that interfaces in Go are powerful tools for writing flexible, maintainable code.*
# No hables Ingles

# Arrays in Go

Arrays have a fixed size. You declare them like this:
```go
var a [5]int
```

# Slices in Go

Slices are dynamic. They wrap arrays.
```go
s := make([]int, 0)
s = append(s, 1)
```

## Slice internals

A slice has three fields: pointer, length, capacity.



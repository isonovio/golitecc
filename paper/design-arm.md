# ARM 
ARM Package: arm

All the logic of converting LLVM to ARM is done in [codegen_toarm.go](../llvm/codegen_toarm.go)

## Program
A single program exists for a specified compilation.  It is comprised of all the [functions](#function), [global variables](), [static strings](), and required meta data.  Such meta data includes the target archetecture and filename.  The program is created in the `llvm.Modulem.Codegen(filename)` function.  Values like global variables and static strings are pulled directly from the `llvm` IR, while functions must go through the SSA -> OSSA process to determin register assignment on the target architecture.

Lowering the OSSA to ARM is handled through a `ToArm()` interface applied to each `llvm` object.

When adding static strings to the module, we use this to optimize the number of duplicate stings added to the generated arm.  If its detected to be a duplicate, we write a lookup in a seprate table, so when we go emit the final set of instructions, we can use the lookup table to resolve to the first occurance discovered of the duplicate.

### Static String Reduction Example
Consider this example,
```go
func main() {
    ...
    printf("%d\n", sum(v));
    ...
    printf("%d\n", a);
    for (a > 24 || a < 16) {
        ...
        printf("%d\n", a);
    }
}
```

The original arm would have generated something like the following

```arm
// Static Strings:
._str_3:
        .asciz "%ld\n"
        .size "._str_3", 5


._str_2:
        .asciz "%ld\n"
        .size "._str_2", 5
        
._str_1:
        .asciz "%ld\n"
        .size "._str_1", 5

._str_0:
        .asciz "%ld"
        .size "._str_0", 4
```

The reduction will look like this
```arm
// Static Strings:
._str_1:
        .asciz "%ld\n"
        .size "._str_1", 5

._str_0:
        .asciz "%ld"
        .size "._str_0", 4
```
## Function
A function is a collection of [regions](#region) and an id.  The id is the canonical name of the function.

## Region
A region is equivalent to an `llvm` [basic block](design-llvm.md), and contains an ordered list of arm [instructionsaas](#instructions).

## Values
All literal or registers are reduced to a value.  The interface provides us a framwork to convert from `llvm` registers to `arm` registers.
They also encode type data, like `VOID`, `BOOL`, etc...

## Instructions
All the types of ARM instruction we have implemented.  All implement ToArm(), which generates the ARM assembly code.


# Registers
We make use of three different types of registers.  Initially we would assign to all but a few, we removed the first eight to help reduce argument passing bugs.
## ArgRegisters
```go
var ArgRegisters []Register = []Register{X0, X1, X2, X3, X4, X5, X6, X7}
```

## CallerSaved
```go
var CallerSaved []Register = []Register{X0, X1, X2, X3, X4, X5, X6, X7, X9, X10, X11, X12, X13, X14, X15}
```

## CalleeSaved
```go
var CalleeSaved []Register = []Register{X19, X20, X21, X22, X23, X24, X25, X26, X27, X28}
```

## Scratch
```go
var Scratch []Register = []Register{X16, X17}
```
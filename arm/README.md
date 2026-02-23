# ARM
[Documentation](https://developer.arm.com/documentation/ddi0602/latest)


[More Documentation](https://github.com/ARM-software/abi-aa?tab=readme-ov-file#readme)


https://nirilu.github.io/arm32-syscall-ref.github.io/cheat-sheet-arm32.html



## Load / Store
```arm
LDR<Sign><Size>   <Destination>, [<address>]

STR<Size>         <Source>, [<address>]
```

This instruction loads 64 bits from address into X0:
```LDR        X0, [<address>]```

Remember that whenever a W register is written, the top half of the X register is zeroed.

## Data Cast
https://developer.arm.com/documentation/102374/0103/Data-processing---extension-and-saturation

## Branching
https://developer.arm.com/documentation/102374/0103/Program-flow---loops-and-decisions

## Registers
* Parameter and Result Registers (X0-X7)
* XR (X8) This is an indirect result register. If foo() returned a struct, then the memory for struct would be allocated by the caller, main() in the earlier example. XR is a pointer to the memory allocated by the caller for returning the struct.
* Corruptible Registers (X9-X15)
* IPO(X16), IP1(X17) - These registers are intra-procedure-call corruptible registers. These registers can be corrupted between the time that the function is called and the time that it arrives at the first instruction in the function. These registers are used by linkers to insert veneers between the caller and callee. Veneers are small pieces of code. The most common example is for branch range extension. The branch instruction in A64 has a limited range. If the target is beyond that range, then the linker needs to generate a veneer to extend the range of the branch.
* PR(X18)
* Callee-saved Registers (X19-X23)
* Callee-saved Registers (X24-X28)
* FP (X29) - Frame pointer
* LR (X30) - The link register (LR) for function calls.

## [Examples](https://armasm.com/)
### C -> ARM Example
![img.png](resources/c_to_arm_example.png)

### Complex Address
https://developer.arm.com/documentation/102374/0103/Loads-and-stores---addressing

### Bit Manipulation
https://developer.arm.com/documentation/102374/0103/Data-processing---bit-manipulation
![img.png](resources/bit_manip.png)
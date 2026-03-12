# ARM 
ARM Package: arm

## Program
A single program exists for a specified compilation.  It is comprised of all the [functions](#function), [global variables](), [static strings](), and required meta data.  Such meta data includes the target archetecture and filename.  The program is created in the `llvm.Modulem.Codegen(filename)` function.  Values like global variables and static strings are pulled directly from the `llvm` IR, while functions must go through the SSA -> OSSA process to determin register assignment on the target architecture.

Lowering the OSSA to ARM is handled through a `ToArm()` interface applied to each `llvm` object.

## Function

## Region

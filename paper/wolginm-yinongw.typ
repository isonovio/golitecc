#import "assignment.typ": assignment

#show: assignment.with(
    title: "Golitecc: A Compiler for Golite",
    authors: ("Mark Wolgin", "Yinong Wang"),
    date: datetime.today(),
    details: (
        "course_code": "MPCS 51300",
        "course_name": "Compilers",
        "session": "Final Paper",
        "instructor": "Lamont Samuels",
        "due_date": "Mar 12, 2026",
    ),
)

This paper exceeds 3 pages in length because it contains listings that describe our code architecture.

= The Compiler

== Compiler Phases

=== Frontend: Lexing: Source Code $->$ Token Stream

Undertaker: Mark Wolgin, Yinong Wang

`grammars/GoliteLexer.g4` defines a set of tokens, including keywords, symbols, identifiers, literals, comments, and whitespaces.
ANTLR4 is responsible for generating the code for lexing an input string into a token stream.
`lexer/` contains the auto-generated code and the driver that wraps it.

=== Frontend: Parsing: Token Stream -> AST

Undertaker: Mark Wolgin, Yinong Wang

@syntax defines the syntactic structure of a valid Golite program.
`grammars/GoliteParser.g4` describes this structure with ANTLR rules.
ANTLR4 is responsible for generating the code that parses a token stream into structured nodes.
When the input token stream cannot be parsed using these rules, errors are captured.



#figure(
    scope: "parent",
    placement: bottom,
    caption: "Syntactic Structure of a Golite program",
)[
    ```
        - Program = []TypeDecl + []VarDecl + []FuncDecl
            - TypeDecl = ID + []FieldDecl
            - VarDecl = ID + Type
            - FuncDecl = ID + []FieldDecl + Type? + []VarDecl + []Statement
        - Statement = AssignStmt | PrintStmt | ReadStmt | DeleteStmt | CondStmt | LoopStmt | ReturnStmt | InvocStmt
            - AssignStmt = LValue + Expression
            - PrintStmt = String + []Expression
            - ReadStmt = LValue
            - DeleteStmt = Expression
            - CondStmt = Expression + []Statement + []Statement?
            - LoopStmt = Expression + []Statement
            - ReturnStmt = Expression
            - InvocStmt = InvocExpr
        - Expression = InvocExpr | FieldExpr | NewptrExpr | VarExpr | BinaryExpr | UnaryExpr | Literal
            - InvocExpr = ID + []Expression; `func_name(arg1, ...)`
            - FieldExpr = Expression + ID; `expr.field_name`
            - NewptrExpr = ID; `new type_name`
            - VarExpr = ID; `x`
            - BinaryExpr = BinOp + Expression + Expression
            - UnaryExpr = UnOp + Expression
            - Literal = IntLit | BoolLit | NilLit
        - LValue = FieldExpr | VarExpr
        - Type = INT | BOOL | *Struct
        - FieldDecl = ID + Type
    ```
] <syntax>

=== Frontend: Parsing: AST

Undertaker: Yinong Wang

`ast/` defines a set of types that describe this structure in code, as shown in @ast.
`parser/ast_listener.go` translates instances of ANTLR rules into AST nodes using the visitor pattern.
`parser/` contains the auto-generated code, the translation code, and the driver that wraps them.

#figure(
    scope: "parent",
    placement: bottom,
    caption: "AST of a Golite program",
)[
    ```
        - interface Node = String() + GetToken()
            - struct Program = []TypeDef + []VarDecl + []FuncDef
            - struct TypeDef = id + []FieldDecl
            - struct VarDecl = []id + Type
            - struct FuncDef = id + []FieldDecl + Type? + []VarDecl + []Statement
            - struct FieldDecl = id + Type
            - interface Statement
                - struct AssignStmt = LValue + Expression
                - struct PrintStmt = string + []Expression
                - struct ReadStmt = LValue
                - struct DeleteStmt = Expression
                - struct CondStmt = Expression + [2][]Statement
                - struct LoopStmt = Expression + []Statement
                - struct ReturnStmt = Expression
                - struct InvocStmt = InvocExpr
            - interface Expression
                - struct InvocExpr = id + []Expression
                - struct NewExpr = id
                - struct BinaryExpr = BinaryOp + [2]Expression
                - struct UnaryExpr = UnaryOp + Expression
                - interface LValue
                    - struct FieldExtr = Expression + id
                    - struct VarExpr = id
                - interface Literal
                    - struct IntLit = int
                    - struct BoolLit = bool
                    - struct NilLit
            - interface Type
                - struct IntType
                - struct BoolType
                - struct StructPtrType = id



    ```
] <ast>

=== Frontend: Semantic Analysis: Find Symbols

Undertaker: Mark Wolgin, Yinong Wang

`st/` defines the types that constitutes a symbol table.
The table contains 3 kinds of entries: variables, structs, and functions.
The table contains a set of subtales of varied scopes, either global or local.
Each subtable implements the `SymbolTable` interface, which provides methods to set and retrieve each kind of entries.
Specifically, children can see entries in their parents, but not the other way around.


`ast/resolve_symbols.go` implements methods for each AST node that define how the symbol table is built when visiting the node.
They also capture duplicated definitions errors in various locales, including type definitions, variable declarations, function definitions, etc.
`sa/symbol_table.go` provides the driver that uses the visitor pattern to produce the symbol table
by calling these methods recursively.

=== Frontend: Semantic Analysis: Check Names

Undertaker: Yinong Wang

`internal/type.go` defines types that represent valid types in a Golite program, including integers, booleans, struct pointers, and void.
`internal/operator.go` defines enums that represent valid unary and binary operators in a Golite program.

`ast/resolve_names.go` implements methods for each AST node that perform name checks when visiting the node.
Specifically, each method looks up the symbol table and catch `undefined` errors for types, variables, and functions.
Moreover, these methods finishes the symbol table by associating names, such as variables, struct fields, and function arguments, with types, given that the type is defined.
These methods also ensures that the program has `main` function that takes no argument and has no return value.
`sa/name_resolution.go` provides the driver that uses the visitor pattern to perform name checks
by calling these methods recursively.

=== Frontend: Semantic Analysis: Check Types

Undertaker: Yinong Wang

`ast/resolve_types.go` implements methods for each AST node that perform type checks when visiting the node.
For each expression node, it infers its type.
For each statement node, it checks whether the inferred type of the expressions it contains matches the expectations.
Besides basic type mismatches, these methods also catches miscellaneous misuse errors such as mismatching number of arguments in function calls and print statements, failure to infer type for `nil`, and access of non-existent struct fields.
`sa/type_checking.go` provides the driver that uses the visitor pattern to perform name checks
by calling these methods recursively.

=== Frontend: Semantic Analysis: Check Function Returns

Undertaker: Yinong Wang

`ast/resolve_returns.go` implements methods for each statement AST node that checkes whether each node returns for the function.
If a function has a return type, it needs to return on all control paths, which means it must contain a return statement or an if statement that returns on both branches.
`sa/return_checking.go` provides the driver that uses the visitor pattern to perform return checks
by calling these methods recursively.


=== Frontend: LLVM IR


Undertaker: Yinong Wang

`llvm/` defines a set of types that comprise a module in LLVM IR, as shown in @llvm.

#figure(
    scope: "parent",
    placement: bottom,
    caption: "A Representation of a Module in LLVM IR",
)[
    ```
        - interface LlvmIrClause = ToLlvmIrCode()
            - struct Module = SourceFile + Target + []Struct + []Var + []StaticStr + []Func + []ExternFunc
            - struct Func = id + ReturnType + []Arg + []Var + []Block
            - struct ExternFunc = id + ReturnType + []Arg
            - struct Block = id + []Instruction + parents: []&Block + children: []&Block
            - interface Instruction = ReturnType()
                - struct AssignInstr: Value = Instruction
                - struct AllocaInstr: alloca Type
                - struct LoadInstr: load Value
                - struct StoreInstr: store Value, Value
                - struct CallInstr: call Func([]Value)
                - struct BitcastInstr: bitcast Value to Type
                - struct BinOpInstr: Op Value, Value
                - struct IcmpInstr: icmp Op Value, Value
                - struct RetInstr: ret Value?
                - struct Br1Instr: br Block
                - struct Br2Instr: br Value, Block, Block
                - struct GetElementPtrInstr: getelementptr Value, offset
                - struct PhiInstr: phi [][Value, Block]
            - interface Type = ByteSize() + DefaultValue()
                - struct I64Type
                - struct I32Type
                - struct I8Type
                - struct I1Type
                - struct PtrType = Type
                - struct StructType = id + []Type
                - struct ArrayType = Type + len
                - struct VoidType
            - interface Value = GetType() + GetValue()
                - struct Register = id + Type
                - struct GlobalVar = id + Type
                - struct LocalVal = id + Type
                - struct I64Lit = val
                - struct I32Lit = val
                - struct I8Lit = val
                - struct I1Lit = val
                - struct VoidVal
                - struct PtrLit = Type + val
                - struct StrLit = val
            - enum string Op
    ```
] <llvm>

=== Frontend: IR Lowering


Undertaker: Mark Wolgin

`ast/resolve_llvm.go` implements methods for each AST node that translate it into LLVM IR representations.

Specifically, `TypeDef`, `VarDecl`, and `FuncDef` nodes add respective definitions and declarations to the module.

Statement nodes translate itself by adding instructions into the current block.
When necessary, statements may add new blocks and link them with parental relationships, thus creating a control-flow graph.
After visiting a statement, the method returns the possibly-updated current block and whether the statement returns.
If it returns, no further statements are translated, as LLVM IR requires each block to end with a terminator.

Expression nodes translate itself by adding instructions into the current block to evaluate itself.
All expression nodes implement the `ResolveRVal` methods which, after visiting the node, returns a value interface type which allows the statement that contains it to access the value the expression evaluates to.
LValue expression nodes also implement the `ResolveLVal` methods which evaluates to a location in memory where the statement that contains it can store values into.

`ir/lower.go` provides the driver that uses the visitor pattern to lower the AST into LLVM IR
by calling these methods recursively.



=== LLVM IR: Critical Edges

Undertaker: Yinong Wang

`llvm/tossa_critical_edges.go` verifies that an LLVM IR CFG has no critical edges.
This behavior is gauranteed by our implementation of IR lowering.

=== LLVM IR: Linearize Blocks

Undertaker: Yinong Wang

`llvm/tossa_linearize.go` reorders blocks in an LLVM IR CFG using reversed post-order.

=== LLVM IR: Stack-Based $->$ SSA-Register-Based

Undertaker: Yinong Wang

`llvm/tossa_tossa.go` converts a LLVM IR function from the stack-based representation to a representation based purely on SSA registers.

First, it uses the fixed-point algorithm to map local variables to literals or registers.
In the process, new registers and phi nodes are introduced when necessary.

Then, it uses the visitor pattern to call the `ResolveSSA` method on each instruction.
Specifically, each instruction defines such a method that uses the variable mapping to update its values, updates the mapping, and deletes stack operations.

Finally, it uses the updated mapping to update the values in phi nodes and insert phi instructions at the beginning of each block.

`llvm/tossa.go` contains a driver that calls these procedures on each function of an LLVM IR module to convert it from the stack-based representation to the register-based representation.

=== Optimizer: Constant Folding

Undertaker: Yinong Wang

See `README.md` for a detailed explanation.

`llvm/optimize_constant.go` uses the visitor pattern to scan each instruction in a block to fold constant values.

Each instruction defines a `ResolveConst` method that checks and updates a lookup table that maps registers to constant values.
It replaces values in the instruction with lookup results, evaluates an instruction of all its member values are constant, and updates the table when a register is assigned to a constant.
The method also returns whether the instruction will be deleted after constant folding.

Each value defines a `ResolveConst` method that returns whether the value is constant.
A register is considered constant if it appears in the lookup table.

`llvm/optimize.go` calls the optimization on each function of an LLVM IR module.

=== Backend: CodeGen: Out-Of-SSA

Undertaker: Yinong Wang

`llvm/codegen_outofssa.go` removes phi instructions at the beginning of each block and add pseudo move instructions to the end of the parent blocks
Afterwards, each instruction is given an index number which will be useful for liveness analysis.

=== Backend: CodeGen: Liveness Analysis

Undertaker: Mark Wolgin, Yinong Wang

`llvm/codegen_liveness.go` computes the liveness of each register in a function.

First, it uses the visitor pattern to scan the instructions to track each block's definitions and last uses of registers.
This is possible because each instruction defines a method called `ResolveLiveness` that returns the registers it defines and uses.

Then, it uses the fixed-point algorithm to compute the set of registers each block inherits from its parents and passes down to its children.

Afterwards, in computes the live interval of each register.
A register's birth is set to its earliers definition in any block.
A register's death is set to its last use in any block.
If a register is passed down to a block's children, its last use within the block is considered to be at the terminator instruction of the block.

=== Backend: CodeGen: Register Allocation

Undertaker: Mark Wolgin, Yinong Wang

`llvm/codegen_registers.go` assigns registers to ARM64 registers for each function.
Specifically, it scans through the registers ordered by their birth time and assigns an available register if possible.
If there are no available registers left, the variable with the farthest death time is pushed to spill.
As a result, each register will be assigned a physical register or a spill location on the stack.

=== Backend: CodeGen: ARM64 Assembly LLVM IR $->$ ARM64 Assembly

Undertaker: Yinong Wang

`arm/` defines a set of types that represent a program in ARM64 assembly, as shown in @arm.


#figure(
    scope: "parent",
    placement: bottom,
    caption: "A Representation of a Program in ARM64 Assembly",
)[
    ```
        - interface Arm64 = ToArmCode()
            - struct Program = Filename + Arch + []GlobalVar + []StaticStr + []Function
            - struct Function = id + []Region
            - struct Region = id + []Instruction
            - interface Instruction = GetResult()
                - struct BinOpInstr: BinaryOp Register, Register, Value
                - struct MovInstr: mov Register, Value
                - struct MovzInstr: movz Register, Value
                - struct MovkInstr: movk Register, Value
                - struct LslInstr: lsl Register, Register, Imm
                - struct StrInstr: str Register, Value
                - struct LdrInstr: ldr Register, Value
                - struct RetInstr: ret
                - struct AdrpInstr: adrp Register, Value
                - struct BlInstr: bl Function
                - struct BInstr: b Region
                - struct CsetInstr: cset Register, Cond
                - struct CmpInstr: cmp Register, Value
                - struct CnbzInstr: cnbz Register, Region
            - interface Value = Val()
                - struct Imm = val
                - enum string Register
                    - ArgRegisters = []Register{X0, X1, X2, X3, X4, X5, X6, X7}
                    - CallerSaved = ArgRegisters + []Register{X9, X10, X11, X12, X13, X14, X15}
                    - CalleeSaved = []Register{X19, X20, X21, X22, X23, X24, X25, X26, X27, X28}
                    - Scratch = []Register{X16, X17}
                - struct MemLocale = Value + offset
                - struct Lo12 = Value
                - interface GlobalDef = Id()
                    - struct GlobalVar = id
                    - struct StaticStr = id + string
            - enum string BinaryOp
            - enum string Cond
    ```
] <arm>

=== Backend: CodeGen: LLVM IR $->$ ARM64 Assembly

Undertaker: Mark Wolgin, Yinong Wang

`llvm/codegen.go` takes an LLVM IR module and translate into an ARM64 assembly program.
First, it adds global variable and static string definitions to the program.
Then, for each function in the module, it transforms it to the out-of-ssa form, compute register liveness, and allocate physical registers.
Afterwards, it translates the function into ARM64 assembly.

`llvm/codegen_toarm.go` defines how each function is translated to ARM64 assembly.

First, it adds an entry region that moves the SP register, saves callee saved registers, and load function arguments from registers or stack memory locations.

Then, it creates a new region for each block and uses the visitor pattern to translate instructions into ARM64 assembly code.
Each instruction implements the `ResolveARM` method the translates itself to ARM64 assembly.
This method selectively returns a value that contains the result of evaluating the instruction.
Each value type implements the `ResolveARM` method that adds ARM64 assembly code for accessing the value.
This method returns a value for its caller to use it in translation.

Finally, it adds an exit region that resets the SP register back to its previous location and restores the callee saved registers.



=== Backend: Codegen: Reduce Code Size
Undertaker: Mark Wolgin

The design reduces codegen by reducing duplicated static strings. That is to say, the same static string will only have one definition in the assembly code.

See `README.md` for a detailed explanation.

== The Compiler Program
`compiler/compiler.go` takes the input source code and pipes it through the phases described above one by one.
If a phase reports any error, it does not proceed to the next phase.

It can be configured for the input source path, target triple, target format, optimization level, and whether to show debug info including the token stream, the AST, and the symbol table.
Specifications can be found in `README.md`.

= Dev Environment
== Testing
Undertaker: Mark Wolgin, Yinong Wang

See `README.md`.

== Benchmarking
Undertaker: Mark Wolgin, Yinong Wang

See `README.md`.

== Tooling
Undertaker: Mark Wolgin

See `README.md`.

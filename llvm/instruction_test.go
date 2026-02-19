package llvm

// import (
//     "testing"
// )

// func TestAllocaInstruction_String(t *testing.T) {
//     point2D := &StructDecl{
//         StructEntry:   nil,
//         formattedName: "%struct.Point2D",
//         Types:         []LLVMAccessor{},
//     }
//     type fields struct {
//         destReg Memory
//         destTy  LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {name: "Alloc Int", fields: fields{
//             destReg: &Register{
//                 reg: "%a",
//                 ty:  I64,
//             },
//             destTy: I64,
//         }, want: "%a = alloca i64"},
//         {name: "Alloc Bool", fields: fields{
//             destReg: &Register{
//                 reg: "%b",
//                 ty:  I64,
//             },
//             destTy: I64,
//         }, want: "%b = alloca i64"},
//         {name: "Alloc Pointer", fields: fields{
//             destReg: &Register{
//                 reg: "%p",
//                 ty:  point2D,
//             },
//             destTy: point2D,
//         }, want: "%p = alloca %struct.Point2D*"},
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := AllocaInstruction{
//                 destReg: tt.fields.destReg,
//                 destTy:  tt.fields.destTy,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestAllocaInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         destReg Memory
//         destTy  LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {name: "Alloc Int", fields: fields{
//             destReg: &Register{
//                 reg: "%a",
//                 ty:  I64,
//             },
//             destTy: I64,
//         }},
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := AllocaInstruction{
//                 destReg: tt.fields.destReg,
//                 destTy:  tt.fields.destTy,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestArithmeticInstruction_String(t *testing.T) {
//     type fields struct {
//         operand Operand
//         destReg Memory
//         ty      LLVMAccessor
//         op1     Memory
//         op2     Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             "Add operand", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Literal{
//                     lit: "5",
//                     ty:  I64,
//                 },
//                 op2: &Register{
//                     reg: "%z",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Add,
//             }, "%a = add i64 5, i64 %z",
//         },
//         {
//             "Sub operand", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Literal{
//                     lit: "5",
//                     ty:  I64,
//                 },
//                 op2: &Register{
//                     reg: "%z",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Sub,
//             }, "%a = sub i64 5, i64 %z",
//         },
//         {
//             "Mul operand", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Literal{
//                     lit: "5",
//                     ty:  I64,
//                 },
//                 op2: &Register{
//                     reg: "%z",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Mul,
//             }, "%a = mul i64 5, i64 %z",
//         },
//         {
//             "Div operand", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Literal{
//                     lit: "5",
//                     ty:  I64,
//                 },
//                 op2: &Register{
//                     reg: "%z",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Div,
//             }, "%a = div i64 5, i64 %z",
//         },
//         {
//             "Div Just Ints", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Literal{
//                     lit: "5",
//                     ty:  I64,
//                 },
//                 op2: &Literal{
//                     lit: "10",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Div,
//             }, "%a = div i64 5, i64 10",
//         },
//         {
//             "Div Just Regs", fields{
//                 destReg: &Register{
//                     reg: "%a",
//                     ty:  I64,
//                 },
//                 op1: &Register{
//                     reg: "%l",
//                     ty:  I64,
//                 },
//                 op2: &Register{
//                     reg: "%z",
//                     ty:  I64,
//                 },
//                 ty:      I64,
//                 operand: Div,
//             }, "%a = div i64 %l, i64 %z",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             a := ArithmeticInstruction{
//                 operand: tt.fields.operand,
//                 destReg: tt.fields.destReg,
//                 ty:      tt.fields.ty,
//                 op1:     tt.fields.op1,
//                 op2:     tt.fields.op2,
//             }
//             if got := a.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestArithmeticInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         operand Operand
//         destReg Memory
//         ty      LLVMAccessor
//         op1     Memory
//         op2     Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             "Div operand", fields{
//                 destReg: nil,
//                 op1:     nil,
//                 op2:     nil,
//                 ty:      I64,
//                 operand: Div,
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             a := ArithmeticInstruction{
//                 operand: tt.fields.operand,
//                 destReg: tt.fields.destReg,
//                 ty:      tt.fields.ty,
//                 op1:     tt.fields.op1,
//                 op2:     tt.fields.op2,
//             }
//             a.isInstruction()
//         })
//     }
// }

// func TestBitcastInstruction_String(t *testing.T) {
//     type fields struct {
//         destReg     Memory
//         sourceTy    LLVMAccessor
//         sourceValue Memory
//         destTy      LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Downcast int to int",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%bc",
//                     ty:  nil,
//                 },
//                 destTy:   I32,
//                 sourceTy: I64,
//                 sourceValue: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//             },
//             want: "%bc = bitcast i64 %r1 to i32",
//         },
//         {
//             name: "Upcast int to int",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%bc",
//                     ty:  nil,
//                 },
//                 destTy:   I64,
//                 sourceTy: I8,
//                 sourceValue: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//             },
//             want: "%bc = bitcast i8 %r1 to i64",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := BitcastInstruction{
//                 destReg:     tt.fields.destReg,
//                 sourceTy:    tt.fields.sourceTy,
//                 sourceValue: tt.fields.sourceValue,
//                 destTy:      tt.fields.destTy,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestBitcastInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         destReg     Memory
//         sourceTy    LLVMAccessor
//         sourceValue Memory
//         destTy      LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             name: "Downcast int to int",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%bc",
//                     ty:  nil,
//                 },
//                 destTy:   I32,
//                 sourceTy: I64,
//                 sourceValue: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := BitcastInstruction{
//                 destReg:     tt.fields.destReg,
//                 sourceTy:    tt.fields.sourceTy,
//                 sourceValue: tt.fields.sourceValue,
//                 destTy:      tt.fields.destTy,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestCallInstruction_String(t *testing.T) {
//     type fields struct {
//         destReg  Memory
//         function *FunctionDeclaration
//         args     []*FunctionArgumentInstruction
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Call into function: nil args",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%reslt",
//                 },
//                 function: &FunctionDeclaration{
//                     retTy:      I1,
//                     funcName:   "Voltaire",
//                     parameters: nil,
//                     block:      nil,
//                 },
//                 args: nil,
//             },
//             want: "%reslt = call i1 @Voltaire()",
//         },
//         {
//             name: "Call into function: no args",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%reslt",
//                 },
//                 function: &FunctionDeclaration{
//                     retTy:      I1,
//                     funcName:   "Voltaire",
//                     parameters: make([]LLVMAccessor, 0),
//                     block:      nil,
//                 },
//                 args: make([]*FunctionArgumentInstruction, 0),
//             },
//             want: "%reslt = call i1 @Voltaire()",
//         },
//         {
//             name: "Call into function: One arg",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%reslt",
//                 },
//                 function: &FunctionDeclaration{
//                     retTy:      I1,
//                     funcName:   "Voltaire",
//                     parameters: append(make([]LLVMAccessor, 0), I64),
//                     block:      nil,
//                 },
//                 args: append(make([]*FunctionArgumentInstruction, 0), &FunctionArgumentInstruction{
//                     ty: I64,
//                     value: &Register{
//                         reg: "%r1",
//                         ty:  I64,
//                     },
//                 }),
//             },
//             want: "%reslt = call i1 @Voltaire(i64 %r1)",
//         },
//         {
//             name: "Call into function: One+ arg",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%reslt",
//                 },
//                 function: &FunctionDeclaration{
//                     retTy:      I1,
//                     funcName:   "Voltaire",
//                     parameters: append(make([]LLVMAccessor, 0), I64, I16),
//                     block:      nil,
//                 },
//                 args: append(make([]*FunctionArgumentInstruction, 0), &FunctionArgumentInstruction{
//                     ty: I64,
//                     value: &Register{
//                         reg: "%r1",
//                         ty:  I64,
//                     },
//                 }, &FunctionArgumentInstruction{
//                     ty: I16,
//                     value: &Register{
//                         reg: "%r2",
//                         ty:  I16,
//                     },
//                 }),
//             },
//             want: "%reslt = call i1 @Voltaire(i64 %r1, i16 %r2)",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := CallInstruction{
//                 destReg:  tt.fields.destReg,
//                 function: tt.fields.function,
//                 args:     tt.fields.args,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestCallInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         destReg  Memory
//         function *FunctionDeclaration
//         args     []*FunctionArgumentInstruction
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             name: "Call into function: no args",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%reslt",
//                 },
//                 function: &FunctionDeclaration{
//                     retTy:      I1,
//                     funcName:   "Voltaire",
//                     parameters: make([]LLVMAccessor, 0),
//                     block:      nil,
//                 },
//                 args: make([]*FunctionArgumentInstruction, 0),
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := CallInstruction{
//                 destReg:  tt.fields.destReg,
//                 function: tt.fields.function,
//                 args:     tt.fields.args,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestFunctionArgumentInstruction_String(t *testing.T) {
//     type fields struct {
//         ty    LLVMAccessor
//         value Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Basic Function Argument",
//             fields: fields{
//                 ty: I32,
//                 value: &Literal{
//                     lit: "100",
//                     ty:  I32,
//                 },
//             },
//             want: "i32 100",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := FunctionArgumentInstruction{
//                 ty:    tt.fields.ty,
//                 value: tt.fields.value,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestFunctionArgumentInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         ty    LLVMAccessor
//         value Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         // TODO: Add test cases.
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := FunctionArgumentInstruction{
//                 ty:    tt.fields.ty,
//                 value: tt.fields.value,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestLoadInstruction_String(t *testing.T) {
//     point2D := &StructDecl{
//         StructEntry:   nil,
//         formattedName: "%struct.Point2D",
//         Types:         []LLVMAccessor{},
//     }
//     type fields struct {
//         targetReg Memory
//         targetTy  LLVMAccessor
//         sourceTy  LLVMAccessor
//         sourceReg Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Load into Register",
//             fields: fields{
//                 targetReg: &Register{
//                     reg: "%reslt",
//                     ty:  I64,
//                 },
//                 targetTy: I64,
//                 sourceTy: I64,
//                 sourceReg: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//             },
//             want: "%reslt = load i64, i64* %r1",
//         },
//         {
//             name: "Load into struct",
//             fields: fields{
//                 targetReg: &Register{
//                     reg: "%reslt",
//                     ty:  point2D,
//                 },
//                 targetTy: point2D,
//                 sourceTy: point2D,
//                 sourceReg: &Register{
//                     reg: "%r1",
//                     ty:  point2D,
//                 },
//             },
//             want: "%reslt = load %struct.Point2D*, %struct.Point2D** %r1",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := LoadInstruction{
//                 targetReg: tt.fields.targetReg,
//                 targetTy:  tt.fields.targetTy,
//                 sourceTy:  tt.fields.sourceTy,
//                 sourceReg: tt.fields.sourceReg,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestLoadInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         targetReg Memory
//         targetTy  LLVMAccessor
//         sourceTy  LLVMAccessor
//         sourceReg Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             name: "Load into Register",
//             fields: fields{
//                 targetReg: &Register{
//                     reg: "%reslt",
//                     ty:  I64,
//                 },
//                 targetTy: I64,
//                 sourceTy: I64,
//                 sourceReg: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := LoadInstruction{
//                 targetReg: tt.fields.targetReg,
//                 targetTy:  tt.fields.targetTy,
//                 sourceTy:  tt.fields.sourceTy,
//                 sourceReg: tt.fields.sourceReg,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestReturnInstruction_String(t *testing.T) {
//     type fields struct {
//         returnValue Memory
//         returnType  LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Return value",
//             fields: fields{
//                 returnValue: &Register{
//                     reg: "%pythons",
//                     ty:  I64,
//                 },
//                 returnType: I64,
//             },
//             want: "ret i64 %pythons",
//         },
//         {
//             name: "Return Void",
//             fields: fields{
//                 returnValue: nil,
//                 returnType:  VOID,
//             },
//             want: "ret void",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := ReturnInstruction{
//                 returnValue: tt.fields.returnValue,
//                 returnType:  tt.fields.returnType,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestReturnInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         returnValue Memory
//         returnType  LLVMAccessor
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             name: "Return value",
//             fields: fields{
//                 returnValue: &Register{
//                     reg: "%pythons",
//                     ty:  I64,
//                 },
//                 returnType: I64,
//             },
//         },
//         {
//             name: "Return Void",
//             fields: fields{
//                 returnValue: nil,
//                 returnType:  VOID,
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := ReturnInstruction{
//                 returnValue: tt.fields.returnValue,
//                 returnType:  tt.fields.returnType,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestStoreInstruction_String(t *testing.T) {
//     point2D := &StructDecl{
//         StructEntry:   nil,
//         formattedName: "%struct.Point2D",
//         Types:         []LLVMAccessor{},
//     }
//     type fields struct {
//         sourceTy    LLVMAccessor
//         sourceValue Memory
//         destReg     Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Store Literal Value",
//             fields: fields{
//                 sourceTy: I64,
//                 sourceValue: &Literal{
//                     lit: "10",
//                     ty:  I64,
//                 },
//                 destReg: &Register{
//                     reg: "%r2",
//                     ty:  I64,
//                 },
//             },
//             want: "store i64 10, i64* %r2",
//         },
//         {
//             name: "Store Register Value",
//             fields: fields{
//                 sourceTy: I64,
//                 sourceValue: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//                 destReg: &Register{
//                     reg: "%r2",
//                     ty:  I64,
//                 },
//             },
//             want: "store i64 %r1, i64* %r2",
//         },
//         {
//             name: "Store Struct Value",
//             fields: fields{
//                 sourceTy: point2D,
//                 sourceValue: &Register{
//                     reg: "%r2",
//                     ty:  point2D,
//                 },
//                 destReg: &Register{
//                     reg: "%r3",
//                     ty:  point2D,
//                 },
//             },
//             want: "store %struct.Point2D* %r2, %struct.Point2D** %r3",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := StoreInstruction{
//                 sourceTy:    tt.fields.sourceTy,
//                 sourceValue: tt.fields.sourceValue,
//                 destReg:     tt.fields.destReg,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestStoreInstruction_isInstruction(t *testing.T) {
//     type fields struct {
//         sourceTy    LLVMAccessor
//         sourceValue Memory
//         destReg     Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//     }{
//         {
//             name: "Store Register Value",
//             fields: fields{
//                 sourceTy: I64,
//                 sourceValue: &Register{
//                     reg: "%r1",
//                     ty:  I64,
//                 },
//                 destReg: &Register{
//                     reg: "%r2",
//                     ty:  I64,
//                 },
//             },
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := StoreInstruction{
//                 sourceTy:    tt.fields.sourceTy,
//                 sourceValue: tt.fields.sourceValue,
//                 destReg:     tt.fields.destReg,
//             }
//             i.isInstruction()
//         })
//     }
// }

// func TestGetElementPointerInstruction_String(t *testing.T) {
//     point2D := &StructDecl{
//         StructEntry:   nil,
//         formattedName: "%struct.Point2D",
//         Types:         []LLVMAccessor{},
//     }
//     type fields struct {
//         destReg   Memory
//         ty        *StructDecl
//         ptrSource Memory
//         offset    int
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Get Field Value from Struct",
//             fields: fields{
//                 destReg: &Register{
//                     reg: "%r2",
//                     ty:  I64,
//                 },
//                 ty: point2D,
//                 ptrSource: &Register{
//                     reg: "%r3",
//                     ty:  point2D,
//                 },
//                 offset: 1,
//             },
//             want: "%r2 = getelementptr %struct.Point2D, %struct.Point2D* %r3, i32 0, i32 1",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := GetElementPointerInstruction{
//                 destReg:   tt.fields.destReg,
//                 ty:        tt.fields.ty,
//                 ptrSource: tt.fields.ptrSource,
//                 offset:    tt.fields.offset,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

// func TestCallScanfInstruction_String(t *testing.T) {
//     type fields struct {
//         destReg Memory
//     }
//     tests := []struct {
//         name   string
//         fields fields
//         want   string
//     }{
//         {
//             name: "Call Scanf, Oh boy...",
//             fields: fields{
//                 destReg: &GlobalVariable{
//                     nil,
//                     "@globalInit",
//                     I64,
//                     "0",
//                 },
//             },
//             want: "call i32 (i8*, ...) @scanf(i8* getelementptr inbounds ([4 x i8], [4 x i8]* @.read, i32 0, i32 0), i64* @globalInit)",
//         },
//     }
//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             i := CallScanfInstruction{
//                 destReg: tt.fields.destReg,
//             }
//             if got := i.String(); got != tt.want {
//                 t.Errorf("String() = %v, want %v", got, tt.want)
//             }
//         })
//     }
// }

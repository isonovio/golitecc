; Auto-Generated LLVM IR Code

source_filename = ""
target triple = "x86_64-pc-linux-gnu"

; Type Definitions:

; Global Variable Declarations:
@_scan = common global i64 0

; Static String Declarations:
@_str_0 = private unnamed_addr constant [4 x i8] c"%ld\00"

; Function Definitions:
define i64 @main() {
  L0:
    %x = alloca i64
    store i64 10, i64* %x
    ret i64 0
}

; Function Declarations:
declare i32 @scanf(i8*, ...)
declare i8* @malloc(i32)
declare void @free(i8*)
declare i32 @printf(i8*, ...)

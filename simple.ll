; Auto-Generated LLVM IR Code

source_filename = "simple"
target triple = "x86_64-linux-gnu"

; Type Definitions:
%struct.Point2D = type {i64, i64}
%struct.TwoPoints = type {%struct.Point2D*, %struct.Point2D*}

; Global Variable Declarations:
@.scan = common global i64 0
@globalSc = common global i64 0

; Static String Declarations:
@.str.0 = private unnamed_addr constant [4 x i8] c"%ld\00"
@.str.1 = private unnamed_addr constant [4 x i8] c"%ld\00"

; Function Definitions:
define i64 @abs() {
  L0:
    %.r3 = icmp eq i64 0, 0
    br i1 %.r3, label %L1, label %L2
  L1:
    br label %L3
  L2:
    br label %L3
  L3:
    %.r5 = phi i64 [1, %L1], [2, %L2]
    ret i64 %.r5
}
define i64 @fabs() {
  L0:
    ret i64 100
}
define void @scanners() {
  L0:
    %.r1 = getelementptr [4 x i8], [4 x i8]* @.str.0, i32 0, i32 0
    call i32 (i8*, ...) @scanf(i8* %.r1, i64* @.scan)
    %.r2 = load i64, i64* @.scan
    %.r3 = getelementptr [4 x i8], [4 x i8]* @.str.0, i32 0, i32 0
    call i32 (i8*, ...) @scanf(i8* %.r3, i64* @.scan)
    %.r4 = load i64, i64* @.scan
    store i64 %.r4, i64* @globalSc
    ret void
}
define void @mallocAndFree() {
  L0:
    %.r1 = call i8* (i32) @malloc(i32 16)
    %.r2 = bitcast i8* %.r1 to %struct.Point2D*
    call void (i8*) @free(%struct.Point2D* %.r2)
    ret void
}
define i64 @main() {
  L0:
    %.r1 = add i64 3, 4
    %.r2 = add i64 %.r1, 5
    %.r5 = mul i64 0, 2
    %.r6 = sub i64 0, 1
    %.r7 = sdiv i64 %.r5, %.r6
    %.r8 = sub i64 %.r2, %.r7
    %.r10 = xor i1 1, 1
    %.r11 = getelementptr [4 x i8], [4 x i8]* @.str.1, i32 0, i32 0
    call i32 (i8*, ...) @printf(i8* %.r11, i64 %.r2)
    ret i64 0
}

; Function Declarations:
declare i8* @malloc(i32)
declare void @free(i8*)
declare i32 @printf(i8*, ...)
declare i32 @scanf(i8*, ...)

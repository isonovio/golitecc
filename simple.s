.arch armv8-a

@ End of Globals

.text
	.type scanners %function
	.global scanners
	.p2align	2
scanners:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp - #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp - #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	@ Implement me getelementptr [4 x i8], [4 x i8]* @.str.0, i32 0, i32 0
	MOV x10, x10			@ mov x10, x10
	@ Implement me scanf
	MOV x10, x10			@ mov x10, x10
	MOV x10, x10			@ mov x10, x10
	@ Implement me getelementptr [4 x i8], [4 x i8]* @.str.0, i32 0, i32 0
	MOV x10, x10			@ mov x10, x10
	@ Implement me scanf
	MOV x10, x10			@ mov x10, x10
	MOV x10, x10			@ mov x10, x10
	MOV x10, x10			@ mov x10, x10
	.size scanners, (.-scanners)

	.type mallocAndFree %function
	.global mallocAndFree
	.p2align	2
mallocAndFree:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp - #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp - #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	@ Implement me malloc
	MOV x10, x10			@ mov x10, x10
	@ Implement me bitcast i8* %.r1 to %struct.Point2D*
	MOV x10, x10			@ mov x10, x10
	@ Implement me free
	.size mallocAndFree, (.-mallocAndFree)

	.type main %function
	.global main
	.p2align	2
main:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #32			@ sp = sp - #32
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp - #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	ADD x10, x10, x10			@ x10 = x10 + x10
	MOV x10, x10			@ mov x10, x10
	ADD x10, x10, x10			@ x10 = x10 + x10
	MOV x10, x10			@ mov x10, x10
	MUL x10, x10, x10			@ x10 = x10 * x10
	MOV x10, x10			@ mov x10, x10
	SUB x10, x10, x10			@ x10 = x10 - x10
	MOV x10, x10			@ mov x10, x10
	SDIV x10, x10, x10			@ x10 = x10 / x10
	MOV x10, x10			@ mov x10, x10
	SUB x10, x10, x10			@ x10 = x10 - x10
	MOV x10, x10			@ mov x10, x10
	EOR x10, x10, x10
	MOV x10, x10			@ mov x10, x10
	@ Implement me getelementptr [4 x i8], [4 x i8]* @.str.1, i32 0, i32 0
	MOV x10, x10			@ mov x10, x10
	@ Implement me printf
	.size main, (.-main)

	.type abs %function
	.global abs
	.p2align	2
abs:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp - #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp - #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	@ Implement me icmp eq i64 0, 0
	MOV x10, x10			@ mov x10, x10
.L1:
.L2:
.L3:
	@ Implement me phi i64 [1, %L1], [2, %L2]
	MOV x10, x10			@ mov x10, x10
	.size abs, (.-abs)

	.type fabs %function
	.global fabs
	.p2align	2
fabs:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp - #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp - #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	.size fabs, (.-fabs)

@ Static Strings

.FMTSTR1:
	.asciz	"%ld"
	.size	.PRINT, 4

.FMTSTR2:
	.asciz	"%ld"
	.size	.PRINT, 4


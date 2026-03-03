.arch armv8-a

@ End of Globals

.text
	.type mallocAndFree %function
	.global mallocAndFree
	.p2align	2
mallocAndFree:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp + #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp + #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(<nil>)
	.size mallocAndFree, (.-mallocAndFree)

	.type main %function
	.global main
	.p2align	2
main:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #32			@ sp = sp + #32
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp + #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(<nil>)
	.size main, (.-main)

	.type abs %function
	.global abs
	.p2align	2
abs:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp + #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp + #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	%!s(PANIC=String method: implement me)
.L1:
.L2:
.L3:
	%!s(PANIC=String method: implement me)
	.size abs, (.-abs)

	.type fabs %function
	.global fabs
	.p2align	2
fabs:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp + #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp + #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	.size fabs, (.-fabs)

	.type scanners %function
	.global scanners
	.p2align	2
scanners:
	@ We are always allocating space on the stack pointer, in case we need it in the future.
	SUB sp, sp, #16			@ sp = sp + #16
	@ We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp.
	SUB sp, sp, #16			@ sp = sp + #16
	STP x29, x30 [sp]
	MOV x29, sp			@ mov x29, sp
	b .L0
.L0:
	%!s(PANIC=String method: implement me)
	%!s(<nil>)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	%!s(<nil>)
	%!s(PANIC=String method: implement me)
	%!s(PANIC=String method: implement me)
	.size scanners, (.-scanners)

@ Static Strings

.FMTSTR1:
	.asciz	"%ld"
	.size	.PRINT, 4

.FMTSTR2:
	.asciz	"%ld"
	.size	.PRINT, 4


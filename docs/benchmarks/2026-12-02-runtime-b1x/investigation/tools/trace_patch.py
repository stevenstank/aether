import sys
p=sys.argv[1]; s=open(p).read()
def rep(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
# heap extension event
rep("""	movq	%rcx, .Lhigh(%rip)
5:	cmpq	.Lhint(%rip), %rax""","""	pushq	%rcx
	pushq	%rdi
	movq	%rdi, .Ltev+8(%rip)
	movq	%rax, .Ltev+16(%rip)
	movq	.Lhigh(%rip), %rdi
	movq	%rdi, .Ltev+24(%rip)
	movl	$3, %edi
	call	.Ltevent
	popq	%rdi
	popq	%rcx
	movq	%rcx, .Lhigh(%rip)
5:	cmpq	.Lhint(%rip), %rax""")
rep("""	pushq	%rdi
	movq	.Lbase(%rip), %r15
	movq	.Lpt(%rip), %rbx""","""	pushq	%rdi
	movl	$1, %edi
	call	.Ltsnap
	movq	.Lbase(%rip), %r15
	movq	.Lpt(%rip), %rbx""")
rep("""	call	aether.gorelease	# idle goroutine stacks (D-062)
""","""	call	aether.gorelease	# idle goroutine stacks (D-062)
	movl	$2, %edi
	call	.Ltsnap
""")
rep("""	.section	.rodata
.Loommsg:""","""# Tracing (scratch only): records to fd 3.
.Ltevent:
	pushq	%rax
	pushq	%rcx
	pushq	%rdx
	pushq	%rsi
	pushq	%rdi
	pushq	%r11
	movq	%rdi, .Ltev(%rip)
	movl	$3, %edi
	leaq	.Ltev(%rip), %rsi
	movl	$32, %edx
	movl	$1, %eax
	syscall
	popq	%r11
	popq	%rdi
	popq	%rsi
	popq	%rdx
	popq	%rcx
	popq	%rax
	ret
.Ltsnap:
	pushq	%rax
	pushq	%rcx
	pushq	%rdx
	pushq	%rsi
	pushq	%rdi
	pushq	%r8
	pushq	%r9
	pushq	%r10
	pushq	%r11
	movq	%rdi, .Ltev(%rip)
	movq	.Lhigh(%rip), %rax
	movq	%rax, .Ltev+8(%rip)
	movq	.Lnextgc(%rip), %rax
	movq	%rax, .Ltev+16(%rip)
	movq	.Lallocated(%rip), %rax
	movq	%rax, .Ltev+24(%rip)
	movl	$3, %edi
	leaq	.Ltev(%rip), %rsi
	movl	$32, %edx
	movl	$1, %eax
	syscall
	movl	$3, %edi
	movq	.Lpt(%rip), %rsi
	movq	.Lhigh(%rip), %rdx
	shlq	$3, %rdx
	movl	$1, %eax
	syscall
	movq	.Lbase(%rip), %rdi
	movq	.Lhigh(%rip), %rsi
	shlq	$13, %rsi
	leaq	.Ltvec(%rip), %rdx
	movl	$27, %eax
	syscall
	movl	$3, %edi
	leaq	.Ltvec(%rip), %rsi
	movq	.Lhigh(%rip), %rdx
	shlq	$1, %rdx
	movl	$1, %eax
	syscall
	popq	%r11
	popq	%r10
	popq	%r9
	popq	%r8
	popq	%rdi
	popq	%rsi
	popq	%rdx
	popq	%rcx
	popq	%rax
	ret

	.section	.rodata
.Loommsg:""")
rep("""	.bss
	.p2align	3
.Lbase:""","""	.bss
	.p2align	3
.Ltev:
	.zero	32
.Ltvec:
	.zero	16777216
.Lbase:""")
open(p,'w').write(s)

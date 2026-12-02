import sys
p=sys.argv[1]; s=open(p).read()
def rep(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
rep("""	movq	%rcx, .Lhigh(%rip)
5:	cmpq	.Lhint(%rip), %rax""","""	movq	%rcx, %r11		# the pages added, as bytes
	subq	%r10, %r11
	shlq	$13, %r11
	addq	%r11, .Lextended(%rip)
	movq	%rcx, .Lhigh(%rip)
5:	cmpq	.Lhint(%rip), %rax""")
rep("""	addq	$.Lpage-1, %rax
	shrq	$13, %rax
	movq	%rax, %r14		# the budget, in pages""","""	subq	.Lextended(%rip), %rax	# less what the heap grew by
	jae	0f
	xorl	%eax, %eax
0:	movq	$0, .Lextended(%rip)
	addq	$.Lpage-1, %rax
	shrq	$13, %rax
	movq	%rax, %r14		# the budget, in pages""")
rep(""".Lnextgc:
	.zero	8
""",""".Lnextgc:
	.zero	8
.Lextended:
	.zero	8
""")
open(p,'w').write(s)

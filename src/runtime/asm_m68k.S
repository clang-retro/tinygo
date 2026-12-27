// Assembly helpers of the runtime for the Motorola 68000 family.
// Arguments are on the stack. d2-d7 and a2-a6 are callee-saved.

.section .text.tinygo_scanCurrentStack
.global  tinygo_scanCurrentStack
.type    tinygo_scanCurrentStack, @function
tinygo_scanCurrentStack:
    // Push the callee-saved registers, so that the GC finds the pointers in
    // them when it scans the stack.
    movem.l %d2-%d7/%a2-%a6, -(%sp)

    // Scan the stack, from the current stack pointer.
    move.l %sp, -(%sp)
    jsr tinygo_scanstack

    // Remove the argument and the saved registers (11 * 4 + 4 bytes). The
    // registers do not change, so they need not be restored.
    lea (48,%sp), %sp
    rts

.section .text.tinygo_longjmp
.global  tinygo_longjmp
.type    tinygo_longjmp, @function
tinygo_longjmp:
    // Continue at the checkpoint of the defer frame (the argument). Refer to
    // createCheckpoint in compiler/defer.go for the frame layout.
    move.l (4,%sp), %a0
    move.l (8,%a0), %a4
    move.l (12,%a0), %a5
    move.l (16,%a0), %a6
    move.l (4,%a0), %a1   // jumpPC
    move.l (%a0), %sp     // jumpSP
    // The code at the checkpoint expects a non-zero d0.
    moveq #1, %d0
    jmp (%a1)

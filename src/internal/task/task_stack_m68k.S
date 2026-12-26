// Goroutine switch for the Motorola 68000 family. Arguments are on the
// stack. d2-d7 and a2-a6 are callee-saved.

.section .text.tinygo_startTask
.global  tinygo_startTask
.type    tinygo_startTask, @function
tinygo_startTask:
    // Start a goroutine. This runs on the new stack, with the callee-saved
    // registers already loaded: a2 is the function and a3 is its only
    // argument.
    move.l %a3, -(%sp)
    jsr (%a2)

    // After return, exit this goroutine.
    jsr tinygo_task_exit

.section .text.tinygo_swapTask
.global  tinygo_swapTask
.type    tinygo_swapTask, @function
tinygo_swapTask:
    // Parameters: newStack uintptr, oldStack *uintptr.
    move.l (4,%sp), %a0
    move.l (8,%sp), %a1

    // Save all callee-saved registers on the current stack.
    movem.l %d2-%d7/%a2-%a6, -(%sp)

    // Save the current stack pointer in oldStack.
    move.l %sp, (%a1)

    // Switch to the new stack, and load its saved registers.
    move.l %a0, %sp
    movem.l (%sp)+, %d2-%d7/%a2-%a6

    // Return into the task.
    rts

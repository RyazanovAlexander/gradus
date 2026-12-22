// calc_asm, the compiler of calc by hand: it writes the assembly of the machine it is built on,
// x86-64 or AArch64, as a stack machine — an expression's value in the first register, the
// right operand of an operation pushed while the left one is computed —, and main calls the
// runtime's print_i64 with the value of each line.
#include <cstdint>
#include <fstream>
#include <ostream>
#include <stdexcept>

#include "calc.hpp"

namespace {

using calc::Expr;

#if defined(__x86_64__)

void expression(std::ostream& out, const Expr& expr) {
    if (expr.kind == Expr::Kind::Number) {
        out << "    movabsq $" << expr.value << ", %rax\n";
        return;
    }
    if (expr.kind == Expr::Kind::Negate) {
        expression(out, *expr.left);
        out << "    negq %rax\n";
        return;
    }
    expression(out, *expr.right);
    out << "    pushq %rax\n";
    expression(out, *expr.left);
    out << "    popq %rcx\n";
    switch (expr.kind) {
        case Expr::Kind::Add:
            out << "    addq %rcx, %rax\n";
            break;
        case Expr::Kind::Subtract:
            out << "    subq %rcx, %rax\n";
            break;
        case Expr::Kind::Multiply:
            out << "    imulq %rcx, %rax\n";
            break;
        case Expr::Kind::Divide:
            out << "    cqto\n    idivq %rcx\n";
            break;
        default:
            out << "    cqto\n    idivq %rcx\n    movq %rdx, %rax\n";
            break;
    }
}

void program(std::ostream& out, const calc::Program& lines) {
    out << "    .text\n    .globl main\n    .type main, @function\nmain:\n"
        << "    pushq %rbp\n    movq %rsp, %rbp\n";
    for (const auto& line : lines) {
        expression(out, *line);
        out << "    movq %rax, %rdi\n    call print_i64@PLT\n";
    }
    out << "    xorl %eax, %eax\n    popq %rbp\n    ret\n"
        << "    .section .note.GNU-stack,\"\",@progbits\n";
}

#elif defined(__aarch64__)

void expression(std::ostream& out, const Expr& expr) {
    if (expr.kind == Expr::Kind::Number) {
        const auto bits = static_cast<std::uint64_t>(expr.value);
        out << "    movz x0, #" << (bits & 0xffff) << '\n';
        for (int shift = 16; shift < 64; shift += 16) {
            out << "    movk x0, #" << ((bits >> shift) & 0xffff) << ", lsl #" << shift << '\n';
        }
        return;
    }
    if (expr.kind == Expr::Kind::Negate) {
        expression(out, *expr.left);
        out << "    neg x0, x0\n";
        return;
    }
    expression(out, *expr.right);
    out << "    str x0, [sp, #-16]!\n";
    expression(out, *expr.left);
    out << "    ldr x1, [sp], #16\n";
    switch (expr.kind) {
        case Expr::Kind::Add:
            out << "    add x0, x0, x1\n";
            break;
        case Expr::Kind::Subtract:
            out << "    sub x0, x0, x1\n";
            break;
        case Expr::Kind::Multiply:
            out << "    mul x0, x0, x1\n";
            break;
        case Expr::Kind::Divide:
            out << "    sdiv x0, x0, x1\n";
            break;
        default:
            out << "    sdiv x2, x0, x1\n    msub x0, x2, x1, x0\n";
            break;
    }
}

void program(std::ostream& out, const calc::Program& lines) {
    out << "    .text\n    .globl main\n    .type main, %function\nmain:\n"
        << "    stp x29, x30, [sp, #-16]!\n    mov x29, sp\n";
    for (const auto& line : lines) {
        expression(out, *line);
        out << "    bl print_i64\n";
    }
    out << "    mov w0, #0\n    ldp x29, x30, [sp], #16\n    ret\n"
        << "    .section .note.GNU-stack,\"\",@progbits\n";
}

#else
#error "calc_asm writes the assembly of x86-64 and of AArch64 alone"
#endif

void emit(const calc::Program& lines, const std::string& output) {
    std::ofstream out(output);
    program(out, lines);
    if (!out.flush()) {
        throw std::runtime_error("cannot be written");
    }
}

}  // namespace

int main(int argc, char** argv) { return calc::run(argc, argv, emit); }

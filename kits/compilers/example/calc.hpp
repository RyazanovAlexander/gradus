// The front end of calc, the lesson's language: a program is an expression on each line that is
// not empty, of integers of 64 bits, + - * / % and parentheses, whose values the program prints in
// order. Both compilers of the lesson share it: calc_asm writes the machine's assembly by hand, and
// calc_llvm builds LLVM's IR and lets LLVM write an object.
#pragma once

#include <cstdint>
#include <memory>
#include <stdexcept>
#include <string>
#include <string_view>
#include <vector>

namespace calc {

// An expression: a number, the negation of one, or an operation of two.
struct Expr {
    enum class Kind { Number, Negate, Add, Subtract, Multiply, Divide, Remainder };
    Kind kind = Kind::Number;
    std::int64_t value = 0;
    std::unique_ptr<Expr> left;
    std::unique_ptr<Expr> right;
};

using Program = std::vector<std::unique_ptr<Expr>>;

// An error of the source, at its line and column, both from 1.
struct Error : std::runtime_error {
    Error(int line, int column, const std::string& message);
    int line;
    int column;
};

// The program of a source, or an Error at the first place it cannot be read.
Program parse(std::string_view source);

// An expression in full parentheses, as (2 + (3 * 4)), so that a test sees how it was parsed.
std::string show(const Expr& expr);

// The command line of a compiler of calc, `compiler source -o output`: reads the source, parses it,
// and gives the program and the output's path to emit. An error of the source is printed as
// source:line:column: error: message, and the compiler exits 1.
using Emit = void (*)(const Program& program, const std::string& output);
int run(int argc, char** argv, Emit emit);

}  // namespace calc

// The lexer and the parser of calc: a lexer of one line at a time, and a parser of Pratt, whose
// binding powers give * / % precedence over + -, both associating to the left, and unary minus over
// both.
#include "calc.hpp"

#include <cctype>
#include <charconv>
#include <fstream>
#include <iostream>
#include <optional>
#include <sstream>

namespace calc {

Error::Error(int line, int column, const std::string& message)
    : std::runtime_error(message), line(line), column(column) {}

namespace {

struct Token {
    enum class Kind { Number, Operator, End };
    Kind kind;
    char op = 0;
    std::int64_t value = 0;
    int column = 0;
};

class Parser {
public:
    Parser(std::string_view text, int line) : text_(text), line_(line) { advance(); }

    std::unique_ptr<Expr> line() {
        auto expr = expression(0);
        if (token_.kind != Token::Kind::End) {
            fail("expected an operator or the end of the line");
        }
        return expr;
    }

private:
    [[noreturn]] void fail(const std::string& message) const { throw Error(line_, token_.column, message); }

    void advance() {
        while (at_ < text_.size() && std::isspace(static_cast<unsigned char>(text_[at_]))) {
            ++at_;
        }
        const int column = static_cast<int>(at_) + 1;
        if (at_ == text_.size()) {
            token_ = {Token::Kind::End, 0, 0, column};
            return;
        }
        const char c = text_[at_];
        if (std::isdigit(static_cast<unsigned char>(c))) {
            const auto start = at_;
            while (at_ < text_.size() && std::isdigit(static_cast<unsigned char>(text_[at_]))) {
                ++at_;
            }
            std::int64_t value = 0;
            const auto [end, error] = std::from_chars(text_.data() + start, text_.data() + at_, value);
            token_ = {Token::Kind::Number, 0, value, column};
            if (error != std::errc{} || end != text_.data() + at_) {
                fail("the number does not fit in 64 bits");
            }
            return;
        }
        if (std::string_view("+-*/%()").contains(c)) {
            ++at_;
            token_ = {Token::Kind::Operator, c, 0, column};
            return;
        }
        token_ = {Token::Kind::End, 0, 0, column};
        fail(std::string("unexpected character '") + c + "'");
    }

    bool is(char op) const { return token_.kind == Token::Kind::Operator && token_.op == op; }

    // The binding powers of an operator between two operands: the left one is compared with the
    // power of the expression being parsed, the right one parses the operand on the right, one more
    // than the left so that an operator of the same power binds to the left.
    static std::optional<std::pair<int, int>> infix(char op) {
        switch (op) {
            case '+':
            case '-':
                return std::pair{10, 11};
            case '*':
            case '/':
            case '%':
                return std::pair{20, 21};
            default:
                return std::nullopt;
        }
    }

    static Expr::Kind kind(char op) {
        switch (op) {
            case '+':
                return Expr::Kind::Add;
            case '-':
                return Expr::Kind::Subtract;
            case '*':
                return Expr::Kind::Multiply;
            case '/':
                return Expr::Kind::Divide;
            default:
                return Expr::Kind::Remainder;
        }
    }

    std::unique_ptr<Expr> prefix() {
        if (token_.kind == Token::Kind::Number) {
            auto number = std::make_unique<Expr>();
            number->value = token_.value;
            advance();
            return number;
        }
        if (is('(')) {
            advance();
            auto inner = expression(0);
            if (!is(')')) {
                fail("expected ')'");
            }
            advance();
            return inner;
        }
        if (is('-')) {
            advance();
            auto negate = std::make_unique<Expr>();
            negate->kind = Expr::Kind::Negate;
            negate->left = expression(30);
            return negate;
        }
        fail("expected an expression");
    }

    std::unique_ptr<Expr> expression(int power) {
        auto left = prefix();
        while (token_.kind == Token::Kind::Operator) {
            const auto powers = infix(token_.op);
            if (!powers || powers->first < power) {
                break;
            }
            auto node = std::make_unique<Expr>();
            node->kind = kind(token_.op);
            advance();
            node->left = std::move(left);
            node->right = expression(powers->second);
            left = std::move(node);
        }
        return left;
    }

    std::string_view text_;
    int line_;
    std::size_t at_ = 0;
    Token token_{Token::Kind::End};
};

}  // namespace

Program parse(std::string_view source) {
    Program program;
    int line = 0;
    while (!source.empty()) {
        ++line;
        const auto end = source.find('\n');
        const auto text = source.substr(0, end);
        source.remove_prefix(end == std::string_view::npos ? source.size() : end + 1);
        if (text.find_first_not_of(" \t\r") == std::string_view::npos) {
            continue;
        }
        program.push_back(Parser(text, line).line());
    }
    return program;
}

std::string show(const Expr& expr) {
    switch (expr.kind) {
        case Expr::Kind::Number:
            return std::to_string(expr.value);
        case Expr::Kind::Negate:
            return "(-" + show(*expr.left) + ")";
        default:
            break;
    }
    const char* op = expr.kind == Expr::Kind::Add        ? " + "
                     : expr.kind == Expr::Kind::Subtract ? " - "
                     : expr.kind == Expr::Kind::Multiply ? " * "
                     : expr.kind == Expr::Kind::Divide   ? " / "
                                                         : " % ";
    return "(" + show(*expr.left) + op + show(*expr.right) + ")";
}

int run(int argc, char** argv, Emit emit) {
    if (argc != 4 || std::string_view(argv[2]) != "-o") {
        std::cerr << "usage: " << argv[0] << " source -o output\n";
        return 2;
    }
    std::ifstream file(argv[1]);
    if (!file) {
        std::cerr << argv[1] << ": cannot be read\n";
        return 1;
    }
    std::stringstream source;
    source << file.rdbuf();
    try {
        emit(parse(source.str()), argv[3]);
    } catch (const Error& error) {
        std::cerr << argv[1] << ':' << error.line << ':' << error.column << ": error: " << error.what() << '\n';
        return 1;
    } catch (const std::exception& error) {
        std::cerr << argv[3] << ": error: " << error.what() << '\n';
        return 1;
    }
    return 0;
}

}  // namespace calc

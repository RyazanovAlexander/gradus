// The tests of calc's front end: how an expression is parsed, shown in full parentheses, and where
// an error of the source is.
#include <gtest/gtest.h>

#include "calc.hpp"

namespace {

std::string parsed(std::string_view source) {
    const auto program = calc::parse(source);
    return program.size() == 1 ? calc::show(*program.front()) : "a program of " + std::to_string(program.size()) + " lines";
}

TEST(Parse, MultiplicationBindsTighterThanAddition) {
    EXPECT_EQ(parsed("2 + 3 * 4"), "(2 + (3 * 4))");
    EXPECT_EQ(parsed("2 * 3 + 4"), "((2 * 3) + 4)");
}

TEST(Parse, OperatorsOfOnePowerAssociateToTheLeft) {
    EXPECT_EQ(parsed("10 - 4 - 3"), "((10 - 4) - 3)");
    EXPECT_EQ(parsed("100 / 10 % 3"), "((100 / 10) % 3)");
}

TEST(Parse, UnaryMinusAndParentheses) {
    EXPECT_EQ(parsed("-2 * 3"), "((-2) * 3)");
    EXPECT_EQ(parsed("-(1 + 2)"), "(-(1 + 2))");
    EXPECT_EQ(parsed("2 - -3"), "(2 - (-3))");
}

TEST(Parse, EachLineIsAnExpression) {
    EXPECT_EQ(calc::parse("1\n\n  \n2 + 2\n").size(), 2U);
    EXPECT_TRUE(calc::parse("").empty());
}

TEST(Parse, AnErrorSaysItsLineAndColumn) {
    try {
        calc::parse("1 +\n2 * )");
        FAIL() << "the source was parsed";
    } catch (const calc::Error& error) {
        EXPECT_EQ(error.line, 1);
        EXPECT_EQ(error.column, 4);
        EXPECT_STREQ(error.what(), "expected an expression");
    }
    EXPECT_THROW(calc::parse("(1 + 2"), calc::Error);
    EXPECT_THROW(calc::parse("1 2"), calc::Error);
    EXPECT_THROW(calc::parse("1 $ 2"), calc::Error);
    EXPECT_THROW(calc::parse("99999999999999999999"), calc::Error);
}

}  // namespace

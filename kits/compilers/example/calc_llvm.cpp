// calc_llvm, the compiler of calc on LLVM: it builds a module of LLVM's IR by IRBuilder — main
// calls the runtime's print_i64 with the value of each line —, checks it, and lets LLVM's code
// generator for the machine it runs on write it as an object.
#include <llvm/IR/IRBuilder.h>
#include <llvm/IR/LegacyPassManager.h>
#include <llvm/IR/Module.h>
#include <llvm/IR/Verifier.h>
#include <llvm/MC/TargetRegistry.h>
#include <llvm/Support/FileSystem.h>
#include <llvm/Support/TargetSelect.h>
#include <llvm/Support/raw_ostream.h>
#include <llvm/Target/TargetMachine.h>
#include <llvm/TargetParser/Host.h>

#include <memory>
#include <stdexcept>

#include "calc.hpp"

namespace {

using calc::Expr;

llvm::Value* expression(llvm::IRBuilder<>& builder, const Expr& expr) {
    switch (expr.kind) {
        case Expr::Kind::Number:
            return builder.getInt64(static_cast<std::uint64_t>(expr.value));
        case Expr::Kind::Negate:
            return builder.CreateNeg(expression(builder, *expr.left));
        default:
            break;
    }
    llvm::Value* left = expression(builder, *expr.left);
    llvm::Value* right = expression(builder, *expr.right);
    switch (expr.kind) {
        case Expr::Kind::Add:
            return builder.CreateAdd(left, right);
        case Expr::Kind::Subtract:
            return builder.CreateSub(left, right);
        case Expr::Kind::Multiply:
            return builder.CreateMul(left, right);
        case Expr::Kind::Divide:
            return builder.CreateSDiv(left, right);
        default:
            return builder.CreateSRem(left, right);
    }
}

void emit(const calc::Program& lines, const std::string& output) {
    llvm::InitializeNativeTarget();
    llvm::InitializeNativeTargetAsmPrinter();

    llvm::LLVMContext context;
    llvm::Module module("calc", context);
    llvm::IRBuilder<> builder(context);
    auto* print = llvm::Function::Create(
        llvm::FunctionType::get(builder.getVoidTy(), {builder.getInt64Ty()}, false),
        llvm::Function::ExternalLinkage, "print_i64", module);
    auto* main = llvm::Function::Create(llvm::FunctionType::get(builder.getInt32Ty(), false),
                                        llvm::Function::ExternalLinkage, "main", module);
    builder.SetInsertPoint(llvm::BasicBlock::Create(context, "entry", main));
    for (const auto& line : lines) {
        builder.CreateCall(print, {expression(builder, *line)});
    }
    builder.CreateRet(builder.getInt32(0));
    std::string problems;
    llvm::raw_string_ostream report(problems);
    if (llvm::verifyModule(module, &report)) {
        throw std::runtime_error("the module is not valid: " + problems);
    }

    const llvm::Triple triple(llvm::sys::getDefaultTargetTriple());
    std::string error;
    const auto* target = llvm::TargetRegistry::lookupTarget(triple, error);
    if (target == nullptr) {
        throw std::runtime_error(error);
    }
    const std::unique_ptr<llvm::TargetMachine> machine(
        target->createTargetMachine(triple, "generic", "", llvm::TargetOptions(), llvm::Reloc::PIC_));
    module.setTargetTriple(triple);
    module.setDataLayout(machine->createDataLayout());

    std::error_code code;
    llvm::raw_fd_ostream out(output, code, llvm::sys::fs::OF_None);
    if (code) {
        throw std::runtime_error(code.message());
    }
    llvm::legacy::PassManager passes;
    if (machine->addPassesToEmitFile(passes, out, nullptr, llvm::CodeGenFileType::ObjectFile)) {
        throw std::runtime_error("LLVM writes no object for " + triple.str());
    }
    passes.run(module);
}

}  // namespace

int main(int argc, char** argv) { return calc::run(argc, argv, emit); }

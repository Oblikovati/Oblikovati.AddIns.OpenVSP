// SPDX-License-Identifier: Apache-2.0

package script

import (
	"fmt"
	"math"
)

// DefaultStepBudget bounds execution of a single sandboxed script run.
const DefaultStepBudget = 10000

// HostFunc is an optional native callback exposed to sandboxed scripts.
type HostFunc func(args []float64) (float64, error)

// VM executes sandboxed AngelScript-subset AdvLink and .vspscript programs.
type VM struct {
	Vars       map[string]float64
	Funcs      map[string]HostFunc
	StepBudget int
	steps      int
	tokens     []token
	pos        int
}

// NewVM constructs a sandboxed VM preloaded with standard math constants.
//
//	vm := script.NewVM(map[string]float64{"span": 10.0})
func NewVM(initial map[string]float64) *VM {
	vars := map[string]float64{
		"PI": math.Pi,
		"E":  math.E,
	}
	for k, v := range initial {
		vars[k] = v
	}
	return &VM{
		Vars:       vars,
		Funcs:      make(map[string]HostFunc),
		StepBudget: DefaultStepBudget,
	}
}

// Run tokenizes and executes a sequence of AngelScript statements.
//
//	err := vm.Run("double area = span * chord;")
func (vm *VM) Run(src string) error {
	toks, err := tokenize(src)
	if err != nil {
		return err
	}
	vm.tokens = toks
	vm.pos = 0
	vm.steps = 0
	for vm.peek().kind != tokEOF {
		if err := vm.execStmt(); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) tick() error {
	vm.steps++
	if vm.StepBudget > 0 && vm.steps > vm.StepBudget {
		return fmt.Errorf("script: exceeded step budget (%d)", vm.StepBudget)
	}
	return nil
}

func (vm *VM) peek() token {
	if vm.pos >= len(vm.tokens) {
		return token{kind: tokEOF}
	}
	return vm.tokens[vm.pos]
}

func (vm *VM) next() token {
	t := vm.peek()
	if vm.pos < len(vm.tokens) {
		vm.pos++
	}
	return t
}

func (vm *VM) expect(k tokenKind) error {
	t := vm.next()
	if t.kind != k {
		return fmt.Errorf("script: unexpected token %q at %d", t.text, t.pos)
	}
	return nil
}

func (vm *VM) execStmt() error {
	if err := vm.tick(); err != nil {
		return err
	}
	t := vm.peek()
	if t.kind == tokSemi {
		vm.next()
		return nil
	}
	if t.kind == tokLBrace {
		return vm.execBlock()
	}
	if t.kind == tokIdent && t.text == "if" {
		return vm.execIf()
	}
	if t.kind == tokIdent && t.text == "while" {
		return vm.execWhile()
	}
	if t.kind == tokIdent && isTypeKeyword(t.text) {
		vm.next()
	}
	return vm.execAssignOrExpr()
}

func (vm *VM) execBlock() error {
	if err := vm.expect(tokLBrace); err != nil {
		return err
	}
	for vm.peek().kind != tokRBrace && vm.peek().kind != tokEOF {
		if err := vm.execStmt(); err != nil {
			return err
		}
	}
	return vm.expect(tokRBrace)
}

func (vm *VM) execIf() error {
	vm.next()
	cond, err := vm.evalParenExpr()
	if err != nil {
		return err
	}
	if cond != 0 {
		if err := vm.execStmt(); err != nil {
			return err
		}
		return vm.handleElse(false)
	}
	if err := vm.skipStmt(); err != nil {
		return err
	}
	return vm.handleElse(true)
}

func (vm *VM) evalParenExpr() (float64, error) {
	if err := vm.expect(tokLParen); err != nil {
		return 0, err
	}
	v, err := vm.evalOr()
	if err != nil {
		return 0, err
	}
	return v, vm.expect(tokRParen)
}

func (vm *VM) handleElse(run bool) error {
	if vm.peek().kind != tokIdent || vm.peek().text != "else" {
		return nil
	}
	vm.next()
	if run {
		return vm.execStmt()
	}
	return vm.skipStmt()
}

func (vm *VM) execWhile() error {
	vm.next()
	condPos := vm.pos
	for {
		if err := vm.tick(); err != nil {
			return err
		}
		vm.pos = condPos
		cond, err := vm.evalParenExpr()
		if err != nil {
			return err
		}
		if cond == 0 {
			return vm.skipStmt()
		}
		if err := vm.execStmt(); err != nil {
			return err
		}
	}
}

func (vm *VM) skipStmt() error {
	if vm.peek().kind == tokLBrace {
		return vm.skipBlock()
	}
	for vm.peek().kind != tokSemi && vm.peek().kind != tokEOF {
		vm.next()
	}
	if vm.peek().kind == tokSemi {
		vm.next()
	}
	return nil
}

func (vm *VM) skipBlock() error {
	depth := 0
	for vm.peek().kind != tokEOF {
		t := vm.next()
		if t.kind == tokLBrace {
			depth++
		}
		if t.kind == tokRBrace {
			depth--
			if depth == 0 {
				return nil
			}
		}
	}
	return fmt.Errorf("script: unterminated block")
}

func (vm *VM) execAssignOrExpr() error {
	if vm.peek().kind == tokIdent && vm.pos+1 < len(vm.tokens) && vm.tokens[vm.pos+1].kind == tokAssign {
		name := vm.next().text
		vm.next()
		val, err := vm.evalOr()
		if err != nil {
			return err
		}
		vm.Vars[name] = val
		return vm.consumeOptionalSemi()
	}
	if _, err := vm.evalOr(); err != nil {
		return err
	}
	return vm.consumeOptionalSemi()
}

func (vm *VM) consumeOptionalSemi() error {
	if vm.peek().kind == tokSemi {
		vm.next()
	}
	return nil
}

func (vm *VM) evalOr() (float64, error) {
	left, err := vm.evalAnd()
	if err != nil {
		return 0, err
	}
	for vm.peek().kind == tokOr {
		vm.next()
		right, err := vm.evalAnd()
		if err != nil {
			return 0, err
		}
		left = boolToFloat(left != 0 || right != 0)
	}
	return left, nil
}

func (vm *VM) evalAnd() (float64, error) {
	left, err := vm.evalCmp()
	if err != nil {
		return 0, err
	}
	for vm.peek().kind == tokAnd {
		vm.next()
		right, err := vm.evalCmp()
		if err != nil {
			return 0, err
		}
		left = boolToFloat(left != 0 && right != 0)
	}
	return left, nil
}

func (vm *VM) evalCmp() (float64, error) {
	left, err := vm.evalAdd()
	if err != nil {
		return 0, err
	}
	k := vm.peek().kind
	if !isCmpOp(k) {
		return left, nil
	}
	vm.next()
	right, err := vm.evalAdd()
	if err != nil {
		return 0, err
	}
	return applyCmp(k, left, right), nil
}

func (vm *VM) evalAdd() (float64, error) {
	left, err := vm.evalMul()
	if err != nil {
		return 0, err
	}
	for vm.peek().kind == tokPlus || vm.peek().kind == tokMinus {
		op := vm.next().kind
		right, err := vm.evalMul()
		if err != nil {
			return 0, err
		}
		if op == tokPlus {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (vm *VM) evalMul() (float64, error) {
	left, err := vm.evalUnary()
	if err != nil {
		return 0, err
	}
	for vm.peek().kind == tokStar || vm.peek().kind == tokSlash || vm.peek().kind == tokPercent {
		op := vm.next().kind
		right, err := vm.evalUnary()
		if err != nil {
			return 0, err
		}
		left, err = applyMul(op, left, right)
		if err != nil {
			return 0, err
		}
	}
	return left, nil
}

func (vm *VM) evalUnary() (float64, error) {
	if vm.peek().kind == tokMinus {
		vm.next()
		v, err := vm.evalUnary()
		return -v, err
	}
	if vm.peek().kind == tokNot {
		vm.next()
		v, err := vm.evalUnary()
		return boolToFloat(v == 0), err
	}
	return vm.evalPrimary()
}

func (vm *VM) evalPrimary() (float64, error) {
	t := vm.next()
	switch t.kind {
	case tokNumber:
		return t.num, nil
	case tokLParen:
		v, err := vm.evalOr()
		if err != nil {
			return 0, err
		}
		return v, vm.expect(tokRParen)
	case tokIdent:
		return vm.evalIdent(t.text)
	default:
		return 0, fmt.Errorf("script: unexpected token %q at %d", t.text, t.pos)
	}
}

func (vm *VM) evalIdent(name string) (float64, error) {
	if vm.peek().kind == tokLParen {
		return vm.evalCall(name)
	}
	if name == "true" {
		return 1, nil
	}
	if name == "false" {
		return 0, nil
	}
	v, ok := vm.Vars[name]
	if !ok {
		return 0, fmt.Errorf("script: undefined variable %q", name)
	}
	return v, nil
}

func (vm *VM) evalCall(name string) (float64, error) {
	vm.next()
	var args []float64
	for vm.peek().kind != tokRParen && vm.peek().kind != tokEOF {
		v, err := vm.evalOr()
		if err != nil {
			return 0, err
		}
		args = append(args, v)
		if vm.peek().kind == tokComma {
			vm.next()
		}
	}
	if err := vm.expect(tokRParen); err != nil {
		return 0, err
	}
	if fn, ok := vm.Funcs[name]; ok {
		return fn(args)
	}
	return evalBuiltin(name, args)
}

func evalBuiltin(name string, a []float64) (float64, error) {
	if v, ok := evalUnaryMath(name, a); ok {
		return v, nil
	}
	if v, ok := evalBinaryMath(name, a); ok {
		return v, nil
	}
	if name == "clamp" && len(a) == 3 {
		return math.Max(a[1], math.Min(a[2], a[0])), nil
	}
	return 0, fmt.Errorf("script: unknown function %q(%d args)", name, len(a))
}

var unaryMathFuncs = map[string]func(float64) float64{
	"sin":     math.Sin,
	"cos":     math.Cos,
	"tan":     math.Tan,
	"asin":    math.Asin,
	"acos":    math.Acos,
	"atan":    math.Atan,
	"sqrt":    math.Sqrt,
	"abs":     math.Abs,
	"exp":     math.Exp,
	"log":     math.Log,
	"deg2rad": func(d float64) float64 { return d * math.Pi / 180.0 },
	"rad2deg": func(r float64) float64 { return r * 180.0 / math.Pi },
}

func evalUnaryMath(name string, a []float64) (float64, bool) {
	if len(a) != 1 {
		return 0, false
	}
	fn, ok := unaryMathFuncs[name]
	if !ok {
		return 0, false
	}
	return fn(a[0]), true
}

func evalBinaryMath(name string, a []float64) (float64, bool) {
	if len(a) != 2 {
		return 0, false
	}
	switch name {
	case "pow":
		return math.Pow(a[0], a[1]), true
	case "atan2":
		return math.Atan2(a[0], a[1]), true
	case "min":
		return math.Min(a[0], a[1]), true
	case "max":
		return math.Max(a[0], a[1]), true
	default:
		return 0, false
	}
}

func isTypeKeyword(s string) bool {
	return s == "double" || s == "float" || s == "int" || s == "bool"
}

func isCmpOp(k tokenKind) bool {
	return k == tokEq || k == tokNeq || k == tokLt || k == tokLe || k == tokGt || k == tokGe
}

func applyCmp(k tokenKind, a, b float64) float64 {
	switch k {
	case tokEq:
		return boolToFloat(a == b)
	case tokNeq:
		return boolToFloat(a != b)
	case tokLt:
		return boolToFloat(a < b)
	case tokLe:
		return boolToFloat(a <= b)
	case tokGt:
		return boolToFloat(a > b)
	case tokGe:
		return boolToFloat(a >= b)
	default:
		return 0
	}
}

func applyMul(op tokenKind, a, b float64) (float64, error) {
	if op == tokStar {
		return a * b, nil
	}
	if b == 0 {
		return 0, fmt.Errorf("script: division by zero")
	}
	if op == tokSlash {
		return a / b, nil
	}
	return math.Mod(a, b), nil
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

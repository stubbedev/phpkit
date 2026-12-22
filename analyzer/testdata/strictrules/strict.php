<?php

namespace Strict\s_arith;

function f(string $a, int $b): void {
echo -$a, +$a, $a + 1, 1 + $a, $a - 1, 1 - $a, $a * 1, 1 * $a, $a / 1, 1 / $a, $a % 1, 1 % $a, $a ** 1, 1 ** $a; $c = $a; $c++; $c = $a; ++$c; $c = $a; $c += 1; $c = $a; --$c; $c = $a; $c--; }

namespace Strict\s_arrayFilter_strict;

function f(array $a): void { array_filter($a); }

namespace Strict\s_backtick_notAllowed;

echo `ls`;

namespace Strict\s_bool;

function f(int $a): void { if ($a) {} elseif ($a) {} while ($a) {} do {} while ($a);
echo !$a;
echo $a ? 1 : 2;
echo $a && $a;
echo $a || $a;
echo $a and $a;
echo $a or $a;
echo $a xor $a; }

namespace Strict\s_cast_useless;

function f(int $a, string $s, bool $b, float $f, array $r, object $o): void {
echo (int) $a, (string) $s, (bool) $b, (float) $f; print_r((array) $r); print_r((object) $o); }

namespace Strict\s_constructor_call;

class A {
public function __construct() {}
public function f(): void { $this->__construct(); self::__construct(); } }
class B extends A {
public function __construct() { parent::__construct(); }
public function g(): void { parent::__construct(); A::__construct(); } }
function f(A $a): void { $a->__construct(); }

namespace Strict\s_constructor_missingParentCall;

class A {
public function __construct() {
echo 1; } }
class B extends A {
public function __construct() {
echo 2; } }

namespace Strict\s_dynamicName;

class A {
public int $a = 1;
public static int $b = 1;
public static function g(): void {}
public function h(): void {} }
function f(A $a, string $n): void { $a->$n(); $a->{$n}; A::$n(); A::$$n; $$n = 1; $a->$n(...); A::$n(...);
echo A::{$n}; }

namespace Strict\s_empty_notAllowed;

function f(int $a): void {
echo empty($a); }

namespace Strict\s_equal_notAllowed;

function f(int $a): void {
echo $a == 1;
echo $a != 1; }

namespace Strict\s_for_variableOverwrite;

function f(int $i): void { for ($i = 0; $i < 1; $i++) {} foreach ([1] as $i) {} foreach ([1] as $i => $j) {} }

namespace Strict\s_function_strict;

function f(array $a): void { in_array(1, $a); array_search(1, $a); base64_decode("a"); array_keys($a, 1); in_array(1, $a, false); }

namespace Strict\s_staticMethod_dynamicCall;

class A {
public static function f(): void {} }
function f(A $a): void { $a->f(); $x = $a->f(...); }

namespace Strict\s_switch_type;

function f(int $a): void { switch ($a) {
case "a": break; } }

namespace Strict\s_ternary_shortNotAllowed;

function f(?bool $a): void {
echo $a ?: 1; }

namespace Strict\s_variable_implicitArray;

function f(): void { $a[] = 1; $b["x"]["y"] = 1; }

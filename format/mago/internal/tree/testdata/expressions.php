<?php
$a = $b = &$c;
$a .= $b ??= $c ** 2 ** 3;
!$a = 1; $a && $b = 1; $a and $b = 1 . 2; $a == $b = 3; $x = $a ? $b : $c = 1; $a && !$b = 1 + 2; $a || $b = $c && $d;
clone $a = 1; -$a ** 2; (int) $a instanceof B; !$a instanceof $b; @$a->b; $a instanceof namespace\B;
$a ?: $b; $a ? $b : ($c ? 1 : 2); $a ?? $b ?? $c; $a or $b xor $c and $d;
$a . $b + $c . $d; $a << 1 . 'x'; $a <=> $b; $a <> $b; $a != $b; $a | $b ^ $c & $d; ~$a % 2 * 3 / 4 - 1;
$a |> strlen(...) |> $f; $i++ + ++$i; $i-- - --$i;
true; FALSE; Null; true(); \true; self::A; parent::b(); static::$c; static::$c(); self; PHP_EOL; A\B; \C;
1; 0x1E; 1_000; 1.5e3; .5; 99999999999999999999; 0xFFFFFFFFFFFFFFFFFF; 'a'; "b"; b'c';
[1, 'a' => 2, ...$b, &$c, 'd' => &$e]; [, $a, , $b] = $c; array(1, 2,); list('a' => $a, list(, $b)) = $c; []; $a[] = 1;
$a->b; $a?->b; $a->$b; $a->{'x' . 1}; $a::B; $a::{$b}; $a::class; $a->b(); $a?->b(1); A::b(...$c); $a::$b; $a::$b(); $a->list->class();
f(...); $a->b(...); A::b(...); f(?, 1, ...); f(a: ?, b: 1); f(?); $f(1)(2)[3]; ('f')(); [A::class, 'b'](); "f"();
new A; new A(1, a: 2); new $a->b['c']($d); new ($a . 'B')(1); new static(); (new A)->b(); new A::$b; new self; new true;
clone $a; clone($a); clone($a)->b; clone($a, ['b' => 1]); clone(...); clone(...$a); clone(object: $a); clone(); clone $a->b(); clone($a,);
isset($a, $b['c'],); empty($a); eval('1'); print $a . 1; print 1 && print 2; include 'a' . 'b'; include_once 'a'; require 'a'; require_once('a');
$f = match (true) { 1, 2, => 'a', default => 'b', }; match ($a) { }; match ($a) { default, => throw new E };
$f = static function &(int $a, &$b = 1) use ($c, &$d,): ?int { return 1; }; $f = #[A] fn(&$x): int => $x <=> 1; fn&() => fn() => 1;
function g() { yield; $a = yield 1; yield 'k' => $v; yield from g(); yield /* in */ from g(); $a = (yield) + 1; f(yield, yield 1); yield -1; yield $a ?? 1; yield $a and 1; }
$$a; $$$a; ${'a' . 'b'}; $ {'c'}; $$a['b']; ${'a'}[1];
(string) $a; (bool)$a; (float) $a; (array) $a; (object) $a; ( int )$a; (void) f(); `ls`;
__LINE__ . __FILE__ . __DIR__ . __FUNCTION__ . __CLASS__ . __TRAIT__ . __METHOD__ . __NAMESPACE__ . __PROPERTY__;
$a = $b + $c = 3; $a = !$b && $c = $d ?: $e; $a > 1 && $b = $c > 2 ? 1 : 2; $a <= $b == $c; throw $a ?? new E; $x = $y instanceof A && $z;
fn() => $a = 1; $a ? fn() => 1 : 2; $a?->b['c']?->d; $a = include 'x' ?: 1; -1 + -$a; !isset($a) || !$b; $a ?: throw $b; enum(1); A\match(1);

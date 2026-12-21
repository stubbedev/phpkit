<?php
namespace Inspect\FailingOperations;
function show(mixed ...$values): void { var_dump($values); }
class Obj {}
/** @param numeric-string $ns
 * @param array<string, int> $a
 * @param \ArrayObject<string, int> $ao */
function f(string $s, $ns, int $i, ?int $ni, int|string $is, array $a, Obj $o, bool $b, float $f, $m, $ao): void {
    show($s + 1.5);
    show($s + 1);
    show($s * 2);
    show($s / 2);
    show($s % 2);
    show($s ** 2);
    show($s << 2);
    show($s & 2);
    show($s & $s);
    show($ns + 1);
    show($ni + 1);
    show($is + 1);
    show($a + 1);
    show($o - 1);
    show($o ** 1);
    show($b + 1);
    show('a' + 1);
    show($i / 0);
    show($i % 0);
    show($m + $s);
    show($m - $o);
    show($m % $s);
    show($m + $a);
    show($a[$s] + $f);
    $x = $s; $x += 1; show($x);
    $x = $s; $x++; show($x);
    show(-$s);
    show(+$s);
    show(~$i);
    show(-$a);
    show($s + 1 + 2);
    show(($s + 1) . 'a');
    foreach (explode(',', $s) as $k => $v) { show($v * 2); }
    $ao['a'] += 1.5; $ao['b'] = $s + 1;
}
/** @template T of int|string
 * @template U
 * @param T $t
 * @param U $u */
function g($t, $u): void { show($t + 1); show($u + 1); }

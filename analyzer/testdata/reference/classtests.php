<?php

namespace ClassTests;

class X {}
class Y extends X {}
final class Z {}
class_alias(X::class, Alias::class);

/** @param class-string $c
 * @param class-string<X> $cx
 * @param class-string<Z> $cz
 */
function subclass(string $s, string $c, string $cx, string $cz, X $x, Y $y, Z $z, mixed $m, string|X $u, bool $b, object $o, int $i): void
{
    if (is_subclass_of($s, X::class, false)) { echo 1; }
    if (is_subclass_of($s, $c, false)) { echo 1; }
    if (is_subclass_of($u, $c, false)) { echo 1; }
    if (is_subclass_of($z, X::class)) { echo 1; }
    if (is_subclass_of($y, X::class)) { echo 1; }
    if (is_subclass_of($x, X::class)) { echo 1; }
    if (is_subclass_of($x, Y::class)) { echo 1; }
    if (is_subclass_of($cx, X::class)) { echo 1; }
    if (is_subclass_of($cz, X::class)) { echo 1; }
    if (is_subclass_of($m, X::class)) { echo 1; }
    if (is_subclass_of($o, $c)) { echo 1; }
    if (is_subclass_of($s, X::class, $b)) { echo 1; }
    if (is_subclass_of($z, $c)) { echo 1; }
    if (is_subclass_of($x, Alias::class)) { echo 1; }
    if (is_subclass_of($y, Alias::class)) { echo 1; }
    if (is_subclass_of($s, 'ClassTests\Nope', false)) { echo 1; }
    if (!is_subclass_of($s, $s, false)) { echo 1; }
}

/** @param class-string $c
 * @param class-string<X> $cx */
function isa(string $s, string $c, string $cx, X $x, mixed $m, string|X $u, bool $b): void
{
    if (is_a($s, $c)) { echo 1; }
    if (is_a($s, $c, false)) { echo 1; }
    if (is_a($s, $s)) { echo 1; }
    if (is_a($s, $m)) { echo 1; }
    if (is_a($s, 'ClassTests\Nope')) { echo 1; }
    if (is_a($s, $c, true)) { echo 1; }
    if (is_a($s, $c, $b)) { echo 1; }
    if (is_a($u, $c)) { echo 1; }
    if (is_a($m, $c)) { echo 1; }
    if (is_a($x, $c)) { echo 1; }
}

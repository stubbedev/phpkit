<?php

namespace Features\UnionNames;

use function PHPStan\dumpType;

class One
{
    public function named(int $x): int { return $x; }
    public function same(int $a, string $b = 'x'): int { return $a; }
    public function undeclared($v) { return $v; }
    public static function make(int $x): int { return $x; }
}

class Two
{
    public function named(int $x, int $y): int { return $x; }
    public function same(int $a, string $b = 'x'): int { return $a; }
    public function undeclared($v) { return $v; }
    public static function make(int $x, int $y): int { return $x; }
}

class Three
{
    public function named(int $z): int { return $z; }
}

function unions(One|Two $u, One|Three $t, One $o): void
{
    $u->named(x: 1);
    $u->named(x: 1, y: 2);
    $u->named(z: 1);
    $u->named(1);
    $u->same(a: 1, b: 2);
    $u->same(b: 'x');
    $u->same(a: 1, c: 2);
    $u->same(a: 'x');
    $u->same(1, a: 2);
    $t->named(x: 1);
    $t->named(z: 1);
    $t->named(1, 2);
    dumpType($u->same(a: 1));
    dumpType($u->undeclared(1));
    dumpType($o->undeclared(v: 1));
}

function undeclared($v) { return $v; }

/**
 * @param class-string<One>|class-string<Two> $c
 */
function classes(string $c): void
{
    $c::make(x: 1);
    $c::make(x: 1, y: 2);
    $c::make(q: 1);
}

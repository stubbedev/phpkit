<?php

namespace VarTagRisky;

interface Shape {}
final class Square implements Shape {}

/** @template T */
final class Box {}

function risky(): void
{
    /** @var class-string<Square> $a */
    $a = 'VarTagRisky\Square';
    /** @var class-string $b */
    $b = 'nope';
    /** @var callable-string $c */
    $c = 'strlen';
    /** @var numeric-string $d */
    $d = '1';
    /** @var numeric-string $e */
    $e = 'abc';
    /** @var non-empty-string $f */
    $f = '';
    /** @var lowercase-string $g */
    $g = 'ABC';
    /** @var positive-int $h */
    $h = 0;
    /** @var int<0, 10> $i */
    $i = 20;
    /** @var Shape $j */
    $j = new Square();
    /** @var Square $k */
    $k = new Square();
    /** @var \Traversable<int, int> $l */
    $l = [];
    /** @var iterable<int> $m */
    $m = [];
    /** @var callable $n */
    $n = 'strlen';
    /** @var array-key $o */
    $o = 1;
    /** @var scalar $p */
    $p = null;
    /** @var Box<int> $q */
    $q = new Box();
    /** @var non-empty-array<int> $r */
    $r = [];
    /** @var literal-string $s */
    $s = 'x';
    /** @var truthy-string $t */
    $t = '0';
    /** @var non-falsy-string $u */
    $u = '0';
    /** @var 'a'|'b' $v */
    $v = 'c';
    /** @var bool $w */
    $w = 1;
    /** @var object $x */
    $x = new Square();
    /** @var \Stringable $y */
    $y = new Square();
    /** @var mixed $z */
    $z = 1;
    /** @var float $aa */
    $aa = 1.0;
    /** @var int $bb */
    $bb = 1.0;
    /** @var array{} $cc */
    $cc = [];
    /** @var list<int>|null $dd */
    $dd = [];
    /** @var int|false $ee */
    $ee = false;
    /** @var true $ff */
    $ff = false;
    echo count([$a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l, $m, $n, $o, $p, $q, $r, $s, $t, $u, $v, $w, $x, $y, $z, $aa, $bb, $cc, $dd, $ee, $ff]);
}

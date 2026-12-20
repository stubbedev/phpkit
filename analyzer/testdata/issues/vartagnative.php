<?php

namespace VarTagNative;

class Animal {}
final class Dog extends Animal {}

final class Holder
{
    public const NAME = 'holder';
}

function literals(): void
{
    /** @var string $a */
    $a = 1;
    /** @var int $b */
    $b = 1;
    /** @var positive-int $c */
    $c = 1;
    /** @var non-empty-string $d */
    $d = 'x';
    /** @var int $e */
    $e = 'x';
    /** @var bool $f */
    $f = true;
    /** @var int $g */
    $g = null;
    /** @var ?int $h */
    $h = null;
    /** @var string $i */
    $i = Holder::NAME;
    /** @var int $j */
    $j = Holder::NAME;
    /** @var Dog $k */
    $k = new Animal();
    /** @var Animal $l */
    $l = new Dog();
    /** @var int $m */
    $m = new Dog();
    /** @var list<int> $n */
    $n = [];
    /** @var string $o */
    $o = [];
    /** @var 2 $p */
    $p = 1;
    /** @var float $q */
    $q = 1;
    /** @var int */
    $r = 1.5;
    echo $a, $b, $c, $d, $e, $f ? 1 : 0, $g, $h, $i, $j, count([$k, $l, $m, $n, $o]), $p, $q, $r;
}

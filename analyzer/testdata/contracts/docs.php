<?php

namespace Docs;

/**
 * @template T of object|null
 * @template U of int
 * @template V
 * @template W of \Countable
 * @param class-string<T> $a
 * @param class-string<U> $b
 * @param class-string<V> $c
 * @param class-string<W> $d
 * @param class-string<int> $e
 * @param class-string<\Countable|\stdClass> $f
 * @param class-string<mixed> $g
 * @param class-string<covariant \Countable> $h
 * @param class-string<self> $i
 * @param class-string<Missing> $j
 * @param class-string<Existing&\Countable> $k
 * @param class-string<object> $l
 * @param int&string $m
 * @param int<5, 1> $n
 * @param int&string $o
 * @param array<class-string<int>> $p
 * @return class-string<T>
 */
function names(string $a, string $b, string $c, string $d, string $e, string $f, string $g, string $h, string $i, string $j, string $k, string $l, $m, int $n, int $o, array $p): string
{
    return $a;
}

class Existing
{
    /** @var int&string */
    public $a;
    /** @var int&string */
    public int $b = 1;
    /** @var class-string<?Existing> */
    public string $c = '';
    /** @var class-string<static> */
    public string $d = '';
    /** @var class-string<self> */
    public string $e = '';
    /** @var array<int&string> */
    public array $f = [];
    /** @var string&callable */
    public $g;
    /** @var non-empty-string&numeric-string */
    public $h;
    /** @var \Traversable&\Countable */
    public $i;
    /** @var self&Final_ */
    public $j;
    /** @var array{a: int}&array{b: string} */
    public $k;
    /** @var callable&array */
    public $l;
    /** @var object&callable */
    public $m;
    /** @var \Closure&\Countable */
    public $n;
    /** @var non-empty-array<int>&array{0: int} */
    public $o;
    /** @var array&\Countable */
    public $p;
    /** @var iterable<int>&\Countable */
    public $q;
    /** @var \stdClass&object{a: int} */
    public $r;
    /** @var int-mask<1, 2>&int */
    public $s;
    /** @var \DateTimeInterface&\DateTimeImmutable */
    public $t;
    /** @var \DateTime&\DateTimeImmutable */
    public $u;
    /** @var self&E */
    public $v;

    /** @return int&string */
    public function a()
    {
        exit;
    }

    /** @param int&string $x */
    public function b($x, int $y): void
    {
    }
}

final class Final_
{
}

enum E: string
{
    case A = 'a';
}

/** @return list<class-string<int>> */
function ret(): array
{
    /** @var int&string $x */
    $x = 1;
    return [];
}

/**
 * @template T of int
 * @param T&string $x
 * @return T&string
 */
function templated($x)
{
    return $x;
}
